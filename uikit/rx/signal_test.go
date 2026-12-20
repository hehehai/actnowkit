package rx_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/uikit/rx"
)

func TestBump(t *testing.T) {
	type revision uint64
	i := ui.NewSignal(5)
	i64 := ui.NewSignal(int64(-1))
	custom := ui.NewSignal(revision(7))
	var missing *ui.Signal[int]
	rx.Bump(missing)
	rx.Bump(i)
	rx.Bump(i64)
	rx.Bump(custom)
	if i.Peek() != 6 || i64.Peek() != 0 || custom.Peek() != 8 {
		t.Fatalf("bumped revisions = %d, %d, %d; want 6, 0, 8", i.Peek(), i64.Peek(), custom.Peek())
	}
}

func TestSyncSig(t *testing.T) {
	// Ask the signal to invalidate even on equal writes so this test can
	// distinguish skipping Set from relying on NewSignal's equality check.
	sig := ui.NewSignalFunc("initial", nil)
	var seen []string
	tt := ui.NewTester(func() {
		ui.Effect(func() { seen = append(seen, sig.Get()) })
	}, 100, 100)
	defer tt.Close()

	if rx.SyncSig(nil, "value") || rx.SyncSig(sig, "initial") {
		t.Error("nil or equal signal resulted in a write")
	}
	if !rx.SyncSig(sig, "edited") || rx.SyncSig(sig, "edited") {
		t.Error("SyncSig did not report exactly one write to the edited value")
	}
	if want := []string{"initial", "edited"}; !slices.Equal(seen, want) {
		t.Errorf("observed %q, want %q", seen, want)
	}
}

func TestEnsureSignal(t *testing.T) {
	var slot *ui.Signal[int]
	sig := rx.EnsureSignal(&slot, 4)
	if sig != slot || sig.Peek() != 4 {
		t.Fatal("EnsureSignal did not store the initialized signal")
	}
	rx.SyncSig(sig, 6)
	if again := rx.EnsureSignal(&slot, 7); again != sig || again.Peek() != 6 {
		t.Fatal("EnsureSignal replaced the retained signal or lost the edit")
	}
}

func TestEnsureSignalFunc(t *testing.T) {
	var slot *ui.Signal[string]
	seed := ui.NewSignal("initial")
	calls := 0
	initial := func() string {
		calls++
		return seed.Get()
	}
	tt := ui.NewTester(func() {
		sig := rx.EnsureSignalFunc(&slot, initial)
		ui.Text(sig)
	}, 200, 100)
	defer tt.Close()

	if calls != 1 || slot.Peek() != "initial" || !tt.HasText("initial") {
		t.Fatal("EnsureSignalFunc did not initialize and store the signal once")
	}
	if reads := tt.Untracked(); len(reads) != 0 {
		t.Errorf("initializer read outside Untrack: %v", reads)
	}
	seed.Set("new seed")
	rx.SyncSig(slot, "edited")
	if rx.EnsureSignalFunc(&slot, initial) != slot || rx.EnsureSignalFunc(&slot, nil) != slot || calls != 1 || slot.Peek() != "edited" {
		t.Fatal("EnsureSignalFunc recomputed the seed, replaced the signal or lost the edit")
	}
}

func TestRev(t *testing.T) {
	var rev, independent rx.Rev
	if got := rev.Peek(); got != 0 {
		t.Fatalf("zero revision = %d, want 0", got)
	}
	rev.Bump()
	rev.Bump()

	var tracked, peeked []uint64
	gate := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Effect(func() { tracked = append(tracked, rev.Track()) })
		ui.Effect(func() {
			_ = gate.Get()
			peeked = append(peeked, rev.Peek())
		})
	}, 100, 100)
	defer tt.Close()

	rev.Bump()
	rev.Bump()
	gate.Set(1)
	if want := []uint64{2, 3, 4}; !slices.Equal(tracked, want) {
		t.Errorf("tracked revisions = %v, want %v", tracked, want)
	}
	if want := []uint64{2, 4}; !slices.Equal(peeked, want) {
		t.Errorf("peeked revisions = %v, want %v (only on changes to gate)", peeked, want)
	}
	if got := independent.Peek(); got != 0 {
		t.Errorf("independent revision = %d, want 0", got)
	}
}
