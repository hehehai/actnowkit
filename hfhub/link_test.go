package hfhub

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hehehai/actnowkit/models"
)

func TestResolveLinkTarget(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "models--acme--demo")

	cases := []struct {
		name   string
		link   string
		target string
		want   string
	}{
		{
			name:   "top_level_snapshot_file",
			link:   filepath.Join(repoDir, "snapshots", testCommit, "config.json"),
			target: "../../blobs/aaaabbbb",
			want:   filepath.Join(repoDir, "blobs", "aaaabbbb"),
		},
		{
			name:   "incomplete_snapshot_nested_file",
			link:   filepath.Join(repoDir, "snapshots", testCommit+".incomplete", "nested", "deeper", "x.json"),
			target: "../../../../blobs/ccccdddd",
			want:   filepath.Join(repoDir, "blobs", "ccccdddd"),
		},
		{
			name:   "already_absolute_target",
			link:   filepath.Join(repoDir, "snapshots", testCommit, "a.bin"),
			target: filepath.Join(repoDir, "blobs", "eeeeffff"),
			want:   filepath.Join(repoDir, "blobs", "eeeeffff"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := resolveLinkTarget(tc.link, tc.target)
			if !filepath.IsAbs(got) {
				t.Fatalf("resolveLinkTarget(%q, %q) = %q, want absolute path", tc.link, tc.target, got)
			}
			wantAbs, err := filepath.Abs(tc.want)
			if err != nil {
				t.Fatal(err)
			}
			if got != wantAbs {
				t.Fatalf("resolveLinkTarget(%q, %q) = %q, want %q", tc.link, tc.target, got, wantAbs)
			}
		})
	}
}

func TestLinkSnapshotFallbackToHardlink(t *testing.T) {
	origSymlink := snapshotSymlink
	origHardlink := snapshotHardlink
	t.Cleanup(func() {
		snapshotSymlink = origSymlink
		snapshotHardlink = origHardlink
	})

	errPriv := errors.New("A required privilege is not held by the client.")
	var hardlinkSources []string
	snapshotSymlink = func(oldname, newname string) error {
		return &os.LinkError{Op: "symlink", Old: oldname, New: newname, Err: errPriv}
	}
	snapshotHardlink = func(oldname, newname string) error {
		hardlinkSources = append(hardlinkSources, oldname)
		return os.Link(oldname, newname)
	}

	root := t.TempDir()
	repoDir := filepath.Join(root, "models--acme--win")
	blobsDir := filepath.Join(repoDir, "blobs")
	if err := os.MkdirAll(blobsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	filesData := map[string]struct {
		blob string
		data []byte
	}{
		"config.json":            {blob: strings.Repeat("a", 40), data: []byte(`{"ok":true}`)},
		"voices/af_heart.pt":     {blob: strings.Repeat("b", 64), data: bytes.Repeat([]byte("voice"), 200)},
		"nested/deeper/file.bin": {blob: strings.Repeat("c", 64), data: []byte("deep-payload")},
	}
	var files []remoteFile
	for rel, info := range filesData {
		if err := os.WriteFile(filepath.Join(blobsDir, info.blob), info.data, 0o644); err != nil {
			t.Fatal(err)
		}
		files = append(files, remoteFile{
			File: File{Path: rel, Size: int64(len(info.data))},
			blob: info.blob,
		})
	}

	if err := linkSnapshot(repoDir, testCommit, files); err != nil {
		t.Fatalf("linkSnapshot: %v", err)
	}

	// Verify os.Link was never given a relative symlink target like "../../blobs/...".
	if len(hardlinkSources) != len(files) {
		t.Fatalf("hardlink calls = %d, want %d", len(hardlinkSources), len(files))
	}
	for _, src := range hardlinkSources {
		if !filepath.IsAbs(src) || strings.Contains(src, "..") {
			t.Errorf("hardlink received non-canonical/relative path %q", src)
		}
	}

	snap := filepath.Join(repoDir, "snapshots", testCommit)
	for rel, info := range filesData {
		p := filepath.Join(snap, filepath.FromSlash(rel))
		fi, err := os.Lstat(p)
		if err != nil {
			t.Fatalf("Lstat %s: %v", rel, err)
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			t.Errorf("%s: unexpectedly a symlink", rel)
		}
		if !fi.Mode().IsRegular() {
			t.Errorf("%s: mode %v, want regular file", rel, fi.Mode())
		}
		blobFi, err := os.Stat(filepath.Join(blobsDir, info.blob))
		if err != nil {
			t.Fatalf("Stat blob %s: %v", info.blob, err)
		}
		if !os.SameFile(fi, blobFi) {
			t.Errorf("%s: not hard-linked to blob %s", rel, info.blob)
		}
		got, err := os.ReadFile(p)
		if err != nil || !bytes.Equal(got, info.data) {
			t.Errorf("%s: content mismatch (%d bytes, err=%v)", rel, len(got), err)
		}
	}

	// Re-running linkSnapshot on an existing snapshot should preserve valid
	// hard links without re-linking them, and replace stale regular files.
	hardlinkSources = nil
	stalePath := filepath.Join(snap, "config.json")
	if err := os.Remove(stalePath); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stalePath, []byte("stale-copy"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := linkSnapshot(repoDir, testCommit, files); err != nil {
		t.Fatalf("second linkSnapshot: %v", err)
	}
	if len(hardlinkSources) != 1 {
		t.Fatalf("second linkSnapshot hardlink calls = %d, want 1 (only stale file)", len(hardlinkSources))
	}
	got, err := os.ReadFile(stalePath)
	if err != nil || !bytes.Equal(got, filesData["config.json"].data) {
		t.Fatalf("stale file not replaced: %q %v", got, err)
	}
	fi, _ := os.Lstat(stalePath)
	blobFi, _ := os.Stat(filepath.Join(blobsDir, filesData["config.json"].blob))
	if !os.SameFile(fi, blobFi) {
		t.Fatal("replaced file is not hard-linked to blob")
	}
}

func TestLinkSnapshotFallbackToAtomicCopy(t *testing.T) {
	origSymlink := snapshotSymlink
	origHardlink := snapshotHardlink
	t.Cleanup(func() {
		snapshotSymlink = origSymlink
		snapshotHardlink = origHardlink
	})

	snapshotSymlink = func(oldname, newname string) error {
		return &os.LinkError{Op: "symlink", Old: oldname, New: newname, Err: os.ErrPermission}
	}
	snapshotHardlink = func(oldname, newname string) error {
		return &os.LinkError{Op: "link", Old: oldname, New: newname, Err: errors.New("invalid cross-device link")}
	}

	root := t.TempDir()
	repoDir := filepath.Join(root, "models--acme--copy")
	blobsDir := filepath.Join(repoDir, "blobs")
	if err := os.MkdirAll(blobsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	payload := []byte("cross-volume-model-weights")
	blobID := strings.Repeat("d", 64)
	blobPath := filepath.Join(blobsDir, blobID)
	if err := os.WriteFile(blobPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}

	files := []remoteFile{{
		File: File{Path: "sub/model.safetensors", Size: int64(len(payload))},
		blob: blobID,
	}}
	if err := linkSnapshot(repoDir, testCommit, files); err != nil {
		t.Fatalf("linkSnapshot copy fallback: %v", err)
	}

	snapFile := filepath.Join(repoDir, "snapshots", testCommit, "sub", "model.safetensors")
	fi, err := os.Lstat(snapFile)
	if err != nil {
		t.Fatalf("Lstat: %v", err)
	}
	if fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular() {
		t.Fatalf("mode = %v, want regular copied file", fi.Mode())
	}
	blobFi, _ := os.Stat(blobPath)
	if os.SameFile(fi, blobFi) {
		t.Fatal("expected independent copy, got same file")
	}
	got, err := os.ReadFile(snapFile)
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("copied content mismatch: %q %v", got, err)
	}
	// Ensure no temporary copy files remain in the snapshot subdirectory.
	entries, err := os.ReadDir(filepath.Dir(snapFile))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "model.safetensors" {
		t.Fatalf("unexpected files left in snapshot dir: %v", entries)
	}
}

func TestLinkSnapshotFailureCleansIncompleteDir(t *testing.T) {
	origSymlink := snapshotSymlink
	t.Cleanup(func() { snapshotSymlink = origSymlink })

	snapshotSymlink = func(oldname, newname string) error {
		return &os.LinkError{Op: "symlink", Old: oldname, New: newname, Err: os.ErrPermission}
	}

	root := t.TempDir()
	repoDir := filepath.Join(root, "models--acme--missing")
	files := []remoteFile{{
		File: File{Path: "config.json", Size: 2},
		blob: strings.Repeat("e", 40), // blob intentionally missing
	}}
	if err := linkSnapshot(repoDir, testCommit, files); err == nil {
		t.Fatal("expected error when blob is missing and symlink fails")
	}
	if _, err := os.Stat(filepath.Join(repoDir, "snapshots", testCommit+".incomplete")); !os.IsNotExist(err) {
		t.Fatalf("incomplete snapshot dir not cleaned up: %v", err)
	}
}

func TestDownloadStatusVerifyDeleteWithHardlinkFallback(t *testing.T) {
	origSymlink := snapshotSymlink
	t.Cleanup(func() { snapshotSymlink = origSymlink })

	snapshotSymlink = func(oldname, newname string) error {
		return &os.LinkError{Op: "symlink", Old: oldname, New: newname, Err: os.ErrPermission}
	}

	h := newFakeHub(t)
	// Add a duplicate-content file to verify hard-linked byte deduplication.
	h.files["config-copy.json"] = append([]byte(nil), h.files["config.json"]...)

	c := h.client(t, nil)
	ctx := context.Background()
	e := h.entry()

	if err := c.Download(ctx, e, nil); err != nil {
		t.Fatalf("Download with hardlink fallback: %v", err)
	}

	l, err := c.Status(ctx, e)
	if err != nil || l.State != Downloaded {
		t.Fatalf("Status: %+v %v", l, err)
	}
	if total := uniqueSizes(h.files); l.Bytes != total {
		t.Errorf("Status bytes = %d, want %d (deduplicated)", l.Bytes, total)
	}
	for rel, want := range h.files {
		p := filepath.Join(l.Snapshot, filepath.FromSlash(rel))
		fi, err := os.Lstat(p)
		if err != nil {
			t.Fatalf("Lstat %s: %v", rel, err)
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			t.Errorf("%s: expected hard link, got symlink", rel)
		}
		got, err := os.ReadFile(p)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s: content mismatch (%d bytes, err=%v)", rel, len(got), err)
		}
	}

	// Verify clean passes.
	if bad, err := c.Verify(ctx, e); err != nil || len(bad) != 0 {
		t.Fatalf("Verify clean: %v %v", bad, err)
	}

	// Corrupt a hard-linked file in place; Verify must detect it, remove the
	// corrupt blob + snapshot file, and Download must repair it cleanly
	// (fetching only the damaged blob).
	weightsPath := filepath.Join(l.Snapshot, "model.safetensors")
	weightsBlob := filepath.Join(RepoDir(c.opts.CacheDir, testRepo), "blobs", sha(h.files["model.safetensors"]))
	data, err := os.ReadFile(weightsPath)
	if err != nil {
		t.Fatal(err)
	}
	data[0] ^= 0xff
	if err := os.WriteFile(weightsPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	bad, err := c.Verify(ctx, e)
	if err != nil || !slices.Equal(bad, []string{"model.safetensors"}) {
		t.Fatalf("Verify damaged: %v %v", bad, err)
	}
	if _, err := os.Stat(weightsBlob); !os.IsNotExist(err) {
		t.Fatalf("damaged blob not removed: %v", err)
	}
	if _, err := os.Lstat(weightsPath); !os.IsNotExist(err) {
		t.Fatalf("damaged snapshot hardlink not removed: %v", err)
	}
	// With the file listed in Entry.Files (as catalog entries do), Status
	// immediately reports Partial with the missing file.
	eListed := e
	eListed.Files = []File{{Path: "model.safetensors"}, {Path: "config.json"}}
	if l2, err := c.Status(ctx, eListed); err != nil || l2.State != Partial || !slices.Equal(l2.Missing, []string{"model.safetensors"}) {
		t.Fatalf("Status after Verify: %+v %v", l2, err)
	}
	servedBefore := h.count("served")
	if err := c.Download(ctx, e, nil); err != nil {
		t.Fatalf("Download repair: %v", err)
	}
	if fetched := h.count("served") - servedBefore; fetched != int64(len(h.files["model.safetensors"])) {
		t.Errorf("repair fetched %d bytes, want %d", fetched, len(h.files["model.safetensors"]))
	}
	if bad, err := c.Verify(ctx, e); err != nil || len(bad) != 0 {
		t.Fatalf("Verify after repair: %v %v", bad, err)
	}
	repairedFi, err := os.Lstat(weightsPath)
	if err != nil {
		t.Fatalf("Lstat repaired weights: %v", err)
	}
	repairedBlobFi, err := os.Stat(weightsBlob)
	if err != nil {
		t.Fatalf("Stat repaired blob: %v", err)
	}
	if !os.SameFile(repairedFi, repairedBlobFi) {
		t.Fatal("repaired snapshot entry is not hard-linked to repaired blob")
	}

	// Another snapshot sharing config.json via hard link must keep that blob
	// alive when the first snapshot is deleted.
	repo := RepoDir(c.opts.CacheDir, testRepo)
	configBlob := gitBlobID(h.files["config.json"])
	oldSnap := filepath.Join(repo, "snapshots", strings.Repeat("f", 40))
	if err := os.MkdirAll(oldSnap, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(filepath.Join(repo, "blobs", configBlob), filepath.Join(oldSnap, "config.json")); err != nil {
		t.Fatal(err)
	}

	ePinned := e
	ePinned.Revision = testCommit
	res, err := c.Delete(ctx, ePinned, models.ThisApp)
	if err != nil || len(res) != 1 || !res[0].Deleted {
		t.Fatalf("Delete: %+v %v", res, err)
	}
	blobs, err := os.ReadDir(filepath.Join(repo, "blobs"))
	if err != nil {
		t.Fatal(err)
	}
	if len(blobs) != 1 || blobs[0].Name() != configBlob {
		t.Fatalf("blobs left after Delete = %v, want only %s", blobs, configBlob)
	}
}
