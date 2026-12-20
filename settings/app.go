package settings

// App-level reusable preference sections (Appearance, Updates, Network,
// Licence, FamilyState) and their normalisation/validation helpers.
//
// All JSON field names and omitempty/omitzero tags match Act, Inboxly,
// AudioSmith, and Dicta so apps can embed or compose these structs with
// zero migration cost for existing user settings files.

import (
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/hehehai/actnowkit/theme"
)

// ThemeModes are the valid appearance polarity values for AppAppearance.Theme.
var ThemeModes = []string{"system", "light", "dark"}

// DefaultScales are the standard 4 UI scale stops (Inboxly, AudioSmith, Dicta).
var DefaultScales = []float64{0.9, 1, 1.1, 1.25}

// ExtendedScales are the 7 UI scale stops used by Act.
var ExtendedScales = []float64{0.8, 0.9, 1, 1.1, 1.25, 1.35, 1.5}

// AppAppearance holds the appearance preferences shared across ActNow apps:
// theme polarity, colour theme preset, accent override, UI scale, motion
// reduction, and sidebar layout.
type AppAppearance struct {
	Theme          string   `json:"theme"`
	ColorTheme     string   `json:"colorTheme,omitempty"`
	Accent         string   `json:"accent,omitempty"`
	CustomAccent   string   `json:"customAccent,omitempty"`
	Scale          float64  `json:"scale"`
	ReduceMotion   bool     `json:"reduceMotion"`
	Rail           bool     `json:"rail,omitempty"`
	SidebarWidth   float64  `json:"sidebarWidth,omitempty"`
	ClosedSections []string `json:"closedSections,omitempty"`
}

// DefaultAppearance returns the fresh-install defaults ("system", scale 1.0).
func DefaultAppearance() AppAppearance {
	return AppAppearance{Theme: "system", Scale: 1}
}

// NormalizeThemeMode returns mode if it is "system", "light", or "dark",
// else "system".
func NormalizeThemeMode(mode string) string {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if slices.Contains(ThemeModes, mode) {
		return mode
	}
	return "system"
}

// SnapScale snaps scale to the nearest stop in scales (DefaultScales when
// scales is empty). Ties favour 1.0 or the earlier stop.
func SnapScale(scale float64, scales []float64) float64 {
	if len(scales) == 0 {
		scales = DefaultScales
	}
	best := 1.0
	if !slices.Contains(scales, best) {
		best = scales[0]
	}
	if math.IsNaN(scale) || math.IsInf(scale, 0) {
		return best
	}
	bestDiff := math.Abs(best - scale)
	for _, v := range scales {
		if d := math.Abs(v - scale); d < bestDiff {
			best, bestDiff = v, d
		}
	}
	return best
}

// NormalizeColors normalises ColorTheme, Accent, and CustomAccent in place.
// If allowedThemes is non-empty, ColorTheme must be in allowedThemes (else "");
// otherwise any theme in theme.AllPresets (standard 8 + legacy "ocean") is kept.
func (a *AppAppearance) NormalizeColors(allowedThemes ...string) {
	if len(allowedThemes) > 0 {
		id := strings.TrimSpace(a.ColorTheme)
		if !slices.Contains(allowedThemes, id) {
			a.ColorTheme = ""
		} else {
			a.ColorTheme = id
		}
	} else {
		a.ColorTheme = theme.NormalizeKnownThemeID(a.ColorTheme)
	}
	a.Accent = theme.NormalizeAccent(a.Accent)
	a.CustomAccent, _ = theme.AccentHex(a.CustomAccent)
}

// Normalize validates and normalises Theme, colours, and Scale in place.
// Pass custom scales (e.g. ExtendedScales) or omit to use DefaultScales.
func (a *AppAppearance) Normalize(scales ...float64) {
	a.Theme = NormalizeThemeMode(a.Theme)
	a.NormalizeColors()
	a.Scale = SnapScale(a.Scale, scales)
	if a.SidebarWidth < 0 || math.IsNaN(a.SidebarWidth) || math.IsInf(a.SidebarWidth, 0) {
		a.SidebarWidth = 0
	}
}

// NormalizeWithThemes is like Normalize while restricting ColorTheme to
// allowedThemes (e.g. theme.PresetIDs() for strict 4x2 presets).
func (a *AppAppearance) NormalizeWithThemes(allowedThemes []string, scales []float64) {
	a.Theme = NormalizeThemeMode(a.Theme)
	a.NormalizeColors(allowedThemes...)
	a.Scale = SnapScale(a.Scale, scales)
	if a.SidebarWidth < 0 || math.IsNaN(a.SidebarWidth) || math.IsInf(a.SidebarWidth, 0) {
		a.SidebarWidth = 0
	}
}

// Clone returns a deep copy of a (duplicating ClosedSections).
func (a AppAppearance) Clone() AppAppearance {
	a.ClosedSections = slices.Clone(a.ClosedSections)
	return a
}

// AppUpdates holds the in-app updater preferences shared across ActNow apps.
// AutoCheck nil means not chosen yet (defaults to enabled via AutoCheckOn).
// Beta nil means not chosen yet (follows the running build channel via BetaOn).
type AppUpdates struct {
	AutoCheck   *bool     `json:"autoCheck,omitempty"`
	AutoInstall bool      `json:"autoInstall,omitempty"`
	LastCheck   time.Time `json:"lastCheck,omitzero"`
	Beta        *bool     `json:"beta,omitempty"`
	SeenNotes   string    `json:"seenNotes,omitempty"`
}

// AutoCheckOn reports whether automatic update checks are enabled
// (default true when AutoCheck is nil).
func (u AppUpdates) AutoCheckOn() bool { return u.AutoCheck == nil || *u.AutoCheck }

// BetaOn reports whether beta updates are enabled, falling back to
// defaultBeta when the user has not explicitly chosen.
func (u AppUpdates) BetaOn(defaultBeta bool) bool {
	if u.Beta != nil {
		return *u.Beta
	}
	return defaultBeta
}

// Clone returns a deep copy of u (duplicating *bool pointers).
func (u AppUpdates) Clone() AppUpdates {
	if u.AutoCheck != nil {
		v := *u.AutoCheck
		u.AutoCheck = &v
	}
	if u.Beta != nil {
		v := *u.Beta
		u.Beta = &v
	}
	return u
}

// AppNetwork holds an app's proxy and download-source preferences, shared
// with the ActNow family (network.proxy, network.hfEndpoints).
type AppNetwork struct {
	// Proxy: "" = automatic (environment / system proxy), "direct", or a proxy URL.
	Proxy string `json:"proxy,omitempty"`
	// HFEndpoints: "" = automatic (race official + mirror), "official",
	// "mirror", or space-separated custom URLs.
	HFEndpoints string `json:"hfEndpoints,omitempty"`
}

// Endpoints returns the Hugging Face download sources to race, or nil
// when automatic ($HF_ENDPOINT, else official + mirror).
// For GitHub release sources under the same setting, call
// mirror.Sources(n.HFEndpoints).
func (n AppNetwork) Endpoints() []string {
	if n.HFEndpoints == "" || n.HFEndpoints == EndpointsAuto {
		return nil
	}
	return Endpoints(n.HFEndpoints)
}

// FamilyHFEndpoints returns HFEndpoints in the family settings.json form
// ("" becomes EndpointsAuto).
func (n AppNetwork) FamilyHFEndpoints() string {
	if n.HFEndpoints == "" {
		return EndpointsAuto
	}
	return n.HFEndpoints
}

// SetFamilyHFEndpoints sets HFEndpoints from the family settings.json form
// (EndpointsAuto becomes "").
func (n *AppNetwork) SetFamilyHFEndpoints(v string) {
	v = strings.TrimSpace(v)
	if v == EndpointsAuto {
		v = ""
	}
	n.HFEndpoints = v
}

// Normalize trims Proxy and normalises HFEndpoints ("auto" -> "",
// custom URLs stripped of trailing slashes and deduplicated).
func (n *AppNetwork) Normalize() {
	n.Proxy = strings.TrimSpace(n.Proxy)
	eps := strings.TrimSpace(n.HFEndpoints)
	switch eps {
	case EndpointsAuto:
		eps = ""
	case "", EndpointsOfficial, EndpointsMirror:
	default:
		var out []string
		for _, e := range strings.Fields(eps) {
			if e = strings.TrimRight(e, "/"); e != "" && !slices.Contains(out, e) {
				out = append(out, e)
			}
		}
		eps = strings.Join(out, " ")
	}
	n.HFEndpoints = eps
}

// AppLicence holds non-secret licence display state (masked code hint,
// e.g. "RF-…-3WZE"); the actual token stays in the OS keychain.
type AppLicence struct {
	CodeHint string `json:"codeHint,omitempty"`
}

// FamilyState tracks how an app's shared settings follow the ActNow family
// settings.json and remembers first-run migration conflicts until dismissed.
type FamilyState struct {
	// Follow holds the per-key follow flag; a missing key follows.
	// nil indicates the app has not yet merged with the family (Joined == false).
	Follow map[string]bool `json:"follow,omitempty"`
	// Conflicts maps shared keys whose family value differed from the app's
	// own value at migration time to the family value seen then.
	Conflicts map[string]string `json:"conflicts,omitempty"`
}

// Follows reports whether key follows the family (missing keys follow).
func (f FamilyState) Follows(key string) bool { return Follow(f.Follow).Of(key) }

// Joined reports whether this app has merged its settings with the family.
func (f FamilyState) Joined() bool { return f.Follow != nil }

// HasConflict reports whether key currently carries an unacknowledged
// migration conflict note.
func (f FamilyState) HasConflict(key string) bool {
	_, ok := f.Conflicts[key]
	return ok
}

// SetFollow sets key's follow flag and clears any conflict note on key.
func (f *FamilyState) SetFollow(key string, on bool) {
	if f.Follow == nil {
		f.Follow = map[string]bool{}
	}
	f.Follow[key] = on
	f.Dismiss(key)
}

// Dismiss clears key's conflict note, nilling the map when empty.
func (f *FamilyState) Dismiss(key string) {
	delete(f.Conflicts, key)
	if len(f.Conflicts) == 0 {
		f.Conflicts = nil
	}
}

// Clone returns a deep copy of f.
func (f FamilyState) Clone() FamilyState {
	return FamilyState{
		Follow:    maps.Clone(f.Follow),
		Conflicts: maps.Clone(f.Conflicts),
	}
}

// SameShared reports whether a and b represent the same value for shared
// key after normalising both as settings.json stores them.
func SameShared(key, a, b string) bool {
	if na, err := Normalize(key, a); err == nil {
		a = na
	}
	if nb, err := Normalize(key, b); err == nil {
		b = nb
	}
	return same(key, a, b)
}

// SharedValues builds the standard 4-key family-form value map from an
// app's language, proxy, HF endpoints, and models root.
func SharedValues(language, proxy, hfEndpoints, modelsRoot string) map[string]string {
	hf := strings.TrimSpace(hfEndpoints)
	if hf == "" {
		hf = EndpointsAuto
	}
	return map[string]string{
		KeyLanguage:    strings.TrimSpace(language),
		KeyProxy:       strings.TrimSpace(proxy),
		KeyHFEndpoints: hf,
		KeyModelsRoot:  strings.TrimSpace(modelsRoot),
	}
}
