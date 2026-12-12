// Package notchshare lets the family's apps with a notch panel (Inboxly,
// Refto) share the notch: one panel at a time. Hovering the notch opens
// the panel of one app only, the owner: the one used last (its panel
// opened last) among those running with their notch on; a switch on top
// of the panel hands it to another (SwitchTo), which opens in place and
// becomes the one used last.
//
// Each app writes only its own file, notch/apps/<bundle id>.json in the
// family directory (atomic writes, family.WriteJSON): its pid and
// executable, whether its notch is on, whether its panel is open, when
// it was used last, and a heartbeat. Every app reads the others' files
// and finds the same owner by the same rule (Owner), so two apps hovered
// at once never both open, with no lock. A switch is notch/switch.json
// (under the family lock "notch"), naming the app the panel goes to; a
// fresh switch names the owner until that app writes its own use.
// Writes post family.TopicNotch (notify_post on macOS); the others read
// again. An app whose process is gone, runs another executable or missed
// its heartbeats is out (crashed, hung): the next owner takes over.
//
// The package does not draw: the apps' MyGo (0.10 or 1.0) panels call
// it. It needs nothing of MyGo, so that an app on any MyGo version joins.
//
// Older apps (before this package) write no file and still open their
// panel on their own: Legacy names those running, for a line in the
// log; the new app opens as before, the two panels may show together
// until the old app is updated.
package notchshare

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/hehehai/actnowkit/family"
	"github.com/hehehai/actnowkit/runtime"
)

// Kind is the files' schema kind ("actnow.notch/1").
const Kind = "notch"

// Defaults.
const (
	// BeatEvery is how often an app writes its heartbeat; one silent
	// for StaleAfter is out.
	BeatEvery  = 10 * time.Second
	StaleAfter = 3 * BeatEvery
	// SwitchFresh is how long a switch names the owner before the app
	// switched to writes its own use.
	SwitchFresh = 1500 * time.Millisecond
)

// Member is notch/apps/<bundle id>.json.
type Member struct {
	Schema   string       `json:"schema"`
	BundleID string       `json:"bundleId"`
	Name     string       `json:"name"`
	PID      int          `json:"pid"`
	Exe      string       `json:"exe,omitempty"`
	Version  string       `json:"version,omitempty"`
	Enabled  bool         `json:"enabled"`
	Open     bool         `json:"open"`
	LastUsed time.Time    `json:"lastUsed,omitzero"`
	Beat     time.Time    `json:"beat"`
	Extra    family.Extra `json:"-"`
}

func (m *Member) UnmarshalJSON(b []byte) error {
	type plain Member
	return family.UnmarshalKnown(b, (*plain)(m), &m.Extra)
}

func (m Member) MarshalJSON() ([]byte, error) {
	type plain Member
	return family.MarshalKnown(plain(m), m.Extra)
}

// Switch is notch/switch.json: the panel handed from one app to another.
type Switch struct {
	Schema string       `json:"schema"`
	From   string       `json:"from"`
	To     string       `json:"to"`
	Seq    int64        `json:"seq"`
	At     time.Time    `json:"at"`
	Extra  family.Extra `json:"-"`
}

func (s *Switch) UnmarshalJSON(b []byte) error {
	type plain Switch
	return family.UnmarshalKnown(b, (*plain)(s), &s.Extra)
}

func (s Switch) MarshalJSON() ([]byte, error) {
	type plain Switch
	return family.MarshalKnown(plain(s), s.Extra)
}

// Paths.
func appsDir(d family.Dir) string               { return filepath.Join(d.Root, "notch", "apps") }
func memberFile(d family.Dir, id string) string { return filepath.Join(appsDir(d), id+".json") }
func switchFile(d family.Dir) string            { return filepath.Join(d.Root, "notch", "switch.json") }

// Self is the app joining.
type Self struct {
	BundleID string // "dev.hehehai.inboxly"
	Name     string // "Inboxly", what the switch shows
	Version  string
}

// Peer is an app sharing the notch, as the switch lists them.
type Peer struct {
	BundleID string
	Name     string
	Open     bool
	LastUsed time.Time
	Self     bool
}

// Options are Join's.
type Options struct {
	Dir     family.Dir
	Self    Self
	Enabled bool // the app's notch is on
	// Now is the clock (tests); nil time.Now.
	Now func() time.Time
	// Alive says whether a member's process runs (tests); nil: its pid
	// runs its executable (runtime.Live).
	Alive func(Member) bool
	// Post runs the callbacks (OnChange, OnSwitchedTo) on the app's main
	// thread; nil runs them on the watcher's goroutine.
	Post func(func())
	// NoWatch skips the notifications' goroutine and the heartbeat's
	// (tests drive Reload and Beat).
	NoWatch bool
}

// Share is an app's part in the notch's sharing.
type Share struct {
	o Options

	mu       sync.Mutex
	me       Member
	seen     int64 // the last switch handled
	onChange []func()
	onSwitch []func()
	w        *family.Watcher
	stop     chan struct{}
	left     bool
}

// Join writes the app's file and starts its heartbeat and the watch.
func Join(o Options) (*Share, error) {
	if o.Self.BundleID == "" {
		return nil, errors.New("notchshare: no bundle id")
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Alive == nil {
		o.Alive = func(m Member) bool { return runtime.Live(runtime.File{PID: m.PID, Exe: m.Exe}) }
	}
	if o.Post == nil {
		o.Post = func(fn func()) { fn() }
	}
	exe, _ := os.Executable()
	s := &Share{o: o, stop: make(chan struct{})}
	s.me = Member{BundleID: o.Self.BundleID, Name: o.Self.Name, Version: o.Self.Version,
		PID: os.Getpid(), Exe: exe, Enabled: o.Enabled}
	if sw, err := readSwitch(o.Dir); err == nil {
		s.seen = sw.Seq // a switch of before this run is not for it
	}
	if err := s.write(); err != nil {
		return nil, err
	}
	if !o.NoWatch {
		if w, err := o.Dir.Watch(family.TopicNotch); err == nil {
			s.w = w
			go func() {
				for range w.C {
					s.Reload()
				}
			}()
		}
		go s.beats()
	}
	return s, nil
}

// beats writes the heartbeat every BeatEvery until Leave.
func (s *Share) beats() {
	t := time.NewTicker(BeatEvery)
	defer t.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-t.C:
			s.Beat()
		}
	}
}

// Beat writes the heartbeat now (tests; the goroutine's).
func (s *Share) Beat() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.left {
		_ = s.writeLocked(false)
	}
}

func (s *Share) write() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeLocked(true)
}

// writeLocked writes the app's file; post tells the others (a change of
// state, not a heartbeat).
func (s *Share) writeLocked(post bool) error {
	s.me.Schema = family.SchemaOf(Kind, 1)
	s.me.Beat = s.o.Now().UTC()
	if err := family.WriteJSON(memberFile(s.o.Dir, s.me.BundleID), s.me); err != nil {
		return err
	}
	if post {
		_ = s.o.Dir.Post(family.TopicNotch)
	}
	return nil
}

// Leave removes the app's file (at quit) and stops.
func (s *Share) Leave() {
	s.mu.Lock()
	if s.left {
		s.mu.Unlock()
		return
	}
	s.left = true
	close(s.stop)
	w := s.w
	s.mu.Unlock()
	if w != nil {
		w.Close()
	}
	_ = os.Remove(memberFile(s.o.Dir, s.o.Self.BundleID))
	_ = s.o.Dir.Post(family.TopicNotch)
}

// SetEnabled follows the app's notch setting.
func (s *Share) SetEnabled(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.me.Enabled == on {
		return
	}
	s.me.Enabled = on
	if !on {
		s.me.Open = false
	}
	_ = s.writeLocked(true)
}

// Opened says the app's panel opened (by the pointer, a switch): it is
// the one used last.
func (s *Share) Opened() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.me.Open, s.me.LastUsed = true, s.o.Now().UTC()
	_ = s.writeLocked(true)
}

// Closed says the app's panel closed.
func (s *Share) Closed() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.me.Open {
		return
	}
	s.me.Open = false
	_ = s.writeLocked(true)
}

// members are the apps sharing the notch now, the app itself as it is
// in memory: running, their notch on.
func (s *Share) members() []Member {
	s.mu.Lock()
	me := s.me
	s.mu.Unlock()
	out := []Member{}
	if me.Enabled {
		out = append(out, me)
	}
	ents, _ := os.ReadDir(appsDir(s.o.Dir))
	now := s.o.Now()
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".json")
		if id == me.BundleID {
			continue
		}
		var m Member
		path := filepath.Join(appsDir(s.o.Dir), e.Name())
		if err := family.Load(path, Kind, 1, &m); err != nil {
			var ce *family.CorruptError
			if errors.As(err, &ce) {
				_ = family.Quarantine(path)
			}
			continue
		}
		if !m.Enabled || m.BundleID != id || now.Sub(m.Beat) > StaleAfter || !s.o.Alive(m) {
			continue
		}
		out = append(out, m)
	}
	return out
}

// rank orders members: used last first; ties by the family's table
// order, then the bundle id.
func rank(ms []Member) {
	order := func(id string) int {
		for i, a := range family.Apps {
			if a.BundleID == id {
				return i
			}
		}
		return len(family.Apps)
	}
	sort.SliceStable(ms, func(i, j int) bool {
		a, b := ms[i], ms[j]
		if !a.LastUsed.Equal(b.LastUsed) {
			return a.LastUsed.After(b.LastUsed)
		}
		if oa, ob := order(a.BundleID), order(b.BundleID); oa != ob {
			return oa < ob
		}
		return a.BundleID < b.BundleID
	})
}

// Owner is the bundle id of the app whose panel opens as the notch is
// hovered ("" none: no app shares it, or this one's notch is off and no
// other's on).
func (s *Share) Owner() string {
	ms := s.members()
	if len(ms) == 0 {
		return ""
	}
	if sw, err := readSwitch(s.o.Dir); err == nil && s.o.Now().Sub(sw.At) <= SwitchFresh {
		for _, m := range ms {
			if m.BundleID == sw.To && !m.LastUsed.After(sw.At) {
				return sw.To // handed over: until it writes its own use
			}
		}
	}
	rank(ms)
	return ms[0].BundleID
}

// MayOpen says whether the app's panel may open as the notch is hovered:
// it is the owner (alone, it always is while its notch is on).
func (s *Share) MayOpen() bool {
	s.mu.Lock()
	id, on := s.me.BundleID, s.me.Enabled
	s.mu.Unlock()
	if !on {
		return false
	}
	o := s.Owner()
	return o == "" || o == id
}

// OthersOpen says whether another app's panel is open (a pop of this
// app's waits).
func (s *Share) OthersOpen() bool {
	s.mu.Lock()
	id := s.me.BundleID
	s.mu.Unlock()
	for _, m := range s.members() {
		if m.BundleID != id && m.Open {
			return true
		}
	}
	return false
}

// Peers are the apps sharing the notch, this one among them, in the
// family's table order (the switch's): only with two or more is there a
// switch to show.
func (s *Share) Peers() []Peer {
	s.mu.Lock()
	id := s.me.BundleID
	s.mu.Unlock()
	ms := s.members()
	out := make([]Peer, 0, len(ms))
	for _, m := range ms {
		out = append(out, Peer{BundleID: m.BundleID, Name: m.Name, Open: m.Open, LastUsed: m.LastUsed, Self: m.BundleID == id})
	}
	order := func(id string) int {
		for i, a := range family.Apps {
			if a.BundleID == id {
				return i
			}
		}
		return len(family.Apps)
	}
	slices.SortStableFunc(out, func(a, b Peer) int {
		if d := order(a.BundleID) - order(b.BundleID); d != 0 {
			return d
		}
		return strings.Compare(a.BundleID, b.BundleID)
	})
	return out
}

// SwitchTo hands the panel to the app to: this app's panel is closed by
// its caller (at once), to opens its own in place.
func (s *Share) SwitchTo(to string) error {
	s.mu.Lock()
	from := s.me.BundleID
	s.me.Open = false
	_ = s.writeLocked(false)
	s.mu.Unlock()
	var sw Switch
	err := s.o.Dir.Update(context.Background(), "notch", switchFile(s.o.Dir), Kind, 1, &sw, func(bool) error {
		sw.Schema = family.SchemaOf(Kind, 1)
		sw.From, sw.To, sw.At = from, to, s.o.Now().UTC()
		sw.Seq++
		return nil
	})
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.seen = max(s.seen, sw.Seq)
	s.mu.Unlock()
	return s.o.Dir.Post(family.TopicNotch)
}

// OnChange runs fn (by Options.Post) as another app's state changes: the
// switch to redraw.
func (s *Share) OnChange(fn func()) {
	s.mu.Lock()
	s.onChange = append(s.onChange, fn)
	s.mu.Unlock()
}

// OnSwitchedTo runs fn (by Options.Post) as another app hands the panel
// to this one: open it in place.
func (s *Share) OnSwitchedTo(fn func()) {
	s.mu.Lock()
	s.onSwitch = append(s.onSwitch, fn)
	s.mu.Unlock()
}

// Reload reads the switch again and runs the callbacks (the watch's; tests).
func (s *Share) Reload() {
	s.mu.Lock()
	id, seen := s.me.BundleID, s.seen
	change, sws := slices.Clone(s.onChange), slices.Clone(s.onSwitch)
	s.mu.Unlock()
	switched := false
	if sw, err := readSwitch(s.o.Dir); err == nil && sw.Seq > seen {
		s.mu.Lock()
		s.seen = sw.Seq
		s.mu.Unlock()
		switched = sw.To == id && s.o.Now().Sub(sw.At) <= SwitchFresh
	}
	s.o.Post(func() {
		if switched {
			for _, fn := range sws {
				fn()
			}
		}
		for _, fn := range change {
			fn()
		}
	})
}

func readSwitch(d family.Dir) (Switch, error) {
	var sw Switch
	err := family.Load(switchFile(d), Kind, 1, &sw)
	return sw, err
}

// NotchApps are the family's apps with a notch panel, by bundle id: the
// ones Legacy looks for.
var NotchApps = map[string]string{
	"dev.hehehai.inboxly": "Inboxly",
	"dev.hehehai.refto":   "Refto",
}

// Legacy names the apps with a notch panel running without a file here
// (older versions, which open their panel on their own), of running: the
// bundle ids of the apps running (the caller's: NSWorkspace, lsappinfo).
func (s *Share) Legacy(running []string) []string {
	have := map[string]bool{}
	s.mu.Lock()
	have[s.me.BundleID] = true
	s.mu.Unlock()
	ents, _ := os.ReadDir(appsDir(s.o.Dir))
	for _, e := range ents {
		have[strings.TrimSuffix(e.Name(), ".json")] = true
	}
	var out []string
	for _, id := range running {
		if name, ok := NotchApps[id]; ok && !have[id] {
			out = append(out, name)
		}
	}
	return out
}
