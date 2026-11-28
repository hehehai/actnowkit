// Files in the cache: verifying blobs, writing atomically, linking snapshots.

package hfhub

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// checkBlob hashes a file: sha256 for LFS files, the git blob id for others.
func checkBlob(ctx context.Context, path string, f remoteFile) (bool, error) {
	fh, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer fh.Close()
	st, err := fh.Stat()
	if err != nil {
		return false, err
	}
	if st.Size() != f.Size {
		return false, nil
	}
	var h hash.Hash
	want := f.blob
	if f.lfs || f.SHA256 != "" {
		h = sha256.New()
		want = f.SHA256
	} else {
		h = sha1.New()
		fmt.Fprintf(h, "blob %d\x00", f.Size)
	}
	if want == "" {
		return true, nil
	}
	if _, err := io.Copy(h, ctxReader{ctx, fh}); err != nil {
		return false, err
	}
	return hex.EncodeToString(h.Sum(nil)) == strings.ToLower(want), nil
}

type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (r ctxReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

func writeParts(path string, p *partsFile) error {
	data, _ := json.Marshal(p)
	return writeAtomic(path, data)
}

// writeAtomic writes data to path through a temporary file and a rename
// (not synced: parts files are rewritten often, and a lost one only
// costs a re-download).
func writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := renameReplace(tmp.Name(), path); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

// Hooks for testing symlink/hardlink fallback behaviour across platforms.
var (
	snapshotSymlink  = os.Symlink
	snapshotHardlink = os.Link
)

// resolveLinkTarget resolves a (possibly relative, slash-separated) symlink
// target relative to link's parent directory and returns a clean absolute path
// suitable for os.Link or copying. Never pass a relative symlink target
// directly to os.Link, because os.Link resolves relative paths against the
// process working directory rather than link's parent directory.
func resolveLinkTarget(link, target string) string {
	p := filepath.FromSlash(target)
	if !filepath.IsAbs(p) {
		p = filepath.Join(filepath.Dir(link), p)
	}
	p = filepath.Clean(p)
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

// copyFileAtomic streams src to a temporary file in dst's directory, closes it,
// and renames it into place so dst is never half-written.
func copyFileAtomic(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp, err := os.CreateTemp(filepath.Dir(dst), "."+filepath.Base(dst)+".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := io.Copy(tmp, in); err != nil {
		tmp.Close()
		_ = removeFile(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = removeFile(tmpPath)
		return err
	}
	if err := renameReplace(tmpPath, dst); err != nil {
		_ = removeFile(tmpPath)
		return err
	}
	return nil
}

// linkSnapshotFile creates the snapshot entry at link pointing to target
// (a relative slash-separated path such as "../../blobs/<blob>").
//
// It prefers a relative symlink (matching huggingface_hub). When symlink
// creation fails (e.g. Windows without Developer Mode / SeCreateSymbolicLinkPrivilege,
// ERROR_PRIVILEGE_NOT_HELD), it resolves the real blob path relative to link's
// parent directory and falls back to an NTFS/POSIX hard link (zero extra disk
// space on the same volume), and if hard-linking also fails (e.g. cross-volume
// or unsupported filesystem), falls back to an atomic copy.
func linkSnapshotFile(target, link string) error {
	blobPath := resolveLinkTarget(link, target)

	if fi, err := os.Lstat(link); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			if cur, rerr := os.Readlink(link); rerr == nil && filepath.ToSlash(cur) == target {
				return nil
			}
		} else if fi.Mode().IsRegular() {
			if blobFi, serr := os.Stat(blobPath); serr == nil && os.SameFile(fi, blobFi) {
				return nil
			}
		}
		if fi.IsDir() {
			if err := os.RemoveAll(link); err != nil {
				return err
			}
		} else if err := removeFile(link); err != nil && !os.IsNotExist(err) {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	symlinkErr := snapshotSymlink(target, link)
	if symlinkErr == nil {
		return nil
	}
	linkErr := snapshotHardlink(blobPath, link)
	if linkErr == nil {
		return nil
	}
	copyErr := copyFileAtomic(blobPath, link)
	if copyErr == nil {
		return nil
	}
	return fmt.Errorf("link snapshot %s -> %s: symlink: %v; hardlink: %v; copy: %w", link, blobPath, symlinkErr, linkErr, copyErr)
}

// linkSnapshot makes snapshots/<commit>/<path> point to ../../blobs/<blob> for
// every file (relative symlink when supported, falling back to a hard link or
// atomic copy when symlink creation fails, e.g. Windows without Developer Mode).
// A new snapshot is built beside its place and renamed in, so it is never half
// there; one that exists (made by another tool) gets the links it lacks.
func linkSnapshot(repoDir, commit string, files []remoteFile) error {
	snaps := filepath.Join(repoDir, "snapshots")
	final := filepath.Join(snaps, commit)
	_, err := os.Stat(final)
	exists := err == nil
	dir := final
	if !exists {
		dir = final + ".incomplete"
		os.RemoveAll(dir)
	}
	for _, f := range files {
		link := filepath.Join(dir, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
			if !exists {
				os.RemoveAll(dir)
			}
			return err
		}
		depth := strings.Count(f.Path, "/") + 2 // up from the file's directory to repoDir
		target := strings.Repeat("../", depth) + "blobs/" + f.blob
		if err := linkSnapshotFile(target, link); err != nil {
			if !exists {
				os.RemoveAll(dir)
			}
			return err
		}
	}
	if !exists {
		if err := renameReplace(dir, final); err != nil {
			os.RemoveAll(dir)
			return err
		}
	}
	return nil
}
