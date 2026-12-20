package form

import "github.com/hehehai/actnowkit/theme"

// Texts localizes the built-in appearance controls. Zero-value fields use
// English. Name functions run on the UI thread and should be read-only.
// CustomAccent receives the last canonical hex color, or "" if none.
type Texts struct {
	ThemeLabel string
	ThemeName  func(theme.Preset) string

	AccentLabel  string
	AccentName   func(theme.AccentPreset) string
	ResetAccent  string
	CustomAccent func(hex string) string
	Saturation   string
	Hue          string
	HexColor     string
}

func (t Texts) withDefaults() Texts {
	if t.ThemeLabel == "" {
		t.ThemeLabel = "Colour theme"
	}
	if t.ThemeName == nil {
		t.ThemeName = func(p theme.Preset) string { return p.EnName }
	}
	if t.AccentLabel == "" {
		t.AccentLabel = "Accent colour"
	}
	if t.AccentName == nil {
		t.AccentName = func(p theme.AccentPreset) string { return p.EnName }
	}
	if t.ResetAccent == "" {
		t.ResetAccent = "The theme's own"
	}
	if t.CustomAccent == nil {
		t.CustomAccent = func(hex string) string {
			if hex == "" {
				return "Custom colour"
			}
			return "Custom colour: " + hex
		}
	}
	if t.Saturation == "" {
		t.Saturation = "Saturation and brightness"
	}
	if t.Hue == "" {
		t.Hue = "Hue"
	}
	if t.HexColor == "" {
		t.HexColor = "Hex colour"
	}
	return t
}
