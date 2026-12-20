// Package rx provides UI-thread helpers for retaining MyGo signals and
// connecting them to view lifetimes.
package rx

import "github.com/egoist/mygo/ui"

// Bump increments a revision signal without subscribing to it. A nil signal
// is ignored. Like any signal write, call Bump from a handler or watch apply,
// not a reactive reader.
func Bump[T ~int | ~int64 | ~uint64](sig *ui.Signal[T]) {
	if sig != nil {
		sig.Set(sig.Peek() + 1)
	}
}

// SyncSig sets sig to value only if sig is non-nil and its current value
// differs. It reads without subscribing and reports whether it called Set.
func SyncSig[T comparable](sig *ui.Signal[T], value T) bool {
	if sig == nil || sig.Peek() == value {
		return false
	}
	sig.Set(value)
	return true
}

// EnsureSignal initializes a signal slot once. Later calls preserve the
// signal's identity and current value, including edits from controls. Pass
// the address of a long-lived UI state field, not a slot recreated by Dynamic.
func EnsureSignal[T comparable](slot **ui.Signal[T], initial T) *ui.Signal[T] {
	if *slot == nil {
		*slot = ui.NewSignal(initial)
	}
	return *slot
}

// EnsureSignalFunc is EnsureSignal with a lazy, untracked initializer. The
// initializer is called only when the slot holds no signal.
func EnsureSignalFunc[T comparable](slot **ui.Signal[T], initial func() T) *ui.Signal[T] {
	if *slot == nil {
		*slot = ui.NewSignal(ui.Untrack(initial))
	}
	return *slot
}

// Rev is a revision counter for retained views. Its zero value is ready to
// use. Do not copy it after first use.
type Rev struct {
	sig *ui.Signal[uint64]
}

// Track returns the current revision and subscribes the calling reactive scope.
func (r *Rev) Track() uint64 { return EnsureSignal(&r.sig, 0).Get() }

// Peek returns the current revision without subscribing.
func (r *Rev) Peek() uint64 {
	if r.sig == nil {
		return 0
	}
	return r.sig.Peek()
}

// Bump increments the revision even before any subscriber has read it.
func (r *Rev) Bump() { Bump(EnsureSignal(&r.sig, 0)) }
