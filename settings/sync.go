package settings

// FamilySync keeps an app's shared settings in step with the ActNow
// family's settings.json (family spec §9): language, proxy, Hugging Face
// endpoints, and models root. Each key has a follow flag in FamilyState:
// following keys sync bidirectionally; non-following keys stay local.
//
// All async operations (Join, Pull, Changed) return immediately and
// execute in FIFO order on a single background goroutine; Wait blocks
// until queued work completes.

import (
	"context"
	"slices"
	"sync"

	"github.com/hehehai/actnowkit/family"
)

// Snapshot is the projection of an app's own settings onto the family's
// shared keys and follow/conflict state.
type Snapshot struct {
	Family FamilyState
	// Values maps each shared key (e.g. KeyLanguage, KeyProxy,
	// KeyHFEndpoints, KeyModelsRoot) to its value in family form
	// (e.g. "" HFEndpoints represented as EndpointsAuto).
	Values map[string]string
}

// SyncAdapter bridges an app's own settings store to FamilySync.
type SyncAdapter interface {
	// Snapshot returns the app's current shared settings snapshot.
	Snapshot() Snapshot
	// Defaults returns the app's fresh-install default values in family form.
	Defaults() map[string]string
	// ApplyFamily persists updated Follow/Conflicts after Join migration.
	ApplyFamily(ctx context.Context, state FamilyState) error
	// ApplyValues persists shared key values pulled from the family file.
	ApplyValues(ctx context.Context, values map[string]string) error
}

// SyncFuncs adapts plain functions to SyncAdapter.
type SyncFuncs struct {
	SnapshotFunc    func() Snapshot
	DefaultsFunc    func() map[string]string
	ApplyFamilyFunc func(ctx context.Context, state FamilyState) error
	ApplyValuesFunc func(ctx context.Context, values map[string]string) error
}

func (f SyncFuncs) Snapshot() Snapshot {
	if f.SnapshotFunc == nil {
		return Snapshot{}
	}
	return f.SnapshotFunc()
}

func (f SyncFuncs) Defaults() map[string]string {
	if f.DefaultsFunc == nil {
		return nil
	}
	return f.DefaultsFunc()
}

func (f SyncFuncs) ApplyFamily(ctx context.Context, state FamilyState) error {
	if f.ApplyFamilyFunc == nil {
		return nil
	}
	return f.ApplyFamilyFunc(ctx, state)
}

func (f SyncFuncs) ApplyValues(ctx context.Context, values map[string]string) error {
	if f.ApplyValuesFunc == nil {
		return nil
	}
	return f.ApplyValuesFunc(ctx, values)
}

// SyncConfig configures a FamilySync bridge.
type SyncConfig struct {
	// Dir is the family directory containing settings.json.
	Dir family.Dir
	// BundleID identifies this app in settings.json updatedBy.
	BundleID string
	// Adapter bridges the app's own settings service.
	Adapter SyncAdapter
	// Keys lists the shared keys to synchronize; defaults to Keys.
	Keys []string
	// ReadOnly reports whether writes to the family directory are suppressed
	// (for example when running in a test sandbox or incompatible schema).
	ReadOnly func() bool
	// DefaultInUse reports that the app's default models folder already holds
	// models, so Join treats models.root as chosen rather than default.
	DefaultInUse func() bool
	// Logf receives diagnostic messages; nil disables logging.
	Logf func(format string, args ...any)
}

type famSeenValue struct {
	value string
	set   bool
}

// FamilySync synchronizes an app's shared settings with family settings.json.
type FamilySync struct {
	dir          family.Dir
	bundleID     string
	adapter      SyncAdapter
	keys         []string
	readOnly     func() bool
	defaultInUse func() bool
	logf         func(string, ...any)

	q    serialQueue
	seen map[string]famSeenValue // accessed only by the serial queue
}

// NewFamilySync constructs a FamilySync from cfg.
func NewFamilySync(cfg SyncConfig) *FamilySync {
	keys := slices.Clone(cfg.Keys)
	if len(keys) == 0 {
		keys = slices.Clone(Keys)
	}
	logf := cfg.Logf
	if logf == nil {
		logf = func(string, ...any) {}
	}
	return &FamilySync{
		dir:          cfg.Dir,
		bundleID:     cfg.BundleID,
		adapter:      cfg.Adapter,
		keys:         keys,
		readOnly:     cfg.ReadOnly,
		defaultInUse: cfg.DefaultInUse,
		logf:         logf,
		seen:         map[string]famSeenValue{},
	}
}

// Join merges the app's settings with the family's on first start
// (family spec §9.4), then pulls the family's values.
func (s *FamilySync) Join() { s.q.do(s.join) }

// Pull reads family settings.json and applies updated values for keys the
// app follows (called on family TopicSettings notifications and app activation).
func (s *FamilySync) Pull() { s.q.do(s.pull) }

// Changed handles a local settings change: keys that follow propagate to
// family settings.json; a key that just re-enabled following takes the
// family's value (or seeds the family if the family has none).
func (s *FamilySync) Changed(oldSnap, newSnap Snapshot) {
	oldCopy := cloneSnapshot(oldSnap)
	newCopy := cloneSnapshot(newSnap)
	s.q.do(func() { s.push(oldCopy, newCopy) })
}

// Wait blocks until all queued Join/Pull/Changed operations complete.
func (s *FamilySync) Wait() { s.q.wait() }

// FamilyValue reads the family's current value for key from settings.json
// (for UI conflict hints such as "Other ActNow apps use…").
func (s *FamilySync) FamilyValue(key string) (string, bool) {
	fs, _, err := Read(s.dir)
	if err != nil {
		return "", false
	}
	return fs.Get(key)
}

func (s *FamilySync) isReadOnly() bool {
	return s.readOnly != nil && s.readOnly()
}

func (s *FamilySync) join() {
	if s.adapter == nil {
		return
	}
	cur := s.adapter.Snapshot()
	if !cur.Family.Joined() && !s.isReadOnly() {
		def := s.adapter.Defaults()
		local := map[string]Local{}
		for _, key := range s.keys {
			v := cur.Values[key]
			l := Local{Value: v, IsDefault: SameShared(key, v, def[key])}
			if key == KeyModelsRoot && l.IsDefault && s.defaultInUse != nil {
				l.InUse = s.defaultInUse()
			}
			local[key] = l
		}
		out, err := Migrate(context.Background(), s.dir, s.bundleID, local)
		if err != nil {
			s.logf("family: merging the settings: %v", err)
			return
		}
		next := FamilyState{Follow: map[string]bool{}}
		for _, o := range out {
			next.Follow[o.Key] = o.Follow
			if o.Conflict {
				if next.Conflicts == nil {
					next.Conflicts = map[string]string{}
				}
				next.Conflicts[o.Key] = o.Family
			}
		}
		if err := s.adapter.ApplyFamily(context.Background(), next); err != nil {
			s.logf("family: %v", err)
			return
		}
	}
	s.pull()
}

func (s *FamilySync) pull() {
	if s.adapter == nil {
		return
	}
	fs, _, err := Read(s.dir)
	if err != nil {
		s.logf("family: settings: %v", err)
		return
	}
	cur := s.adapter.Snapshot()
	if !cur.Family.Joined() {
		return
	}
	def := s.adapter.Defaults()
	take := map[string]string{}
	var seed []string
	for _, key := range s.keys {
		v, ok := fs.Get(key)
		now := famSeenValue{v, ok}
		prev, known := s.seen[key]
		s.seen[key] = now
		if !cur.Family.Follows(key) {
			continue
		}
		own := cur.Values[key]
		switch {
		case !ok:
			// Family has no value (e.g. folder reset): re-seed when app differs from default.
			if !SameShared(key, own, def[key]) {
				seed = append(seed, key)
			}
		case known && prev == now:
			// Unchanged since the last read: do not undo an in-flight local change.
		case !SameShared(key, own, v):
			take[key] = v
		}
	}
	if len(take) > 0 {
		if err := s.adapter.ApplyValues(context.Background(), take); err != nil {
			s.logf("family: %v", err)
		}
	}
	for _, key := range seed {
		s.write(key, cur.Values[key])
	}
}

func (s *FamilySync) push(oldSnap, newSnap Snapshot) {
	if s.adapter == nil || !newSnap.Family.Joined() || s.isReadOnly() {
		return
	}
	var fs Settings
	read := false
	for _, key := range s.keys {
		if !newSnap.Family.Follows(key) {
			continue
		}
		started := !oldSnap.Family.Follows(key) || !oldSnap.Family.Joined()
		nv := newSnap.Values[key]
		if !started && SameShared(key, oldSnap.Values[key], nv) {
			continue
		}
		if !read {
			var err error
			if fs, _, err = Read(s.dir); err != nil {
				s.logf("family: settings: %v", err)
				return
			}
			read = true
		}
		fv, set := fs.Get(key)
		switch {
		case set && SameShared(key, nv, fv):
			s.seen[key] = famSeenValue{fv, true}
		case set && started && oldSnap.Family.Joined():
			// Re-enabled following: adopt the family's current value.
			s.seen[key] = famSeenValue{fv, true}
			if err := s.adapter.ApplyValues(context.Background(), map[string]string{key: fv}); err != nil {
				s.logf("family: %v", err)
			}
		case started && !oldSnap.Family.Joined():
			// Joined just now: Join immediately runs Pull next.
		default:
			s.write(key, nv)
		}
	}
}

func (s *FamilySync) write(key, value string) {
	if s.isReadOnly() {
		return
	}
	if _, err := Normalize(key, value); err != nil {
		s.logf("family: %s: %v", key, err)
		return
	}
	fs, err := Set(context.Background(), s.dir, s.bundleID, key, value)
	if err != nil {
		s.logf("family: settings: %v", err)
		return
	}
	v, ok := fs.Get(key)
	s.seen[key] = famSeenValue{v, ok}
}

func cloneSnapshot(s Snapshot) Snapshot {
	out := Snapshot{Family: s.Family.Clone()}
	if s.Values != nil {
		out.Values = make(map[string]string, len(s.Values))
		for k, v := range s.Values {
			out.Values[k] = v
		}
	}
	return out
}

// serialQueue runs closures sequentially on a single background goroutine.
type serialQueue struct {
	mu      sync.Mutex
	cond    *sync.Cond
	queue   []func()
	running bool
}

func (x *serialQueue) do(fn func()) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.queue = append(x.queue, fn)
	if !x.running {
		x.running = true
		go x.run()
	}
}

func (x *serialQueue) run() {
	for {
		x.mu.Lock()
		if len(x.queue) == 0 {
			x.running = false
			if x.cond != nil {
				x.cond.Broadcast()
			}
			x.mu.Unlock()
			return
		}
		fn := x.queue[0]
		x.queue = x.queue[1:]
		x.mu.Unlock()
		fn()
	}
}

func (x *serialQueue) wait() {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.cond == nil {
		x.cond = sync.NewCond(&x.mu)
	}
	for x.running || len(x.queue) > 0 {
		x.cond.Wait()
	}
}
