package widgets

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
	"github.com/hehehai/actnowkit/uikit"
)

// Tooltip gives anchor an accessible description and a themed tooltip.
// MyGo owns hover delays, keyboard focus, dismissal and placement. The tip
// goes above the anchor when it fits and below otherwise. Empty text is a no-op.
func Tooltip(anchor ui.Element, text string) ui.Element {
	if text == "" {
		return anchor
	}
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		t := uikit.Theme(ui.Current())
		tip.Style(
			style.MaxWidth(uikit.Px(t, 320)), style.Padding(uikit.Px(t, 5), uikit.Px(t, theme.Sp2)),
			style.Radius(uikit.Px(t, theme.RadiusTip)), style.FontSize(uikit.Px(t, theme.FsCaption)),
			style.Background(style.Palette.Inverse), style.TextColor(style.Palette.InverseText),
			style.Shadow(style.BoxShadow{Y: 2, Blur: 8, Color: style.RGBA(0, 0, 0, 0.2)}),
		)
		ui.Text(text)
	})
	return anchor
}

// Tip adds a shortcut hint in parentheses, or returns text when keys is empty.
func Tip(text, keys string) string {
	if text == "" || keys == "" {
		return FirstOf(text, keys)
	}
	return text + " (" + keys + ")"
}
