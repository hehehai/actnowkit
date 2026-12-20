package widgets

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
	"github.com/hehehai/actnowkit/uikit"
)

// NoticeKind selects a notice's icon and semantic color.
type NoticeKind int

const (
	NoticeInfo NoticeKind = iota
	NoticeOK
	NoticeWarn
	NoticeError
)

// NoticeOptions configures a notice. More is optional tooltip content;
// Actions builds optional trailing controls, and OnClose adds a dismiss button.
type NoticeOptions struct {
	Key     string
	Kind    NoticeKind
	Text    string
	More    string
	Actions func()
	OnClose func()
	Texts   Texts
}

// Notice mounts an inline banner with an icon, optional details and actions.
func Notice(o NoticeOptions) ui.Element {
	t := uikit.Theme(ui.Current())
	icon, color := infoIcon, style.Palette.TextMuted
	switch o.Kind {
	case NoticeOK:
		icon, color = successIcon, style.Palette.Success
	case NoticeWarn:
		icon, color = warningIcon, style.Palette.Warning
	case NoticeError:
		icon, color = errorIcon, style.Palette.Danger
	}
	return ui.Row().Key(o.Key).Style(
		style.Gap(uikit.Px(t, theme.Sp2)), style.Align(style.Center), style.Wrap(true), style.NoShrink(true),
		style.Padding(uikit.Px(t, theme.Sp2), uikit.Px(t, theme.Sp3)),
		style.Radius(uikit.Px(t, theme.RadiusNotice)), style.Background(style.Palette.Surface),
	).Children(func() {
		drawIcon(icon, uikit.Px(t, 16), color)
		ui.Text(o.Text).Style(style.FontSize(uikit.Px(t, theme.FsCaption)), style.Grow(1), style.Basis(uikit.Px(t, 120)), style.MinWidth(0))
		if o.More != "" {
			Tooltip(iconButton(t, infoIcon, FirstOf(o.Texts.MoreInformation, "More information"), 24).Key("info"), o.More)
		}
		if o.Actions != nil {
			o.Actions()
		}
		if o.OnClose != nil {
			label := FirstOf(o.Texts.Dismiss, "Dismiss")
			Tooltip(iconButton(t, closeIcon, label, 24).Key("close").OnClick(o.OnClose), label)
		}
	})
}

// SidebarNoteOptions configures a sidebar status row. Rail replaces the text
// with an icon; the text remains the accessible label and fallback tooltip.
// A nil OnClick makes the row non-interactive. A nil RailIcon uses an info icon.
type SidebarNoteOptions struct {
	Key      string
	Rail     bool
	Color    style.Color
	Text     string
	Tip      string
	OnClick  func()
	RailIcon *ui.SVG
}

// SidebarNote mounts a sidebar status row, or a dotted icon in a collapsed rail.
func SidebarNote(o SidebarNoteOptions) ui.Element {
	t := uikit.Theme(ui.Current())
	attrs := []style.Attr{
		style.Align(style.Center), style.Gap(uikit.Px(t, theme.Sp2)), style.NoShrink(true),
		style.Radius(uikit.Px(t, theme.RadiusControl)), style.MinWidth(0),
	}
	if o.Rail {
		attrs = append(attrs, style.Width(uikit.Px(t, 36)), style.Height(uikit.Px(t, 32)), style.Justify(style.Center))
	} else {
		attrs = append(attrs, style.Padding(uikit.Px(t, 5), uikit.Px(t, theme.Sp2)), style.Justify(style.Start))
	}
	var row ui.Element
	if o.OnClick != nil {
		row = ui.ButtonBase().OnClick(o.OnClick)
		attrs = append(attrs, style.Hover(style.Background(style.Palette.SurfaceHover)), style.Pressed(style.Background(style.Palette.SurfacePressed)))
	} else {
		row = ui.Row()
	}
	row.Key(o.Key).Label(o.Text).Style(attrs...).Children(func() {
		dot := []style.Attr{
			style.Width(uikit.Px(t, 7)), style.Height(uikit.Px(t, 7)), style.Radius(uikit.Px(t, 4)),
			style.Background(o.Color), style.NoShrink(true),
		}
		if o.Rail {
			icon := o.RailIcon
			if icon == nil {
				icon = infoIcon
			}
			drawIcon(icon, uikit.Px(t, 18), style.Palette.TextMuted)
			ui.Box().Style(append(dot, style.Position(style.Absolute), style.Top(uikit.Px(t, 4)), style.Right(uikit.Px(t, 5)))...)
			return
		}
		ui.Box().Style(dot...)
		ui.Text(o.Text).Style(style.FontSize(uikit.Px(t, theme.FsCaption)), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0))
	})
	tip := o.Tip
	if o.Rail {
		tip = FirstOf(tip, o.Text)
	}
	return Tooltip(row, tip)
}
