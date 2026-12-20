// Package form provides retained-mode settings layout and appearance controls.
package form

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
	"github.com/hehehai/actnowkit/uikit"
)

// SettingControlW is the standard width in DIPs of fields, selects and sliders.
const SettingControlW = 220

// SettingW returns the standard control width at the theme's scale.
func SettingW(t *ui.Theme) float32 { return uikit.Px(t, SettingControlW) }

// SectionTitle renders a small semantic heading. A caller may override its
// default heading level of 2 with Element.Level.
func SectionTitle(title string) ui.Element {
	c := ui.Current()
	return ui.Text(title).Role(ui.RoleHeading).Level(2).Style(
		style.FontSize(uikit.Px(uikit.Theme(c), theme.FsCaption)), style.FontWeight(600),
		style.TextColor(func() style.Color { return uikit.StyleColor(uikit.Tokens(c).Text2) }),
	)
}

// SettingGroup builds a rounded card with an optional section title. A
// divider separates each non-nil item builder. Include a row's footnote in
// the same builder as its row to avoid a divider between them. The list
// defines the divider positions; reactive content inside any item can change
// independently without relying on ambient group state.
func SettingGroup(key, title string, items ...func()) ui.Element {
	c := ui.Current()
	t := uikit.Theme(c)
	px := func(dip float32) float32 { return uikit.Px(t, dip) }
	group := withKey(ui.Column().Role(ui.RoleGroup), key).Style(
		style.Width(style.Fill), style.Gap(px(6)), style.NoShrink(true),
	)
	if title != "" {
		group.Label(title)
	}
	return group.Children(func() {
		if title != "" {
			SectionTitle(title).Style(style.MarginStart(px(theme.Sp1)))
		}
		ui.Column().Style(
			style.Padding(px(2), px(theme.Sp3)), style.Radius(px(theme.RadiusCard)),
			style.Background(func() style.Color { return uikit.StyleColor(uikit.Tokens(c).Sidebar) }),
		).Children(func() {
			first := true
			for _, item := range items {
				if item == nil {
					continue
				}
				if !first {
					ui.Box().IgnoreInput(true).AccessHidden(true).Style(
						style.Height(1), style.NoShrink(true),
						style.Background(func() style.Color { return uikit.StyleColor(uikit.Tokens(c).Line.Alpha(0.6)) }),
					)
				}
				first = false
				item()
			}
		})
	})
}

// SettingRow lays out the title and optional subtitle next to right-aligned
// controls. At narrow widths the controls wrap onto a second line.
func SettingRow(key, title, subtitle string, controls func()) ui.Element {
	c := ui.Current()
	t := uikit.Theme(c)
	px := func(dip float32) float32 { return uikit.Px(t, dip) }
	return withKey(ui.Row(), key).Style(
		style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center),
		style.GapX(px(theme.Sp4)), style.GapY(px(6)), style.MinHeight(px(40)), style.Padding(px(theme.Sp2), 0),
	).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(px(160)), style.MinWidth(0), style.Gap(px(2))).Children(func() {
			ui.Text(title).Style(style.FontSize(px(theme.FsBody)), style.MinWidth(0))
			if subtitle != "" {
				ui.Text(subtitle).Style(captionStyle(c))
			}
		})
		if controls != nil {
			ui.Row().Style(
				style.MinWidth(0), style.MarginStart(style.AutoMargin), style.Wrap(true),
				style.Gap(px(theme.Sp2)), style.Align(style.Center), style.Justify(style.End),
			).Children(controls)
		}
	})
}

// SettingBlock lays out arbitrary full-width content as a group item.
func SettingBlock(key string, content func()) ui.Element {
	t := uikit.Theme(ui.Current())
	block := withKey(ui.Column(), key).Style(style.Width(style.Fill),
		style.Gap(uikit.Px(t, theme.Sp2)), style.Padding(uikit.Px(t, theme.Sp2), 0))
	if content != nil {
		block.Children(content)
	}
	return block
}

// SettingFoot places explanatory content under a row, without its own divider
// when built in the same group item as that row.
func SettingFoot(key string, content func()) ui.Element {
	t := uikit.Theme(ui.Current())
	foot := withKey(ui.Column(), key).Style(style.Width(style.Fill), style.Gap(uikit.Px(t, theme.Sp1)),
		style.Padding(0, 0, uikit.Px(t, theme.Sp2), 0))
	if content != nil {
		foot.Children(content)
	}
	return foot
}

// Footnote renders muted caption text. Pass a reactive string reader to
// update the note without rebuilding its row or controls.
func Footnote[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(captionStyle(ui.Current()))
}

func captionStyle(c *ui.Context) style.Attr {
	return style.Of(style.MinWidth(0), style.FontSize(uikit.Px(uikit.Theme(c), theme.FsCaption)),
		style.TextColor(func() style.Color { return uikit.StyleColor(uikit.Tokens(c).Text2) }))
}

func withKey(el ui.Element, key string) ui.Element {
	if key != "" {
		return el.Key(key)
	}
	return el
}
