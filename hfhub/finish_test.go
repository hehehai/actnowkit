package hfhub

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/hehehai/actnowkit/models"
)

func TestFinishFileClosesHandleBeforeRenameAndRemove(t *testing.T) {
	dir := t.TempDir()
	c := New(Options{CacheDir: dir, ReserveBytes: -1})
	repo := "org/model"
	blobs := filepath.Join(RepoDir(dir, repo), "blobs")
	if err := os.MkdirAll(blobs, 0o755); err != nil {
		t.Fatal(err)
	}

	payload := []byte("model-weights-data")
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])

	t.Run("success", func(t *testing.T) {
		final := filepath.Join(blobs, hexSum)
		inc := final + ".incomplete"
		fh, err := os.OpenFile(inc, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fh.Write(payload); err != nil {
			fh.Close()
			t.Fatal(err)
		}
		lock, err := models.TryLockBlob(dir, repo, hexSum, c.who(models.OpDownload))
		if err != nil {
			fh.Close()
			t.Fatal(err)
		}
		fs := &fileState{
			remoteFile: remoteFile{
				File: File{Path: "model.safetensors", Size: int64(len(payload)), SHA256: hexSum},
				blob: hexSum,
				lfs:  true,
			},
			path: inc,
			f:    fh,
			lock: lock,
		}
		if err := c.finishFile(context.Background(), fs); err != nil {
			t.Fatalf("finishFile: %v", err)
		}
		if fs.f != nil {
			t.Fatal("expected fs.f to be closed and nil")
		}
		if _, err := os.Stat(final); err != nil {
			t.Fatalf("final blob missing: %v", err)
		}
		if _, err := os.Stat(inc); !os.IsNotExist(err) {
			t.Fatalf("incomplete file left behind: %v", err)
		}
		// Verify handle is actually closed (further WriteAt must fail).
		if _, err := fh.WriteAt([]byte("x"), 0); err == nil {
			t.Fatal("underlying file handle still open after finishFile")
		}
	})

	t.Run("checksum_mismatch_closes_and_removes", func(t *testing.T) {
		badSum := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		final := filepath.Join(blobs, badSum)
		inc := final + ".incomplete"
		fh, err := os.OpenFile(inc, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fh.Write(payload); err != nil {
			fh.Close()
			t.Fatal(err)
		}
		lock, err := models.TryLockBlob(dir, repo, badSum, c.who(models.OpDownload))
		if err != nil {
			fh.Close()
			t.Fatal(err)
		}
		fs := &fileState{
			remoteFile: remoteFile{
				File: File{Path: "bad.bin", Size: int64(len(payload)), SHA256: badSum},
				blob: badSum,
				lfs:  true,
			},
			path: inc,
			f:    fh,
			lock: lock,
		}
		if err := c.finishFile(context.Background(), fs); err == nil {
			t.Fatal("expected checksum error")
		}
		if _, err := os.Stat(inc); !os.IsNotExist(err) {
			t.Fatalf("bad incomplete file not removed: %v", err)
		}
		if _, err := fh.WriteAt([]byte("x"), 0); err == nil {
			t.Fatal("underlying file handle still open after checksum mismatch")
		}
	})
}
