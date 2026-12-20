package theme

import (
	"slices"
	"strings"
)

// Persisted colour-theme IDs shared across the ActNow family.
// The empty string selects the app's untinted neutral-grey + teal default.
const (
	IDDefault  = ""
	IDSnow     = "snow"
	IDSakura   = "sakura"
	IDPaper    = "paper"
	IDMidnight = "midnight"
	IDGraphite = "graphite"
	IDPine     = "pine"
	IDSunset   = "sunset"
	// IDOcean is AudioSmith's legacy 8th theme ("Ocean Mist"). Kept in
	// AllPresets / LookupPreset so existing AudioSmith users never lose
	// their persisted colour theme when migrating to the shared palette.
	IDOcean = "ocean"
)

// Variant defines the OKLCH tint parameters and theme-native accent hex
// for one appearance (light or dark) of a colour theme.
type Variant struct {
	Hue     float64 // OKLCH hue in degrees
	Surface float64 // chroma for surface stops (greys 0..6)
	Text    float64 // chroma for text stops (greys 7..9, Text2, Text3, Ink)
	Accent  string  // theme-native accent "#rrggbb"
}

// Preset describes one selectable OKLCH colour theme.
// Dark indicates the theme's preferred polarity when chosen without
// following the system appearance; every preset still provides both light
// and dark variants.
type Preset struct {
	ID           string
	EnName       string // canonical English display name ("" preset uses "Default")
	Dark         bool
	LightVariant Variant
	DarkVariant  Variant
}

// Variant returns p's OKLCH tint parameters for dark or light appearance.
// ok is false for the untinted default preset (ID == "").
func (p Preset) Variant(dark bool) (Variant, bool) {
	if p.ID == IDDefault {
		return Variant{}, false
	}
	if dark {
		return p.DarkVariant, true
	}
	return p.LightVariant, true
}

// Accent returns p's theme-native accent colour in light or dark appearance
// (teal for the default preset).
func (p Preset) Accent(dark bool) Color {
	if v, ok := p.Variant(dark); ok {
		return MustHex(v.Accent)
	}
	if dark {
		return MustHex(DefaultAccentDark)
	}
	return MustHex(DefaultAccentLight)
}

// Default brand accent hex values (teal).
const (
	DefaultAccentID    = "teal"
	DefaultAccentLight = "#0d9384"
	DefaultAccentDark  = "#2bb3a3"
)

// PresetOcean is AudioSmith's Ocean Mist theme, kept outside the standard
// 4x2 Presets grid for backward compatibility with existing AudioSmith
// settings files.
var PresetOcean = Preset{
	ID:           IDOcean,
	EnName:       "Ocean Mist",
	Dark:         false,
	LightVariant: Variant{Hue: 218, Surface: 0.022, Text: 0.020, Accent: "#0369a1"},
	DarkVariant:  Variant{Hue: 215, Surface: 0.024, Text: 0.016, Accent: "#38bdf8"},
}

// Presets are the 8 standard OKLCH colour themes in 4x2 card order:
// 4 light-first presets followed by 4 dark-first presets.
var Presets = []Preset{
	{
		ID:     IDDefault,
		EnName: "Default",
		Dark:   false,
	},
	{
		ID:           IDSnow,
		EnName:       "Snow Blue",
		Dark:         false,
		LightVariant: Variant{Hue: 262, Surface: 0.020, Text: 0.022, Accent: "#2563eb"},
		DarkVariant:  Variant{Hue: 262, Surface: 0.024, Text: 0.016, Accent: "#5b8cff"},
	},
	{
		ID:           IDSakura,
		EnName:       "Sakura Pink",
		Dark:         false,
		LightVariant: Variant{Hue: 358, Surface: 0.022, Text: 0.020, Accent: "#b03a6a"},
		DarkVariant:  Variant{Hue: 352, Surface: 0.022, Text: 0.014, Accent: "#f2709f"},
	},
	{
		ID:           IDPaper,
		EnName:       "Soft Ivory",
		Dark:         false,
		LightVariant: Variant{Hue: 75, Surface: 0.007, Text: 0.010, Accent: "#b85d3b"},
		DarkVariant:  Variant{Hue: 60, Surface: 0.012, Text: 0.010, Accent: "#e58c6a"},
	},
	{
		ID:           IDMidnight,
		EnName:       "Midnight Purple",
		Dark:         true,
		LightVariant: Variant{Hue: 292, Surface: 0.022, Text: 0.020, Accent: "#5b45e0"},
		DarkVariant:  Variant{Hue: 292, Surface: 0.010, Text: 0.012, Accent: "#7c6cff"},
	},
	{
		ID:           IDGraphite,
		EnName:       "Graphite Gold",
		Dark:         true,
		LightVariant: Variant{Hue: 275, Surface: 0.008, Text: 0.008, Accent: "#9a6400"},
		DarkVariant:  Variant{Hue: 275, Surface: 0.009, Text: 0.008, Accent: "#f0b849"},
	},
	{
		ID:           IDPine,
		EnName:       "Pine Green",
		Dark:         true,
		LightVariant: Variant{Hue: 168, Surface: 0.024, Text: 0.022, Accent: "#0f7a55"},
		DarkVariant:  Variant{Hue: 175, Surface: 0.026, Text: 0.016, Accent: "#46d79e"},
	},
	{
		ID:           IDSunset,
		EnName:       "Sunset Orange",
		Dark:         true,
		LightVariant: Variant{Hue: 50, Surface: 0.022, Text: 0.020, Accent: "#c2510f"},
		DarkVariant:  Variant{Hue: 28, Surface: 0.024, Text: 0.016, Accent: "#ff8a4c"},
	},
}

// AllPresets includes the 8 standard Presets plus legacy compatibility
// presets (PresetOcean).
var AllPresets = append(slices.Clone(Presets), PresetOcean)

// PresetIDs returns a fresh slice of the 8 standard colour-theme IDs.
func PresetIDs() []string {
	ids := make([]string, len(Presets))
	for i, p := range Presets {
		ids[i] = p.ID
	}
	return ids
}

// AllPresetIDs returns a fresh slice of all known colour-theme IDs
// (standard 8 plus legacy compatibility IDs such as "ocean").
func AllPresetIDs() []string {
	ids := make([]string, len(AllPresets))
	for i, p := range AllPresets {
		ids[i] = p.ID
	}
	return ids
}

// LookupPreset finds a preset by ID across AllPresets (including legacy
// compatibility presets such as "ocean").
func LookupPreset(id string) (Preset, bool) {
	for _, p := range AllPresets {
		if p.ID == id {
			return p, true
		}
	}
	return Preset{}, false
}

// PresetNamed returns the preset matching id across AllPresets, falling
// back to the default neutral preset (ID == "") for unknown IDs.
func PresetNamed(id string) Preset {
	if p, ok := LookupPreset(id); ok {
		return p
	}
	return Presets[0]
}

// IsValidPreset reports whether id is one of the 8 standard Presets.
func IsValidPreset(id string) bool {
	for _, p := range Presets {
		if p.ID == id {
			return true
		}
	}
	return false
}

// IsKnownPreset reports whether id is in AllPresets (standard 8 + legacy).
func IsKnownPreset(id string) bool {
	_, ok := LookupPreset(id)
	return ok
}

// NormalizeThemeID returns id if it is one of the 8 standard Presets,
// else IDDefault ("").
func NormalizeThemeID(id string) string {
	id = strings.TrimSpace(id)
	if IsValidPreset(id) {
		return id
	}
	return IDDefault
}

// NormalizeKnownThemeID returns id if it is in AllPresets (including
// legacy presets like "ocean"), else IDDefault ("").
func NormalizeKnownThemeID(id string) string {
	id = strings.TrimSpace(id)
	if IsKnownPreset(id) {
		return id
	}
	return IDDefault
}

// AccentPreset is a named accent swatch with light and dark hex colours.
type AccentPreset struct {
	ID     string
	EnName string
	Light  string
	Dark   string
}

// Color returns the preset's unadjusted colour in light or dark appearance.
func (a AccentPreset) Color(dark bool) Color {
	if dark {
		return MustHex(a.Dark)
	}
	return MustHex(a.Light)
}

// AccentPresets are the 9 shared accent presets in Settings → Appearance
// order (after "" which selects the colour theme's own accent).
// Identical across Act and Inboxly.
var AccentPresets = []AccentPreset{
	{ID: "graphite", EnName: "Graphite", Light: "#6b6b73", Dark: "#9a9aa2"},
	{ID: "pink", EnName: "Pink", Light: "#d6336c", Dark: "#f06595"},
	{ID: "blue", EnName: "Blue", Light: "#2f6bf0", Dark: "#4f86f7"},
	{ID: "purple", EnName: "Purple", Light: "#7c4ddb", Dark: "#9d7cf0"},
	{ID: "orange", EnName: "Orange", Light: "#e2650f", Dark: "#f5873a"},
	{ID: "green", EnName: "Green", Light: "#127c56", Dark: "#45cf95"},
	{ID: "amber", EnName: "Amber", Light: "#946604", Dark: "#f3be58"},
	{ID: "teal", EnName: "Teal", Light: DefaultAccentLight, Dark: DefaultAccentDark},
	{ID: "indigo", EnName: "Indigo", Light: "#4554bb", Dark: "#768dff"},
}

// AccentPresetIDs returns a fresh slice of the 9 preset accent IDs
// (excluding "").
func AccentPresetIDs() []string {
	ids := make([]string, len(AccentPresets))
	for i, a := range AccentPresets {
		ids[i] = a.ID
	}
	return ids
}

// LookupAccent finds an AccentPreset by ID (case-insensitive).
func LookupAccent(id string) (AccentPreset, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, a := range AccentPresets {
		if a.ID == id {
			return a, true
		}
	}
	return AccentPreset{}, false
}

// AccentSwatch returns the unadjusted swatch colour of preset id in light
// or dark appearance.
func AccentSwatch(id string, dark bool) (Color, bool) {
	a, ok := LookupAccent(id)
	if !ok {
		return Color{}, false
	}
	return a.Color(dark), true
}

// AccentHex validates and normalises a custom accent string ("#rgb",
// "rgb", "#rrggbb", or "rrggbb") into canonical lowercase "#rrggbb".
func AccentHex(input string) (string, bool) {
	return NormalizeHex(input)
}

// NormalizeAccent normalises a stored accent setting into:
//   - a lowercase preset ID (in AccentPresets),
//   - a canonical "#rrggbb" custom hex colour, or
//   - "" (meaning use the colour theme's own accent) for empty/invalid input.
func NormalizeAccent(input string) string {
	s := strings.ToLower(strings.TrimSpace(input))
	if s == "" {
		return ""
	}
	if a, ok := LookupAccent(s); ok {
		return a.ID
	}
	if hex, ok := AccentHex(s); ok {
		return hex
	}
	return ""
}

// CustomAccent adapts an arbitrary opaque user colour into light and dark
// accents that meet WCAG 3:1 non-text contrast against lightBg (White if
// zero) and darkBg (DarkGreys[0] if zero).
//
// In light appearance c is darkened minimally toward Black until >= 3:1;
// in dark appearance c is first lifted 15% toward White (matching the
// presets) and lightened further toward White until >= 3:1 on darkBg.
func CustomAccent(c, lightBg, darkBg Color) (light, dark Color) {
	c = c.Opaque()
	if lightBg.IsZero() {
		lightBg = White
	}
	if darkBg.IsZero() {
		darkBg = DarkGreys[0]
	}
	light = ReadableMix(c, Black, MinContrastLarge, lightBg)
	d := c.Mix(White, 0.15)
	dark = ReadableMix(d, White, MinContrastLarge, darkBg)
	return light, dark
}
