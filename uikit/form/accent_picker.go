package form

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
	"github.com/hehehai/actnowkit/uikit"
)

// AccentValue holds the active accent (theme default "", preset ID or
// opaque hex) and the last custom hex, which should be persisted separately
// so selecting a preset or resetting does not clear it.
type AccentValue struct {
	Accent       string
	CustomAccent string
}

func (v AccentValue) lastCustom() string {
	if h, ok := theme.AccentHex(v.Accent); ok {
		return h
	}
	h, _ := theme.AccentHex(v.CustomAccent)
	return h
}

func (v AccentValue) choose(accent string) AccentValue {
	last := v.lastCustom()
	if h, ok := theme.AccentHex(accent); ok {
		last = h
	}
	return AccentValue{Accent: accent, CustomAccent: last}
}

// AccentPickerOptions configures copy and user-originated changes.
type AccentPickerOptions struct {
	Key      string
	Texts    Texts
	OnChange func(AccentValue) // called after the value signal is updated
}

// AccentPicker renders a centered reset glyph, the nine accent presets,
// and a custom opaque color editor. The editor opens on the last custom
// color (or the current theme accent), without changing the selection.
// Choosing a color updates value and calls OnChange; reset preserves the
// last custom color. A nil value signal keeps the state local.
func AccentPicker(value *ui.Signal[AccentValue], opts AccentPickerOptions) ui.Element {
	if value == nil {
		value = ui.NewSignal(AccentValue{})
	}
	c := ui.Current()
	t := uikit.Theme(c)
	px := func(dip float32) float32 { return uikit.Px(t, dip) }
	texts := opts.Texts.withDefaults()
	open := ui.NewSignal(false)
	set := func(accent string) {
		before := value.Peek()
		if next := before.choose(accent); next != before {
			value.Set(next)
			if opts.OnChange != nil {
				opts.OnChange(next)
			}
		}
	}
	choose := func(accent string) {
		if open.Peek() {
			open.Set(false)
		}
		set(accent)
	}
	return withKey(ui.Row().Role(ui.RoleGroup).Label(texts.AccentLabel), opts.Key).Style(
		style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Justify(style.End), style.Gap(px(2)),
	).Children(func() {
		accentDot(c, px(24), "accent-reset", func() string { return texts.ResetAccent }, func() bool {
			return theme.NormalizeAccent(value.Get().Accent) == ""
		}).OnClick(func() { choose("") }).Children(func() {
			accentDisc(px(16)).Style(style.Background(func() style.Color { return uikit.StyleColor(uikit.Tokens(c).G[3]) })).Children(func() {
				ui.Icon(accentResetIcon).Style(style.Width(px(12)), style.Height(px(12)), style.NoShrink(true),
					style.TextColor(func() style.Color { return uikit.StyleColor(uikit.Tokens(c).Text2) }))
			})
		})
		for _, p := range theme.AccentPresets {
			name := texts.AccentName(p)
			accentDot(c, px(24), "accent-"+p.ID, func() string { return name }, func() bool {
				return theme.NormalizeAccent(value.Get().Accent) == p.ID
			}).OnClick(func() { choose(p.ID) }).Children(func() {
				accentDisc(px(16)).Style(style.Background(func() style.Color { return uikit.StyleColor(p.Color(c.Theme().Dark)) }))
			})
		}
		last := func() string { return value.Get().lastCustom() }
		custom := accentDot(c, px(24), "accent-custom", func() string { return texts.CustomAccent(last()) }, func() bool {
			_, ok := theme.AccentHex(value.Get().Accent)
			return ok
		}).OnClick(func() { open.Set(!open.Peek()) }).Children(func() {
			accentDisc(px(16)).Style(ui.GradientFill(accentRainbow)).Children(func() {
				// The transparent center leaves the rainbow intact until a
				// custom color is saved; there is no branch to remount.
				accentDisc(px(10)).Style(style.Background(func() style.Color {
					v, _ := theme.ParseHexOpaque(last())
					return uikit.StyleColor(v)
				}))
			})
		})
		ui.Popover(custom, open, func(panel ui.Element) {
			initial, ok := theme.ParseHexOpaque(value.Peek().lastCustom())
			if !ok {
				initial = uikit.TokOf(c).Accent
			}
			panel.Key("accent-popover").Label(texts.CustomAccent("")).Style(
				style.Width(px(260)), style.Padding(px(theme.Sp3)), style.Gap(px(theme.Sp2)), style.Radius(px(theme.RadiusPopover)),
			)
			accentEditor(px, texts, initial, set)
		}, ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: px(theme.Sp1)})
	})
}

func accentDot(c *ui.Context, size float32, key string, label func() string, checked func() bool) ui.Element {
	return ui.ButtonBase().Key(key).Label(label).Tooltip(label).Checked(checked).Style(
		style.Width(size), style.Height(size), style.Radius(size/2), style.NoShrink(true),
		style.Align(style.Center), style.Justify(style.Center), style.BorderWidth(2),
		style.BorderColor(func() style.Color {
			if checked() {
				return uikit.StyleColor(uikit.Tokens(c).Accent)
			}
			return style.Transparent
		}),
		style.Hover(style.Background(func() style.Color { return uikit.StyleColor(uikit.Tokens(c).Hover) })),
		style.Pressed(style.Background(func() style.Color { return uikit.StyleColor(uikit.Tokens(c).Pressed) })),
	)
}

func accentDisc(size float32) ui.Element {
	return ui.Box().IgnoreInput(true).AccessHidden(true).Style(
		style.Width(size), style.Height(size), style.Radius(size/2), style.NoShrink(true),
		style.Align(style.Center), style.Justify(style.Center),
	)
}

var accentResetIcon = func() *ui.SVG {
	icon, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16"><path d="M5 7H2V4m0 3a6 6 0 1 1 1.6 5.1" fill="none" stroke="black" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	if err != nil {
		panic(err)
	}
	return icon
}()

var accentRainbow = ui.ConicGradient{Stops: []ui.GradientStop{
	{At: 0, Color: style.RGB(255, 0, 0)}, {At: 1.0 / 6, Color: style.RGB(255, 255, 0)},
	{At: 2.0 / 6, Color: style.RGB(0, 255, 0)}, {At: 3.0 / 6, Color: style.RGB(0, 255, 255)},
	{At: 4.0 / 6, Color: style.RGB(0, 0, 255)}, {At: 5.0 / 6, Color: style.RGB(255, 0, 255)},
	{At: 1, Color: style.RGB(255, 0, 0)},
}}
