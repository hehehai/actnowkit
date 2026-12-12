package notchshare

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/hehehai/actnowkit/family"
)

const (
	inboxly = "dev.hehehai.inboxly"
	refto   = "dev.hehehai.refto"
)

// world is a family directory and a clock the shares of a test use, and
// which apps are alive.
type world struct {
	d    family.Dir
	now  time.Time
	dead map[string]bool
	mu   sync.Mutex
}

func newWorld(t *testing.T) *world {
	return &world{d: family.At(t.TempDir()), now: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC), dead: map[string]bool{}}
}

func (w *world) clock() time.Time { w.mu.Lock(); defer w.mu.Unlock(); return w.now }
func (w *world) advance(d time.Duration) {
	w.mu.Lock()
	w.now = w.now.Add(d)
	w.mu.Unlock()
}

func (w *world) join(t *testing.T, id, name string, on bool) *Share {
	t.Helper()
	s, err := Join(Options{Dir: w.d, Self: Self{BundleID: id, Name: name}, Enabled: on, Now: w.clock, NoWatch: true,
		Alive: func(m Member) bool { w.mu.Lock(); defer w.mu.Unlock(); return !w.dead[m.BundleID] }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Leave)
	return s
}

func TestAloneOwns(t *testing.T) {
	w := newWorld(t)
	a := w.join(t, inboxly, "Inboxly", true)
	if !a.MayOpen() || a.Owner() != inboxly {
		t.Fatalf("alone: may open %v, owner %q", a.MayOpen(), a.Owner())
	}
	if p := a.Peers(); len(p) != 1 || !p[0].Self {
		t.Errorf("peers %+v", p)
	}
	a.SetEnabled(false)
	if a.MayOpen() {
		t.Error("its notch off, it opens")
	}
}

func TestLastUsedOwnsAndTies(t *testing.T) {
	w := newWorld(t)
	a := w.join(t, inboxly, "Inboxly", true)
	b := w.join(t, refto, "Refto", true)
	// Neither used: the family's table order (Refto before Inboxly).
	if a.Owner() != refto || b.Owner() != refto || a.MayOpen() || !b.MayOpen() {
		t.Fatalf("unused: owners %q/%q", a.Owner(), b.Owner())
	}
	w.advance(time.Second)
	a.Opened()
	a.Closed()
	if a.Owner() != inboxly || b.Owner() != inboxly || !a.MayOpen() || b.MayOpen() {
		t.Fatalf("Inboxly used last: owners %q/%q", a.Owner(), b.Owner())
	}
	if p := b.Peers(); len(p) != 2 || p[0].BundleID != refto || p[1].BundleID != inboxly || !p[0].Self {
		t.Errorf("peers %+v", p)
	}
}

func TestOffAndGoneAreOut(t *testing.T) {
	w := newWorld(t)
	a := w.join(t, inboxly, "Inboxly", true)
	b := w.join(t, refto, "Refto", true)
	w.advance(time.Second)
	b.Opened()
	if !b.MayOpen() || a.MayOpen() {
		t.Fatal("Refto used last does not own")
	}
	b.SetEnabled(false) // its notch switched off
	if !a.MayOpen() || len(a.Peers()) != 1 {
		t.Errorf("Refto's notch off: Inboxly may open %v, peers %v", a.MayOpen(), a.Peers())
	}
	b.SetEnabled(true)
	w.dead[refto] = true // crashed
	if !a.MayOpen() {
		t.Error("Refto crashed: Inboxly does not take over")
	}
	w.dead[refto] = false
	w.advance(StaleAfter + time.Second) // hung: no heartbeat
	a.Beat()
	if !a.MayOpen() {
		t.Error("Refto silent: Inboxly does not take over")
	}
	b.Beat()
	if a.MayOpen() {
		t.Error("Refto beating again: Inboxly still owns")
	}
}

func TestSwitch(t *testing.T) {
	w := newWorld(t)
	a := w.join(t, inboxly, "Inboxly", true)
	b := w.join(t, refto, "Refto", true)
	w.advance(time.Second)
	a.Opened()
	got := 0
	b.OnSwitchedTo(func() { got++ })
	aGot := 0
	a.OnSwitchedTo(func() { aGot++ })
	w.advance(time.Second)
	if err := a.SwitchTo(refto); err != nil {
		t.Fatal(err)
	}
	// Before Refto writes its use: the switch names it.
	if a.MayOpen() || !b.MayOpen() {
		t.Fatalf("handed over: Inboxly may %v, Refto may %v", a.MayOpen(), b.MayOpen())
	}
	b.Reload()
	a.Reload()
	if got != 1 || aGot != 0 {
		t.Fatalf("switched-to callbacks: Refto %d, Inboxly %d", got, aGot)
	}
	b.Reload() // the same switch again: once
	if got != 1 {
		t.Errorf("a switch heard twice")
	}
	w.advance(100 * time.Millisecond)
	b.Opened()
	w.advance(SwitchFresh + time.Second) // the switch old: Refto used last
	if a.MayOpen() || !b.MayOpen() {
		t.Errorf("after: Inboxly may %v, Refto may %v", a.MayOpen(), b.MayOpen())
	}
	if !a.OthersOpen() || b.OthersOpen() {
		t.Errorf("others open: Inboxly sees %v, Refto %v", a.OthersOpen(), b.OthersOpen())
	}
}

// TestOneOwnerAtOnce: hovered at once, the apps find the same owner.
func TestOneOwnerAtOnce(t *testing.T) {
	w := newWorld(t)
	a := w.join(t, inboxly, "Inboxly", true)
	b := w.join(t, refto, "Refto", true)
	for i := range 200 {
		w.advance(time.Millisecond)
		if i%3 == 0 {
			a.Opened()
			a.Closed()
		} else if i%5 == 0 {
			b.Opened()
			b.Closed()
		}
		var wg sync.WaitGroup
		var ma, mb bool
		wg.Add(2)
		go func() { defer wg.Done(); ma = a.MayOpen() }()
		go func() { defer wg.Done(); mb = b.MayOpen() }()
		wg.Wait()
		if ma == mb {
			t.Fatalf("round %d: both %v", i, ma)
		}
	}
}

func TestCorruptAndLeave(t *testing.T) {
	w := newWorld(t)
	a := w.join(t, inboxly, "Inboxly", true)
	bad := memberFile(w.d, refto)
	if err := os.WriteFile(bad, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !a.MayOpen() || len(a.Peers()) != 1 {
		t.Error("a corrupt file counted")
	}
	if _, err := os.Stat(bad); !os.IsNotExist(err) {
		t.Error("the corrupt file was not set aside")
	}
	a.Leave()
	if _, err := os.Stat(memberFile(w.d, inboxly)); !os.IsNotExist(err) {
		t.Error("Leave kept the file")
	}
}

func TestLegacy(t *testing.T) {
	w := newWorld(t)
	a := w.join(t, inboxly, "Inboxly", true)
	got := a.Legacy([]string{refto, inboxly, "com.apple.finder"})
	if len(got) != 1 || got[0] != "Refto" {
		t.Errorf("legacy %v", got)
	}
	b := w.join(t, refto, "Refto", true)
	_ = b
	if got := a.Legacy([]string{refto}); len(got) != 0 {
		t.Errorf("Refto joined, still legacy: %v", got)
	}
	_ = filepath.Join
}
