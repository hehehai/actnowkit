package hfhub

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestFreeBytes(t *testing.T) {
	dir := t.TempDir()
	if got := freeBytes(dir); got <= 0 {
		t.Fatalf("freeBytes(%q) = %d, want > 0", dir, got)
	}
	nested := filepath.Join(dir, "does", "not", "exist", "yet")
	if got := freeBytes(nested); got <= 0 {
		t.Fatalf("freeBytes(%q) = %d, want > 0", nested, got)
	}
	if got := freeBytes("bad\x00path"); got != -1 {
		t.Fatalf("freeBytes(nul) = %d, want -1", got)
	}
	if runtime.GOOS == "windows" {
		if got := freeBytes(""); got != -1 {
			t.Fatalf("freeBytes(\"\") = %d, want -1", got)
		}
	}
}
