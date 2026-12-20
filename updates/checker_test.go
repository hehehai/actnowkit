package updates

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock(t time.Time) *fakeClock { return &fakeClock{now: t} }

func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *fakeClock) Advance(d time.Duration) {
	f.mu.Lock()
	f.now = f.now.Add(d)
	f.mu.Unlock()
}

type fakeTimerHub struct {
	mu      sync.Mutex
	delays  []time.Duration
	ch      chan time.Time
	created chan time.Duration
}

func newFakeTimerHub() *fakeTimerHub {
	return &fakeTimerHub{created: make(chan time.Duration, 16)}
}

func (h *fakeTimerHub) NewTimer(d time.Duration) (<-chan time.Time, func()) {
	ch := make(chan time.Time, 1)
	h.mu.Lock()
	h.delays = append(h.delays, d)
	h.ch = ch
	h.mu.Unlock()
	select {
	case h.created <- d:
	default:
	}
	return ch, func() {}
}

func (h *fakeTimerHub) WaitDelay(t *testing.T) time.Duration {
	t.Helper()
	select {
	case d := <-h.created:
		return d
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for scheduler timer")
		return 0
	}
}

func (h *fakeTimerHub) Fire(ts time.Time) {
	h.mu.Lock()
	ch := h.ch
	h.mu.Unlock()
	if ch != nil {
		select {
		case ch <- ts:
		default:
		}
	}
}

func TestCheckerThrottleAndPersistence(t *testing.T) {
	base := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	clk := newFakeClock(base)

	var calls atomic.Int32
	var saved time.Time
	var enabled atomic.Bool
	enabled.Store(true)

	// Persisted last check was 2h ago; MinInterval=6h, Interval=24h.
	lastPersisted := base.Add(-2 * time.Hour)
	c := NewChecker(CheckerConfig{
		Check: func(context.Context) error {
			calls.Add(1)
			return nil
		},
		Enabled:       enabled.Load,
		Interval:      24 * time.Hour,
		MinInterval:   6 * time.Hour,
		LoadLastCheck: func() time.Time { return lastPersisted },
		SaveLastCheck: func(ts time.Time) { saved = ts },
		Now:           clk.Now,
	})

	if got := c.NextDelay(); got != 22*time.Hour {
		t.Fatalf("NextDelay() = %v, want 22h", got)
	}

	// Within MinInterval -> throttled.
	res := c.MaybeCheck(context.Background())
	if !res.Skipped || res.SkipReason != SkipThrottled || calls.Load() != 0 {
		t.Fatalf("expected throttled skip, got %+v calls=%d", res, calls.Load())
	}

	// Advance past MinInterval (total 6h since lastPersisted) -> runs.
	clk.Advance(4 * time.Hour)
	res = c.MaybeCheck(context.Background())
	if res.Skipped || res.Err != nil || calls.Load() != 1 {
		t.Fatalf("expected check to run, got %+v calls=%d", res, calls.Load())
	}
	if !saved.Equal(clk.Now()) {
		t.Fatalf("SaveLastCheck got %v, want %v", saved, clk.Now())
	}

	// Disabled skips MaybeCheck, but CheckNow overrides Enabled & throttle.
	enabled.Store(false)
	res = c.MaybeCheck(context.Background())
	if !res.Skipped || res.SkipReason != SkipDisabled {
		t.Fatalf("expected disabled skip, got %+v", res)
	}

	clk.Advance(1 * time.Minute)
	res = c.CheckNow(context.Background())
	if res.Skipped || !res.Manual || res.Err != nil || calls.Load() != 2 {
		t.Fatalf("CheckNow failed: %+v calls=%d", res, calls.Load())
	}
}

func TestCheckerExponentialBackoffAndReset(t *testing.T) {
	base := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	clk := newFakeClock(base)

	var fail atomic.Bool
	fail.Store(true)
	errBoom := errors.New("network down")

	var savedCount atomic.Int32
	c := NewChecker(CheckerConfig{
		Check: func(context.Context) error {
			if fail.Load() {
				return errBoom
			}
			return nil
		},
		Interval:       4 * time.Hour,
		InitialBackoff: 15 * time.Minute,
		MaxBackoff:     1 * time.Hour,
		SaveLastCheck:  func(time.Time) { savedCount.Add(1) },
		Now:            clk.Now,
	})

	// Failure 1 -> 15m backoff.
	res := c.MaybeCheck(context.Background())
	if !errors.Is(res.Err, errBoom) || res.ConsecutiveFailures != 1 {
		t.Fatalf("attempt 1 = %+v", res)
	}
	if got := c.NextDelay(); got != 15*time.Minute {
		t.Fatalf("after 1st failure delay = %v, want 15m", got)
	}
	if savedCount.Load() != 0 {
		t.Fatalf("failed check should not persist LastCheck")
	}

	// Still inside 15m backoff -> MaybeCheck throttled.
	clk.Advance(10 * time.Minute)
	if r := c.MaybeCheck(context.Background()); !r.Skipped || r.SkipReason != SkipThrottled {
		t.Fatalf("expected throttled during backoff, got %+v", r)
	}

	// Failure 2 -> 30m backoff.
	clk.Advance(5 * time.Minute)
	res = c.MaybeCheck(context.Background())
	if res.ConsecutiveFailures != 2 || c.NextDelay() != 30*time.Minute {
		t.Fatalf("after 2nd failure: failures=%d delay=%v", res.ConsecutiveFailures, c.NextDelay())
	}

	// Failure 3 -> 60m (capped at MaxBackoff).
	clk.Advance(30 * time.Minute)
	res = c.MaybeCheck(context.Background())
	if res.ConsecutiveFailures != 3 || c.NextDelay() != 1*time.Hour {
		t.Fatalf("after 3rd failure: failures=%d delay=%v", res.ConsecutiveFailures, c.NextDelay())
	}

	// Failure 4 -> stays capped at 1h.
	clk.Advance(1 * time.Hour)
	res = c.MaybeCheck(context.Background())
	if res.ConsecutiveFailures != 4 || c.NextDelay() != 1*time.Hour {
		t.Fatalf("after 4th failure: failures=%d delay=%v", res.ConsecutiveFailures, c.NextDelay())
	}

	// Manual CheckNow succeeds -> resets failure counter and restores full 4h Interval.
	fail.Store(false)
	clk.Advance(1 * time.Minute)
	res = c.CheckNow(context.Background())
	if res.Err != nil || res.ConsecutiveFailures != 0 || c.NextDelay() != 4*time.Hour {
		t.Fatalf("after recovery: res=%+v delay=%v", res, c.NextDelay())
	}
	if savedCount.Load() != 1 {
		t.Fatalf("expected 1 SaveLastCheck after recovery, got %d", savedCount.Load())
	}
}

func TestCheckerBackgroundLoopAndNotify(t *testing.T) {
	base := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	clk := newFakeClock(base)
	hub := newFakeTimerHub()

	var calls atomic.Int32
	results := make(chan CheckResult, 8)

	c := NewChecker(CheckerConfig{
		Check: func(context.Context) error {
			calls.Add(1)
			return nil
		},
		Interval: 2 * time.Hour,
		Now:      clk.Now,
		NewTimer: hub.NewTimer,
		OnResult: func(r CheckResult) { results <- r },
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c.Start(ctx)
	c.Start(ctx) // idempotent

	// First check runs immediately because LastCheck is zero.
	select {
	case r := <-results:
		if r.Err != nil || r.Manual {
			t.Fatalf("first auto check unexpected: %+v", r)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for initial auto check")
	}

	// Next timer should wait 2h.
	if d := hub.WaitDelay(t); d != 2*time.Hour {
		t.Fatalf("timer delay = %v, want 2h", d)
	}

	// Advance clock by 2h and fire timer -> second check executes.
	clk.Advance(2 * time.Hour)
	hub.Fire(clk.Now())
	select {
	case r := <-results:
		if r.Err != nil {
			t.Fatalf("second auto check err: %v", r.Err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for second auto check")
	}

	if calls.Load() != 2 {
		t.Fatalf("calls = %d, want 2", calls.Load())
	}
	c.Stop()
	if c.Status().Running {
		t.Fatal("Status().Running should be false after Stop")
	}
}

func TestCheckerConcurrencyNoDuplicateInFlight(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var startOnce sync.Once
	var calls atomic.Int32

	c := NewChecker(CheckerConfig{
		Check: func(context.Context) error {
			calls.Add(1)
			startOnce.Do(func() { close(started) })
			<-release
			return nil
		},
		Interval: time.Hour,
	})

	var wg sync.WaitGroup
	wg.Add(1)
	var firstRes CheckResult
	go func() {
		defer wg.Done()
		firstRes = c.CheckNow(context.Background())
	}()
	<-started

	// Non-forced MaybeCheck skips immediately while in flight.
	if r := c.MaybeCheck(context.Background()); !r.Skipped || r.SkipReason != SkipInFlight {
		t.Fatalf("MaybeCheck while in flight = %+v, want SkipInFlight", r)
	}

	// Concurrent CheckNow coalesces onto the in-flight check.
	wg.Add(1)
	var secondRes CheckResult
	go func() {
		defer wg.Done()
		secondRes = c.CheckNow(context.Background())
	}()

	// Wait deterministically until the second CheckNow is waiting on inFlightDone.
	deadline := time.Now().Add(2 * time.Second)
	for {
		c.mu.Lock()
		w := c.inFlightWaiters
		c.mu.Unlock()
		if w >= 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for second CheckNow to coalesce")
		}
		time.Sleep(time.Millisecond)
	}

	// Cancelled CheckNow returns ctx.Err() without blocking forever.
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	if r := c.CheckNow(cctx); !errors.Is(r.Err, context.Canceled) {
		t.Fatalf("cancelled CheckNow err = %v, want context.Canceled", r.Err)
	}

	close(release)
	wg.Wait()

	if calls.Load() != 1 {
		t.Fatalf("Check invoked %d times, want 1", calls.Load())
	}
	if firstRes.Err != nil || secondRes.Err != nil || !secondRes.Manual {
		t.Fatalf("coalesced results unexpected: first=%+v second=%+v", firstRes, secondRes)
	}
}

func TestNewManagerChecker(t *testing.T) {
	errNet := errors.New("offline")
	var fail atomic.Bool
	mgr := New(Config{
		Current: "0.1.0",
		Updater: Funcs{
			CheckFunc: func(context.Context) (*Release, error) {
				if fail.Load() {
					return nil, errNet
				}
				return nil, nil
			},
		},
	})
	chk := NewManagerChecker(mgr, CheckerConfig{Interval: time.Hour})
	if res := chk.CheckNow(context.Background()); res.Err != nil {
		t.Fatalf("expected nil err when up to date, got %v", res.Err)
	}
	fail.Store(true)
	if res := chk.CheckNow(context.Background()); !errors.Is(res.Err, errNet) {
		t.Fatalf("expected errNet, got %v", res.Err)
	}
}

func TestParseUpdateCheckFlagAndReport(t *testing.T) {
	for _, tc := range []struct {
		args   []string
		want   string
		wantOK bool
	}{
		{[]string{"Inboxly"}, "", false},
		{[]string{"Inboxly", "--update-check"}, "", false},
		{[]string{"Inboxly", "--update-check", ""}, "", false},
		{[]string{"Inboxly", "--update-check", "/tmp/r.json"}, "/tmp/r.json", true},
		{[]string{"Dicta", "-psn_0_1", "--update-check", "r.json", "x"}, "r.json", true},
		{[]string{"--update-check", "r.json"}, "", false}, // args[0] is program name
	} {
		got, ok := ParseUpdateCheckFlag(tc.args)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("ParseUpdateCheckFlag(%q) = (%q, %v), want (%q, %v)", tc.args, got, ok, tc.want, tc.wantOK)
		}
	}

	var rep CheckReport
	rep.Running = "0.1.0"
	rep.Enabled = true
	rep.Found = "0.2.0"
	rep.RecordProgress(100, 1000)
	rep.RecordProgress(500, 1000)
	rep.RecordProgress(100, 5000) // fallback from delta to archive
	rep.RecordProgress(5000, 5000)
	if !slices.Equal(rep.Totals, []int64{1000, 5000}) || rep.Downloaded != 5000 {
		t.Fatalf("RecordProgress unexpected: totals=%v downloaded=%d", rep.Totals, rep.Downloaded)
	}

	out := filepath.Join(t.TempDir(), "report.json")
	if err := WriteCheckReport(out, rep); err != nil {
		t.Fatalf("WriteCheckReport: %v", err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var decoded CheckReport
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal report: %v", err)
	}
	if decoded.Found != "0.2.0" || !slices.Equal(decoded.Totals, []int64{1000, 5000}) {
		t.Errorf("decoded report mismatch: %+v", decoded)
	}
}
