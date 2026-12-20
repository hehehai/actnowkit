package rx

import "github.com/egoist/mygo/ui"

// WatchChange calls fn with each new value while the current owner lives,
// skipping the initial value. The callback is untracked and may write
// signals. A nil signal or callback is ignored.
func WatchChange[T comparable](sig *ui.Signal[T], fn func(T)) {
	if sig == nil || fn == nil {
		return
	}
	first := true
	ui.Watch(sig.Get, func(value, _ T) {
		if first {
			first = false
			return
		}
		fn(value)
	})
}

// BoundSignal snapshots *value and writes back to it when the signal changes.
// Optional callbacks run in order after the write. Changes to *value outside
// the signal are not tracked. Create the binding in the owning view.
func BoundSignal[T comparable](value *T, onChange ...func(T)) *ui.Signal[T] {
	sig := ui.NewSignal(*value)
	WatchChange(sig, func(v T) {
		*value = v
		for _, fn := range onChange {
			if fn != nil {
				fn(v)
			}
		}
	})
	return sig
}

// OpenSignal creates an initially true dialog signal. Whenever it changes to
// false, the watch sets *open to false before calling onClose. Either may be
// nil. Create it in the owning view; the flag is not read or updated on open.
func OpenSignal(open *bool, onClose func()) *ui.Signal[bool] {
	sig := ui.NewSignal(true)
	if open != nil || onClose != nil {
		WatchChange(sig, func(v bool) {
			if v {
				return
			}
			if open != nil {
				*open = false
			}
			if onClose != nil {
				onClose()
			}
		})
	}
	return sig
}

// VisibleRevision follows rev only while the current window is visible.
// While hidden, it keeps the last published revision without subscribing to
// rev. On show it catches up once, and only wakes consumers if the value
// changed. Other consumers of rev remain live. Create it once in the owning
// view, outside any Dynamic that reads it; rev must be non-nil.
func VisibleRevision[T comparable](rev *ui.Signal[T]) ui.Reader[T] {
	hidden := ui.Current().WindowHidden()
	visible := ui.NewSignal(rev.Peek())
	ui.Watch(func() T {
		if hidden.Get() {
			return visible.Peek()
		}
		return rev.Get()
	}, func(v, _ T) {
		SyncSig(visible, v)
	})
	return visible
}
