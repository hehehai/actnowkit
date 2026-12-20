package form

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
	"github.com/hehehai/actnowkit/uikit"
)

// ThemePreview is passed to a ThemeGrid preview builder for each card.
// Swatch always uses the preset's own preferred light/dark variant and
// native accent, not the active window's appearance. Px scales DIPs for
// layout within the preview. The preview's contents are noninteractive.
type ThemePreview struct {
	Preset theme.Preset
	Swatch theme.Swatch
	Px     func(dip float32) float32
}

// ThemeGridOptions configures the grid without coupling it to app preferences.
type ThemeGridOptions struct {
	Key      string
	Texts    Texts
	Preview  func(ThemePreview) // nil draws a generic miniature window
	OnChange func(theme.Preset) // called after a user changes the selection
}

// ThemeGrid renders the eight standard presets in a 4×2 radio group. Tab
// enters at the selected preset, arrows move focus, and Enter or Space
// select. The caller owns the selected ID and decides whether a choice
// should change the actual appearance or clear the current accent. A nil
// selected signal keeps the selection local to this grid.
func ThemeGrid(selected *ui.Signal[string], opts ThemeGridOptions) ui.Element {
	if selected == nil {
		selected = ui.NewSignal(theme.IDDefault)
	}
	c := ui.Current()
	t := uikit.Theme(c)
	px := func(dip float32) float32 { return uikit.Px(t, dip) }
	texts := opts.Texts.withDefaults()
	preview := opts.Preview
	if preview == nil {
		preview = defaultThemePreview
	}
	return withKey(ui.Box().Role(ui.RoleRadioGroup).Label(texts.ThemeLabel).FocusGroup(ui.Horizontal|ui.Vertical), opts.Key).Style(
		style.Width(style.Fill), style.MinWidth(0), style.Gap(px(theme.Sp2)), style.Columns(style.Repeat(4, style.Fr(1))),
	).Children(func() {
		for _, preset := range theme.Presets {
			name := texts.ThemeName(preset)
			p := ThemePreview{Preset: preset, Swatch: preset.Swatch(preset.Dark), Px: px}
			chosen := func() bool { return selected.Get() == preset.ID }
			card := ui.ButtonBase().Key("theme-"+preset.ID).Role(ui.RoleRadio).Label(name).Tooltip(name).Checked(chosen).Style(
				style.MinWidth(0), style.Direction(style.Vertical), style.Align(style.Stretch), style.Justify(style.Start),
				style.Padding(px(6)+1), style.Gap(px(6)), style.Radius(px(theme.RadiusCard)),
				style.Hover(style.Background(func() style.Color { return uikit.StyleColor(uikit.Tokens(c).Hover) })),
			).OnClick(func() {
				if selected.Peek() != preset.ID {
					selected.Set(preset.ID)
					if opts.OnChange != nil {
						opts.OnChange(preset)
					}
				}
			})
			card.Children(func() {
				// An absolute frame can change its stroke without changing the
				// size or position of the preview, label, or any other card.
				ui.Box().Key("frame").IgnoreInput(true).AccessHidden(true).Style(
					style.Position(style.Absolute), style.Insets(0), style.Radius(px(theme.RadiusCard)),
					style.Dynamic(func() style.Attr {
						k := uikit.Tokens(c)
						if chosen() {
							return style.Of(style.BorderWidth(1.5), style.BorderColor(uikit.StyleColor(k.Accent)), style.Background(uikit.StyleColor(k.AccentSoft)))
						}
						return style.Of(style.BorderWidth(1), style.BorderColor(uikit.StyleColor(k.Line)))
					}),
				)
				ui.Column().Key("preview").IgnoreInput(true).AccessHidden(true).Style(
					style.Height(px(76)), style.MinWidth(0), style.NoShrink(true), style.Overflow(style.Clip),
					style.Radius(px(uikit.Inner(theme.RadiusCard, 6))), style.Background(uikit.StyleColor(p.Swatch.Bg)),
					style.BorderWidth(1), style.BorderColor(uikit.StyleColor(p.Swatch.Line)),
				).Children(func() { preview(p) })
				ui.Text(name).IgnoreInput(true).AccessHidden(true).Style(
					style.MinWidth(0), style.FontSize(px(theme.FsCaption)), style.SingleLine(true),
					style.Ellipsis("…"), style.TextAlign(style.Center),
				)
			})
		}
	})
}

func defaultThemePreview(p ThemePreview) {
	px, sw := p.Px, p.Swatch
	bar := func(w, h float32, color theme.Color) {
		ui.Box().Style(style.Width(style.Percent(w)), style.Height(px(h)), style.NoShrink(true),
			style.Radius(px(1.5)), style.Background(uikit.StyleColor(color)))
	}
	ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
		ui.Column().Style(style.Width(style.Percent(32)), style.NoShrink(true), style.Padding(px(5), px(4)),
			style.Gap(px(4)), style.Background(uikit.StyleColor(sw.Sidebar))).Children(func() {
			bar(64, 3, sw.Text.Alpha(0.55))
			ui.Column().Style(style.Padding(px(2), px(3)), style.Radius(px(2)), style.Background(uikit.StyleColor(sw.Accent.Alpha(0.22)))).Children(func() {
				bar(78, 3, sw.Accent)
			})
			bar(78, 3, sw.Muted)
			bar(55, 3, sw.Muted)
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Padding(px(5)), style.Gap(px(4))).Children(func() {
			bar(55, 3, sw.Text.Alpha(0.55))
			ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(px(4)), style.Gap(px(3)),
				style.Radius(px(2)), style.Background(uikit.StyleColor(sw.Card))).Children(func() {
				bar(70, 3, sw.Accent)
				bar(90, 3, sw.Muted)
				bar(48, 3, sw.Muted)
			})
			bar(86, 4, sw.Thumb)
		})
	})
}
