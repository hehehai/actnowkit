package feedbackui

import (
	"testing"

	"github.com/hehehai/actnowkit/feedback"
)

func TestDuplicateAttachmentRetainsPreviewCache(t *testing.T) {
	e := newEnv(t, "")
	defer e.tt.Close()
	e.w.Open(feedback.Prefill{})
	path := e.files()[0]
	e.w.AddFiles(path, path)
	e.w.Preview(1)
	e.frame()
	beforeThumb, beforeFull := e.w.thumbs[path], e.w.full[path]
	if beforeThumb == nil || beforeFull == nil || beforeThumb.size <= 0 {
		t.Fatal("preview did not load the attachment metadata")
	}
	e.w.RemoveFile(0)
	e.frame()
	if got := e.w.viewer; got != 0 {
		t.Fatalf("viewer index: got %d, want 0", got)
	}
	if e.w.thumbs[path] != beforeThumb || e.w.full[path] != beforeFull {
		t.Fatal("removing a duplicate evicted a still-visible preview")
	}
	e.w.RemoveFile(0)
	e.frame()
	if e.w.thumbs[path] != nil || e.w.full[path] != nil {
		t.Fatal("removing the last attachment did not evict the cache")
	}
}
