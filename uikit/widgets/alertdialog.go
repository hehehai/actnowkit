package widgets

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
	"github.com/hehehai/actnowkit/uikit"
)

// AlertDialog mounts a confirmation dialog with the shared modal scrim.
// Escape dismisses without taking an action; pressing outside does nothing.
// The last non-destructive button is the default. If every button is
// destructive, none is focused until the user explicitly navigates to it.
func AlertDialog(open *ui.Signal[bool], title, message string, buttons ...ui.AlertButton) {
	if open == nil {
		return
	}
	def := -1
	for i, b := range buttons {
		if !b.Destructive {
			def = i
		}
	}
	ui.Show(open, func() {
		c := ui.Current()
		t := uikit.Theme(c)
		size := c.Size()
		pad := uikit.Px(t, theme.Sp6)
		ui.Overlay(func() {
			back := ui.Box().Style(
				style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.Left(0), style.Right(0),
				style.Align(style.Center), style.Justify(style.Center),
			).Modal().OverlayShortcut(0, ui.KeyEscape, func() { syncValue(open, false) })
			Backdrop(back, ScrimDialog)
			back.Children(func() {
				panel := ui.Column().Role(ui.RoleAlertDialog).Label(title).Description(message).Style(
					style.Padding(uikit.Px(t, theme.Sp5)), style.Gap(uikit.Px(t, theme.Sp3)),
					style.Radius(uikit.Px(t, theme.RadiusDialog)),
					style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
					style.Shadow(style.BoxShadow{Y: 12, Blur: 40, Color: style.RGBA(0, 0, 0, 0.25)}),
					style.Dynamic(func() style.Attr {
						room := max(size.Get().Width-2*pad, 0)
						return style.Of(style.MinWidth(min(uikit.Px(t, 280), room)), style.MaxWidth(min(uikit.Px(t, 420), room)))
					}),
				)
				if def < 0 {
					panel.TabStop(false).FocusRing(false).AutoFocus()
				}
				panel.Children(func() {
					weight := t.TitleWeight
					if weight == 0 {
						weight = style.Bold
					}
					ui.Text(title).Style(style.FontWeight(weight), style.FontSize(uikit.Px(t, theme.FsSection)))
					if message != "" {
						ui.Text(message).Style(style.TextColor(style.Palette.TextMuted))
					}
					if len(buttons) == 0 {
						return
					}
					ui.Row().Style(style.Gap(uikit.Px(t, theme.Sp2)), style.Wrap(true), style.Justify(style.End)).Children(func() {
						for i, b := range buttons {
							var el ui.Element
							if i == def {
								el = ui.PrimaryButton(b.Label).AutoFocus()
							} else {
								el = ui.Button(b.Label)
							}
							if b.Destructive {
								el.Style(style.TextColor(style.Palette.Danger))
							}
							el.Style(style.MaxWidth(style.Fill)).OnClick(func() {
								syncValue(open, false)
								if b.OnClick != nil {
									b.OnClick()
								}
							})
						}
					})
				})
			})
		})
	})
}
