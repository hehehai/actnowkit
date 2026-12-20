// Package widgets provides common, theme-aware MyGo controls.
package widgets

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
	"github.com/hehehai/actnowkit/uikit"
)

// Texts supplies localized widget labels. Unset fields use English.
// Content such as a notice message or an alert title is passed separately.
type Texts struct {
	Dismiss         string
	MoreInformation string
	Search          string
	NoMatches       string
	NoSelection     string
	// NumberValueLabel gives the field's accessible label given the slider label.
	NumberValueLabel func(label string) string
}

func (t Texts) numberValueLabel(label string) string {
	if t.NumberValueLabel != nil {
		return t.NumberValueLabel(label)
	}
	if label == "" {
		return "Value"
	}
	return label + " value"
}

func syncValue[T comparable](sig *ui.Signal[T], v T) {
	if sig.Peek() != v {
		sig.Set(v)
	}
}

func iconButton(t *ui.Theme, icon *ui.SVG, label string, size float32) ui.Element {
	b := ui.ButtonBase().Label(label).Style(
		style.Width(uikit.Px(t, size)), style.Height(uikit.Px(t, size)), style.NoShrink(true),
		style.Align(style.Center), style.Justify(style.Center), style.Radius(uikit.Px(t, theme.RadiusTag)),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
	)
	b.Children(func() {
		drawIcon(icon, uikit.Px(t, 16), style.Palette.TextMuted)
	})
	return b
}

func drawIcon(icon *ui.SVG, size float32, color style.Color) {
	ui.Icon(icon).Style(style.Width(size), style.Height(size), style.NoShrink(true), style.TextColor(color)).Role(ui.RoleNone)
}

func strokeIcon(body string) *ui.SVG {
	v, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
	if err != nil {
		panic(err)
	}
	return v
}

var (
	infoIcon    = strokeIcon(`<circle cx="12" cy="12" r="9"/><path d="M12 11v5m0-8h.01"/>`)
	successIcon = strokeIcon(`<circle cx="12" cy="12" r="9"/><path d="m8 12 2.5 2.5L16 9"/>`)
	warningIcon = strokeIcon(`<path d="M11.1 4.5a1 1 0 0 1 1.8 0l8 14a1 1 0 0 1-.9 1.5H4a1 1 0 0 1-.9-1.5zM12 9v4m0 3h.01"/>`)
	errorIcon   = strokeIcon(`<circle cx="12" cy="12" r="9"/><path d="M12 8v5m0 3h.01"/>`)
	closeIcon   = strokeIcon(`<path d="m6 6 12 12M18 6 6 18"/>`)
	checkIcon   = strokeIcon(`<path d="m5 12 5 5 9-10"/>`)
	arrowIcon   = strokeIcon(`<path d="m6 9 6 6 6-6"/>`)
)
