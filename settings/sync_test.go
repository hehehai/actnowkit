package settings

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/hehehai/actnowkit/family"
)

type memSyncStore struct {
	mu       sync.Mutex
	family   FamilyState
	values   map[string]string
	defaults map[string]string
}

func newMemSyncStore(vals map[string]string) *memSyncStore {
	def := SharedValues("", "", "", "")
	cur := SharedValues("", "", "", "")
	for k, v := range vals {
		cur[k] = v
	}
	return &memSyncStore{values: cur, defaults: def}
}

func (m *memSyncStore) Snapshot() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make(map[string]string, len(m.values))
	for k, v := range m.values {
		cp[k] = v
	}
	return Snapshot{Family: m.family.Clone(), Values: cp}
}

func (m *memSyncStore) Defaults() map[string]string {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make(map[string]string, len(m.defaults))
	for k, v := range m.defaults {
		cp[k] = v
	}
	return cp
}

func (m *memSyncStore) ApplyFamily(_ context.Context, state FamilyState) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.family = state.Clone()
	return nil
}

func (m *memSyncStore) ApplyValues(_ context.Context, values map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, v := range values {
		m.values[k] = v
	}
	return nil
}

func (m *memSyncStore) update(fn func(fam *FamilyState, vals map[string]string)) (oldSnap, newSnap Snapshot) {
	m.mu.Lock()
	defer m.mu.Unlock()
	oldSnap = Snapshot{Family: m.family.Clone(), Values: copyMap(m.values)}
	fn(&m.family, m.values)
	newSnap = Snapshot{Family: m.family.Clone(), Values: copyMap(m.values)}
	return oldSnap, newSnap
}

func copyMap(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func TestFamilySyncJoinMigrateAndConflict(t *testing.T) {
	dir := family.Dir{Root: t.TempDir()}

	// App 1 has a chosen language and joins an empty family: seeds settings.json.
	store1 := newMemSyncStore(map[string]string{KeyLanguage: "zh-Hans", KeyProxy: "direct"})
	sync1 := NewFamilySync(SyncConfig{Dir: dir, BundleID: "dev.actnow.app1", Adapter: store1})
	sync1.Join()
	sync1.Wait()

	snap1 := store1.Snapshot()
	if !snap1.Family.Joined() {
		t.Fatal("app1 should be joined")
	}
	if v, ok := sync1.FamilyValue(KeyLanguage); !ok || v != "zh-Hans" {
		t.Fatalf("family language = (%q, %v), want zh-Hans", v, ok)
	}
	if v, ok := sync1.FamilyValue(KeyProxy); !ok || v != "direct" {
		t.Fatalf("family proxy = (%q, %v), want direct", v, ok)
	}

	// App 2 has default proxy (adopts family "direct"), custom language "en"
	// (conflicts with family "zh-Hans"), and default models.root while DefaultInUse=true.
	if _, err := Set(context.Background(), dir, "dev.actnow.app1", KeyModelsRoot, "/shared/models"); err != nil {
		t.Fatal(err)
	}
	store2 := newMemSyncStore(map[string]string{KeyLanguage: "en"})
	sync2 := NewFamilySync(SyncConfig{
		Dir:          dir,
		BundleID:     "dev.actnow.app2",
		Adapter:      store2,
		DefaultInUse: func() bool { return true },
	})
	sync2.Join()
	sync2.Wait()

	snap2 := store2.Snapshot()
	if !snap2.Family.Joined() {
		t.Fatal("app2 should be joined")
	}
	if snap2.Values[KeyProxy] != "direct" || !snap2.Family.Follows(KeyProxy) {
		t.Errorf("app2 should adopt proxy=direct and follow, got val=%q follow=%v", snap2.Values[KeyProxy], snap2.Family.Follows(KeyProxy))
	}
	if snap2.Values[KeyLanguage] != "en" || snap2.Family.Follows(KeyLanguage) || !snap2.Family.HasConflict(KeyLanguage) {
		t.Errorf("app2 language should conflict and keep own 'en': %+v", snap2)
	}
	if snap2.Family.Conflicts[KeyLanguage] != "zh-Hans" {
		t.Errorf("app2 language conflict value = %q, want zh-Hans", snap2.Family.Conflicts[KeyLanguage])
	}
	if snap2.Family.Follows(KeyModelsRoot) || !snap2.Family.HasConflict(KeyModelsRoot) {
		t.Errorf("app2 models.root with DefaultInUse should conflict and not follow: %+v", snap2.Family)
	}
}

func TestFamilySyncPushPullAndReFollow(t *testing.T) {
	dir := family.Dir{Root: t.TempDir()}
	store := newMemSyncStore(map[string]string{KeyLanguage: "en"})
	syncer := NewFamilySync(SyncConfig{Dir: dir, BundleID: "dev.actnow.refto", Adapter: store})
	syncer.Join()
	syncer.Wait()

	// Local change on a followed key pushes to family.
	oldS, newS := store.update(func(_ *FamilyState, vals map[string]string) {
		vals[KeyHFEndpoints] = EndpointsMirror
	})
	syncer.Changed(oldS, newS)
	syncer.Wait()

	if v, ok := syncer.FamilyValue(KeyHFEndpoints); !ok || v != EndpointsMirror {
		t.Fatalf("family hfEndpoints = (%q, %v), want mirror", v, ok)
	}

	// External update to family is pulled into local store.
	if _, err := Set(context.Background(), dir, "dev.actnow.inboxly", KeyLanguage, "ja"); err != nil {
		t.Fatal(err)
	}
	syncer.Pull()
	syncer.Wait()
	if got := store.Snapshot().Values[KeyLanguage]; got != "ja" {
		t.Fatalf("after Pull language = %q, want ja", got)
	}

	// Unfollow language: local change stays local and Pull ignores family updates.
	oldS, newS = store.update(func(fam *FamilyState, vals map[string]string) {
		fam.SetFollow(KeyLanguage, false)
		vals[KeyLanguage] = "fr"
	})
	syncer.Changed(oldS, newS)
	syncer.Wait()
	if v, _ := syncer.FamilyValue(KeyLanguage); v != "ja" {
		t.Fatalf("unfollowed change leaked to family: %q", v)
	}
	if _, err := Set(context.Background(), dir, "dev.actnow.inboxly", KeyLanguage, "de"); err != nil {
		t.Fatal(err)
	}
	syncer.Pull()
	syncer.Wait()
	if got := store.Snapshot().Values[KeyLanguage]; got != "fr" {
		t.Fatalf("Pull overwrote unfollowed language: %q", got)
	}

	// Re-follow language: immediately adopts family's current value ("de").
	oldS, newS = store.update(func(fam *FamilyState, _ map[string]string) {
		fam.SetFollow(KeyLanguage, true)
	})
	syncer.Changed(oldS, newS)
	syncer.Wait()
	if got := store.Snapshot().Values[KeyLanguage]; got != "de" {
		t.Fatalf("re-follow should adopt family 'de', got %q", got)
	}

	// Invalid local proxy logs and does not corrupt family file.
	oldS, newS = store.update(func(_ *FamilyState, vals map[string]string) {
		vals[KeyProxy] = "ftp://invalid"
	})
	syncer.Changed(oldS, newS)
	syncer.Wait()
	if v, ok := syncer.FamilyValue(KeyProxy); ok && v == "ftp://invalid" {
		t.Fatalf("invalid proxy should not be written to family")
	}
}

func TestFamilySyncReadOnlyAndReseed(t *testing.T) {
	dir := family.Dir{Root: t.TempDir()}
	store := newMemSyncStore(map[string]string{KeyLanguage: "zh-Hans"})

	// ReadOnly suppresses writes during Join.
	roSync := NewFamilySync(SyncConfig{
		Dir:      dir,
		BundleID: "dev.actnow.test",
		Adapter:  store,
		ReadOnly: func() bool { return true },
	})
	roSync.Join()
	roSync.Wait()
	if _, ok := roSync.FamilyValue(KeyLanguage); ok {
		t.Fatal("ReadOnly Join should not write settings.json")
	}

	// Writable join seeds family, then resetting settings.json triggers reseed on Pull.
	rwSync := NewFamilySync(SyncConfig{Dir: dir, BundleID: "dev.actnow.test", Adapter: store})
	rwSync.Join()
	rwSync.Wait()

	// Wipe family file to simulate reset.
	if err := os.Remove(dir.SettingsFile()); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	rwSync.Pull()
	rwSync.Wait()
	if v, ok := rwSync.FamilyValue(KeyLanguage); !ok || v != "zh-Hans" {
		t.Fatalf("Pull after reset should reseed zh-Hans, got (%q, %v)", v, ok)
	}
}

func TestFamilySyncConcurrentWait(t *testing.T) {
	dir := family.Dir{Root: t.TempDir()}
	store := newMemSyncStore(nil)
	syncer := NewFamilySync(SyncConfig{Dir: dir, BundleID: "dev.actnow.race", Adapter: store})
	syncer.Join()

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			syncer.Pull()
			oldS, newS := store.update(func(_ *FamilyState, vals map[string]string) {
				if n%2 == 0 {
					vals[KeyProxy] = ProxyDirect
				} else {
					vals[KeyProxy] = ProxyAuto
				}
			})
			syncer.Changed(oldS, newS)
		}(i)
	}
	wg.Wait()
	syncer.Wait()
}
