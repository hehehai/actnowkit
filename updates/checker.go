package updates

// Checker schedules periodic background update checks with persistence
// hooks, throttling, manual forced checks, exponential error backoff,
// and an injectable clock/timer for deterministic tests.

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Default Checker timing constants.
const (
	DefaultCheckInterval  = 24 * time.Hour
	DefaultInitialBackoff = 15 * time.Minute
)

// Skip reasons returned in CheckResult.SkipReason.
const (
	SkipDisabled  = "disabled"
	SkipThrottled = "throttled"
	SkipInFlight  = "in_flight"
)

// CheckerConfig configures a Checker.
type CheckerConfig struct {
	// Check performs one update check. Required.
	Check func(ctx context.Context) error
	// Enabled reports whether automatic checks are allowed. Nil means true.
	// Manual CheckNow ignores Enabled.
	Enabled func() bool
	// Interval between automatic checks after a successful check.
	// Defaults to DefaultCheckInterval (24h).
	Interval time.Duration
	// MinInterval is the minimum elapsed time since LastCheck before a
	// non-forced MaybeCheck will run. Defaults to Interval; clamped to
	// [0, Interval].
	MinInterval time.Duration
	// InitialBackoff is the delay after the first consecutive failure.
	// Defaults to DefaultInitialBackoff (15m), capped at MaxBackoff.
	InitialBackoff time.Duration
	// MaxBackoff caps exponential error backoff. Defaults to Interval.
	MaxBackoff time.Duration
	// LoadLastCheck loads the persisted timestamp of the last successful
	// check (optional, called once during NewChecker).
	LoadLastCheck func() time.Time
	// SaveLastCheck persists the timestamp after each successful check.
	SaveLastCheck func(time.Time)
	// Now returns the current time. Defaults to time.Now.
	Now func() time.Time
	// NewTimer constructs a wait timer (optional, for deterministic tests).
	// Defaults to time.NewTimer.
	NewTimer func(d time.Duration) (ch <-chan time.Time, stop func())
	// OnResult is invoked (outside locks) after every non-coalesced check
	// attempt completes.
	OnResult func(CheckResult)
}

// CheckResult describes the outcome of a CheckNow or MaybeCheck call.
type CheckResult struct {
	Manual              bool
	Skipped             bool
	SkipReason          string
	CheckedAt           time.Time
	Err                 error
	ConsecutiveFailures int
	NextCheckAt         time.Time
}

// CheckerStatus is a point-in-time snapshot of a Checker's state.
type CheckerStatus struct {
	Running             bool
	Checking            bool
	LastCheck           time.Time
	LastAttempt         time.Time
	LastErr             error
	ConsecutiveFailures int
	NextCheckAt         time.Time
}

// Checker coordinates automatic and manual update checks safely across
// goroutines.
type Checker struct {
	cfg CheckerConfig

	mu              sync.Mutex
	lastCheck       time.Time
	lastAttempt     time.Time
	lastErr         error
	failures        int
	nextCheckAt     time.Time
	checking        bool
	inFlightDone    chan struct{}
	inFlightRes     CheckResult
	inFlightWaiters int

	running bool
	cancel  context.CancelFunc
	done    chan struct{}
	wake    chan struct{}
}

// NewChecker creates a Checker from cfg.
func NewChecker(cfg CheckerConfig) *Checker {
	if cfg.Interval <= 0 {
		cfg.Interval = DefaultCheckInterval
	}
	if cfg.MinInterval <= 0 || cfg.MinInterval > cfg.Interval {
		cfg.MinInterval = cfg.Interval
	}
	if cfg.MaxBackoff <= 0 {
		cfg.MaxBackoff = cfg.Interval
	}
	if cfg.InitialBackoff <= 0 {
		cfg.InitialBackoff = min(DefaultInitialBackoff, cfg.MaxBackoff)
	} else if cfg.InitialBackoff > cfg.MaxBackoff {
		cfg.InitialBackoff = cfg.MaxBackoff
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.NewTimer == nil {
		cfg.NewTimer = defaultTimer
	}

	c := &Checker{
		cfg:  cfg,
		wake: make(chan struct{}, 1),
	}
	if cfg.LoadLastCheck != nil {
		if t := cfg.LoadLastCheck(); !t.IsZero() {
			c.lastCheck = t
			c.nextCheckAt = t.Add(cfg.Interval)
		}
	}
	return c
}

// NewManagerChecker creates a Checker wired to a Manager's Check method.
// If cfg.Check is nil, it invokes m.Check(ctx) and treats Phase == Failed
// as an error.
func NewManagerChecker(m *Manager, cfg CheckerConfig) *Checker {
	if cfg.Check == nil {
		cfg.Check = func(ctx context.Context) error {
			if m == nil {
				return errors.New("updates: nil manager")
			}
			st := m.Check(ctx)
			if st.Phase == Failed {
				if st.Err != nil {
					return st.Err
				}
				return errors.New("updates: check failed")
			}
			return nil
		}
	}
	return NewChecker(cfg)
}

func defaultTimer(d time.Duration) (<-chan time.Time, func()) {
	t := time.NewTimer(d)
	return t.C, func() { t.Stop() }
}

// Status returns a consistent snapshot of the Checker's current state.
func (c *Checker) Status() CheckerStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	return CheckerStatus{
		Running:             c.running,
		Checking:            c.checking,
		LastCheck:           c.lastCheck,
		LastAttempt:         c.lastAttempt,
		LastErr:             c.lastErr,
		ConsecutiveFailures: c.failures,
		NextCheckAt:         c.nextCheckAt,
	}
}

// NextDelay returns how long until the next automatic check is due from
// now (0 if due immediately).
func (c *Checker) NextDelay() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.nextDelayLocked(c.cfg.Now())
}

func (c *Checker) nextDelayLocked(now time.Time) time.Duration {
	if c.nextCheckAt.IsZero() {
		return 0
	}
	if d := c.nextCheckAt.Sub(now); d > 0 {
		return d
	}
	return 0
}

func (c *Checker) backoffLocked(failures int) time.Duration {
	if failures <= 0 {
		return 0
	}
	d := c.cfg.InitialBackoff
	for i := 1; i < failures; i++ {
		if d >= c.cfg.MaxBackoff/2 {
			return c.cfg.MaxBackoff
		}
		d *= 2
	}
	return min(d, c.cfg.MaxBackoff)
}

// Start launches the background scheduling loop until ctx is canceled or
// Stop is called. Calling Start while already running is a no-op.
func (c *Checker) Start(ctx context.Context) {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return
	}
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	c.running = true
	c.cancel = cancel
	c.done = done
	c.mu.Unlock()

	go func() {
		defer func() {
			c.mu.Lock()
			c.running = false
			c.cancel = nil
			close(done)
			c.mu.Unlock()
		}()
		c.loop(runCtx)
	}()
}

// Stop cancels the background scheduling loop and waits for it to exit.
func (c *Checker) Stop() {
	c.mu.Lock()
	cancel := c.cancel
	done := c.done
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

// Notify wakes the background scheduler (for example when the user toggles
// automatic checks on, or changes persisted LastCheck).
func (c *Checker) Notify() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

func (c *Checker) loop(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		delay := c.NextDelay()
		if delay == 0 {
			if c.enabled() {
				c.runCheck(ctx, false, false)
				if ctx.Err() != nil {
					return
				}
				delay = c.NextDelay()
				if delay <= 0 {
					delay = c.cfg.Interval
				}
			} else {
				delay = c.cfg.Interval
			}
		}

		ch, stop := c.cfg.NewTimer(delay)
		select {
		case <-ctx.Done():
			stop()
			return
		case <-c.wake:
			stop()
		case <-ch:
			stop()
		}
	}
}

func (c *Checker) enabled() bool {
	return c.cfg.Enabled == nil || c.cfg.Enabled()
}

// MaybeCheck runs an automatic check if enabled and outside the throttle
// (MinInterval) and error-backoff windows. Otherwise it returns a skipped
// CheckResult immediately.
func (c *Checker) MaybeCheck(ctx context.Context) CheckResult {
	if !c.enabled() {
		return CheckResult{Skipped: true, SkipReason: SkipDisabled}
	}
	return c.runCheck(ctx, false, true)
}

// CheckNow forces an immediate check regardless of Enabled, throttle, or
// error backoff. If another check is already in flight, CheckNow waits
// for it to finish (or ctx cancellation) rather than starting a duplicate
// concurrent request.
func (c *Checker) CheckNow(ctx context.Context) CheckResult {
	return c.runCheck(ctx, true, false)
}

func (c *Checker) runCheck(ctx context.Context, manual, checkMinInterval bool) CheckResult {
	c.mu.Lock()
	if c.checking {
		if !manual {
			c.mu.Unlock()
			return CheckResult{Skipped: true, SkipReason: SkipInFlight}
		}
		wait := c.inFlightDone
		c.inFlightWaiters++
		c.mu.Unlock()
		defer func() {
			c.mu.Lock()
			c.inFlightWaiters--
			c.mu.Unlock()
		}()
		select {
		case <-wait:
			c.mu.Lock()
			res := c.inFlightRes
			res.Manual = true
			c.mu.Unlock()
			return res
		case <-ctx.Done():
			return CheckResult{Manual: true, Err: ctx.Err()}
		}
	}

	now := c.cfg.Now()
	if !manual {
		// Respect backoff window after failures.
		if c.failures > 0 && !c.nextCheckAt.IsZero() && now.Before(c.nextCheckAt) {
			next := c.nextCheckAt
			c.mu.Unlock()
			return CheckResult{
				Skipped:             true,
				SkipReason:          SkipThrottled,
				ConsecutiveFailures: c.failures,
				NextCheckAt:         next,
			}
		}
		// Respect MinInterval / Interval throttle after last successful check.
		limit := c.cfg.Interval
		if checkMinInterval {
			limit = c.cfg.MinInterval
		}
		if !c.lastCheck.IsZero() && now.Sub(c.lastCheck) < limit {
			next := c.lastCheck.Add(limit)
			c.mu.Unlock()
			return CheckResult{
				Skipped:     true,
				SkipReason:  SkipThrottled,
				NextCheckAt: next,
			}
		}
	}

	done := make(chan struct{})
	c.checking = true
	c.inFlightDone = done
	c.mu.Unlock()

	var err error
	if c.cfg.Check == nil {
		err = errors.New("updates: CheckerConfig.Check is nil")
	} else {
		err = c.cfg.Check(ctx)
	}
	finishedAt := c.cfg.Now()

	c.mu.Lock()
	c.lastAttempt = finishedAt
	c.lastErr = err
	var nextAt time.Time
	if err == nil {
		c.failures = 0
		c.lastCheck = finishedAt
		nextAt = finishedAt.Add(c.cfg.Interval)
	} else {
		c.failures++
		nextAt = finishedAt.Add(c.backoffLocked(c.failures))
	}
	c.nextCheckAt = nextAt
	res := CheckResult{
		Manual:              manual,
		CheckedAt:           finishedAt,
		Err:                 err,
		ConsecutiveFailures: c.failures,
		NextCheckAt:         nextAt,
	}
	c.inFlightRes = res
	c.checking = false
	close(done)
	c.mu.Unlock()

	if err == nil && c.cfg.SaveLastCheck != nil {
		c.cfg.SaveLastCheck(finishedAt)
	}
	if c.cfg.OnResult != nil {
		c.cfg.OnResult(res)
	}
	c.Notify()
	return res
}
