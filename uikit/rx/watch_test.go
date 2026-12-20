package rx_test

import (
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/uikit/rx"
)

func TestWatchChange(t *testing.T) {
	sig := ui.NewSignalFunc(7, nil)
	show := ui.NewSignal(true)
	unrelated := ui.NewSignal(0)
	mirrored := ui.NewSignal(0)
	var seen []int
	tt := ui.NewTester(func() {
		ui.Show(show, func() {
			rx.WatchChange(sig, func(v int) {
				_ = unrelated.Get() // Deliberate: a watch's apply must not subscribe.
				seen = append(seen, v)
				rx.SyncSig(mirrored, v)
			})
			rx.WatchChange(sig, nil)
			rx.WatchChange(nil, func(int) { t.Error("nil signal invoked the callback") })
		})
	}, 100, 100)
	defer tt.Close()

	if len(seen) != 0 || mirrored.Peek() != 0 {
		t.Fatal("WatchChange invoked the initial callback")
	}
	rx.SyncSig(sig, 9)
	unrelated.Set(1)
	sig.Set(9) // The watch must suppress duplicate notifications too.
	rx.SyncSig(sig, 0)
	if want := []int{9, 0}; !slices.Equal(seen, want) || mirrored.Peek() != 0 {
		t.Fatalf("changes = %v, mirrored = %d, want %v and 0", seen, mirrored.Peek(), want)
	}
	show.Set(false)
	tt.Frame()
	rx.SyncSig(sig, 10)
	if len(seen) != 2 || mirrored.Peek() != 0 {
		t.Errorf("callback ran after its owner unmounted: %v", seen)
	}
	if writes := tt.OwnedWrites(); len(writes) != 0 {
		t.Errorf("callback wrote in a reactive reader: %v", writes)
	}
}

func TestWatchChangeSkipsNonReflexiveInitialValue(t *testing.T) {
	sig := ui.NewSignal(math.NaN())
	var seen []float64
	tt := ui.NewTester(func() {
		rx.WatchChange(sig, func(v float64) { seen = append(seen, v) })
	}, 100, 100)
	defer tt.Close()

	rx.SyncSig(sig, 0)
	if want := []float64{0}; !slices.Equal(seen, want) {
		t.Errorf("changes = %v, want %v without the initial NaN", seen, want)
	}
}

func TestBoundSignal(t *testing.T) {
	model := "draft"
	var sig *ui.Signal[string]
	var seen []string
	tt := ui.NewTester(func() {
		sig = rx.BoundSignal(&model, func(v string) {
			if model != v {
				t.Errorf("callback sees stale model %q, want %q", model, v)
			}
			seen = append(seen, "first:"+v)
		}, nil, func(v string) { seen = append(seen, "second:"+v) })
	}, 100, 100)
	defer tt.Close()

	if model != "draft" || sig.Peek() != "draft" || len(seen) != 0 {
		t.Error("BoundSignal did not snapshot the model without calling callbacks")
	}
	model = "external edit"
	if sig.Peek() != "draft" {
		t.Error("external edits were unexpectedly mirrored in the signal")
	}
	rx.SyncSig(sig, "saved")
	if want := []string{"first:saved", "second:saved"}; model != "saved" || !slices.Equal(seen, want) {
		t.Errorf("model = %q, callbacks = %v, want %q and %v", model, seen, "saved", want)
	}
	tt.Close()
	rx.SyncSig(sig, "after close")
	if model != "saved" || len(seen) != 2 {
		t.Error("BoundSignal kept writing to the model after its owner closed")
	}
}

func TestOpenSignal(t *testing.T) {
	open := false
	flagOnly := true
	closes, callbackOnlyCloses := 0, 0
	var sig, flag, callback, neither *ui.Signal[bool]
	tt := ui.NewTester(func() {
		sig = rx.OpenSignal(&open, func() {
			if open {
				t.Error("onClose ran before the open flag was cleared")
			}
			closes++
		})
		flag = rx.OpenSignal(&flagOnly, nil)
		callback = rx.OpenSignal(nil, func() { callbackOnlyCloses++ })
		neither = rx.OpenSignal(nil, nil)
	}, 100, 100)
	defer tt.Close()

	if open || closes != 0 || !sig.Peek() || !flag.Peek() || !callback.Peek() || !neither.Peek() {
		t.Fatal("OpenSignal should start true without touching the open flag or notifying")
	}
	open = true
	rx.SyncSig(sig, false)
	rx.SyncSig(sig, false)
	rx.SyncSig(sig, true)
	if open || closes != 1 {
		t.Errorf("open = %t, closes = %d after close and reopen, want false and 1", open, closes)
	}
	open = true
	rx.SyncSig(sig, false)
	rx.SyncSig(flag, false)
	rx.SyncSig(callback, false)
	rx.SyncSig(neither, false)
	if open || flagOnly || closes != 2 || callbackOnlyCloses != 1 {
		t.Errorf("open = %t, flagOnly = %t, closes = %d, callbackOnlyCloses = %d; want false, false, 2, 1", open, flagOnly, closes, callbackOnlyCloses)
	}
}

func TestVisibleRevision(t *testing.T) {
	rev := ui.NewSignal(int64(7))
	var visible ui.Reader[int64]
	var rendered, other []int64
	tt := ui.NewTester(func() {
		visible = rx.VisibleRevision(rev)
		ui.Dynamic(func() {
			latest := visible.Get()
			rendered = append(rendered, latest)
			ui.Textf("%d", latest)
		})
	}, 200, 100)
	defer tt.Close()
	second := ui.NewTester(func() {
		ui.Effect(func() { other = append(other, rev.Get()) })
	}, 200, 100)
	defer second.Close()

	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	if want := []int64{7}; !slices.Equal(rendered, want) {
		t.Errorf("idle hide/show rebuilt Dynamic: %v", rendered)
	}
	rx.Bump(rev)
	tt.SetWindowHidden(true)
	rx.Bump(rev)
	rx.Bump(rev)
	rx.Bump(rev)
	if got := visible.Peek(); got != 8 {
		t.Errorf("hidden revision = %d, want 8", got)
	}
	if want := []int64{7, 8}; !slices.Equal(rendered, want) {
		t.Errorf("renders while hidden = %v, want %v", rendered, want)
	}
	if want := []int64{7, 8, 9, 10, 11}; !slices.Equal(other, want) {
		t.Errorf("other window saw %v, want %v", other, want)
	}

	tt.SetWindowHidden(false)
	rx.Bump(rev)
	if want := []int64{7, 8, 11, 12}; !slices.Equal(rendered, want) {
		t.Errorf("renders after show = %v, want %v", rendered, want)
	}
	if writes := tt.OwnedWrites(); len(writes) != 0 {
		t.Errorf("VisibleRevision wrote in a reactive reader: %v", writes)
	}
	tt.Close()
	rx.Bump(rev)
	if visible.Peek() != 12 || len(rendered) != 4 {
		t.Errorf("closed window's revision kept changing: %d, renders %v", visible.Peek(), rendered)
	}
}
