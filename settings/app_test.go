package settings

import (
	"encoding/json"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/hehehai/actnowkit/theme"
)

func TestAppAppearanceJSONAndNormalize(t *testing.T) {
	raw := `{
		"theme": "DARK",
		"colorTheme": "paper",
		"accent": "#F0A",
		"customAccent": "112233",
		"scale": 1.18,
		"reduceMotion": true,
		"rail": true,
		"sidebarWidth": 220,
		"closedSections": ["tools"]
	}`
	var ap AppAppearance
	if err := json.Unmarshal([]byte(raw), &ap); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	ap.Normalize()
	if ap.Theme != "dark" {
		t.Errorf("Theme = %q, want dark", ap.Theme)
	}
	if ap.ColorTheme != "paper" {
		t.Errorf("ColorTheme = %q, want paper", ap.ColorTheme)
	}
	if ap.Accent != "#ff00aa" {
		t.Errorf("Accent = %q, want #ff00aa", ap.Accent)
	}
	if ap.CustomAccent != "#112233" {
		t.Errorf("CustomAccent = %q, want #112233", ap.CustomAccent)
	}
	if ap.Scale != 1.25 {
		t.Errorf("Scale = %v, want 1.25", ap.Scale)
	}

	// Clone must not alias ClosedSections.
	cp := ap.Clone()
	cp.ClosedSections[0] = "changed"
	if ap.ClosedSections[0] != "tools" {
		t.Errorf("Clone aliased ClosedSections")
	}

	// AudioSmith legacy "ocean" is preserved by default Normalize,
	// while NormalizeWithThemes(theme.PresetIDs(), ...) restricts to the 8 standard presets.
	ocean := AppAppearance{Theme: "bogus", ColorTheme: theme.IDOcean, Accent: "invalid", Scale: math.NaN(), SidebarWidth: -5}
	ocean.Normalize(ExtendedScales...)
	if ocean.Theme != "system" || ocean.ColorTheme != theme.IDOcean || ocean.Accent != "" || ocean.Scale != 1.0 || ocean.SidebarWidth != 0 {
		t.Errorf("ocean Normalize = %+v", ocean)
	}
	ocean.NormalizeWithThemes(theme.PresetIDs(), ExtendedScales)
	if ocean.ColorTheme != "" {
		t.Errorf("strict NormalizeWithThemes kept %q, want empty", ocean.ColorTheme)
	}

	// ExtendedScales snaps 1.48 -> 1.5 and 0.7 -> 0.8.
	if got := SnapScale(1.48, ExtendedScales); got != 1.5 {
		t.Errorf("SnapScale(1.48, Extended) = %v, want 1.5", got)
	}
	if got := SnapScale(0.7, ExtendedScales); got != 0.8 {
		t.Errorf("SnapScale(0.7, Extended) = %v, want 0.8", got)
	}
}

func TestAppUpdatesJSONAndClone(t *testing.T) {
	var zero AppUpdates
	if !zero.AutoCheckOn() {
		t.Error("zero AutoCheckOn should default true")
	}
	if !zero.BetaOn(true) || zero.BetaOn(false) {
		t.Error("zero BetaOn should follow defaultBeta")
	}
	b, err := json.Marshal(zero)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "{}" {
		t.Errorf("zero AppUpdates marshaled to %s, want {}", b)
	}

	off := false
	on := true
	ts := time.Date(2026, 12, 19, 8, 30, 0, 0, time.UTC)
	u := AppUpdates{AutoCheck: &off, AutoInstall: true, LastCheck: ts, Beta: &on, SeenNotes: "0.5.2"}
	if u.AutoCheckOn() {
		t.Error("AutoCheckOn should be false")
	}
	if !u.BetaOn(false) {
		t.Error("BetaOn should be true")
	}

	cp := u.Clone()
	*cp.AutoCheck = true
	*cp.Beta = false
	if u.AutoCheckOn() || !u.BetaOn(false) {
		t.Error("Clone aliased *bool fields")
	}

	raw, err := json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	var decoded AppUpdates
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.AutoCheckOn() || !decoded.AutoInstall || !decoded.LastCheck.Equal(ts) || !decoded.BetaOn(false) || decoded.SeenNotes != "0.5.2" {
		t.Errorf("round-trip mismatch: %+v", decoded)
	}
}

func TestAppNetworkAndFamilyState(t *testing.T) {
	n := AppNetwork{Proxy: "  socks5://127.0.0.1:7897  ", HFEndpoints: " https://a.example/  https://b.example/  https://a.example "}
	n.Normalize()
	if n.Proxy != "socks5://127.0.0.1:7897" {
		t.Errorf("Proxy = %q", n.Proxy)
	}
	if n.HFEndpoints != "https://a.example https://b.example" {
		t.Errorf("HFEndpoints = %q", n.HFEndpoints)
	}
	if got := n.Endpoints(); !slices.Equal(got, []string{"https://a.example", "https://b.example"}) {
		t.Errorf("Endpoints() = %v", got)
	}

	n.SetFamilyHFEndpoints(EndpointsAuto)
	if n.HFEndpoints != "" || n.Endpoints() != nil || n.FamilyHFEndpoints() != EndpointsAuto {
		t.Errorf("auto endpoints state unexpected: %+v", n)
	}

	var f FamilyState
	if f.Joined() {
		t.Error("zero FamilyState should not be Joined")
	}
	if !f.Follows(KeyLanguage) {
		t.Error("missing follow key should default to true")
	}
	f.Conflicts = map[string]string{KeyProxy: "direct"}
	if !f.HasConflict(KeyProxy) {
		t.Error("expected conflict on KeyProxy")
	}
	f.SetFollow(KeyProxy, false)
	if !f.Joined() || f.Follows(KeyProxy) || f.HasConflict(KeyProxy) || f.Conflicts != nil {
		t.Errorf("after SetFollow: %+v", f)
	}

	cp := f.Clone()
	cp.SetFollow(KeyProxy, true)
	if f.Follows(KeyProxy) {
		t.Error("FamilyState.Clone aliased Follow map")
	}

	if !SameShared(KeyHFEndpoints, "", EndpointsAuto) {
		t.Error("SameShared should treat empty and auto HF endpoints as equal")
	}
	if !SameShared(KeyModelsRoot, "/tmp/models/", "/tmp/models") {
		t.Error("SameShared should normalize model root paths")
	}

	vals := SharedValues(" zh-Hans ", " direct ", "", " /models ")
	if vals[KeyLanguage] != "zh-Hans" || vals[KeyProxy] != "direct" || vals[KeyHFEndpoints] != EndpointsAuto || vals[KeyModelsRoot] != "/models" {
		t.Errorf("SharedValues = %v", vals)
	}
}
