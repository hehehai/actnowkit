package feedbackui

// The window's controls, drawn as the design has them unless the app's
// Theme draws its own; and the small glyphs (no font has them all).

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// frame carries the window's context, theme metrics and live palette accessor.
type frame struct {
	c  *ui.Context
	w  *Window
	th *Theme
	fs float32 // body font size
	r  float32 // control radius
}

// pal returns the palette for the current theme (tracks system appearance
// when called inside a reactive binding or style.Dynamic).
func (f *frame) pal() *Palette {
	if f.w != nil && f.w.rev != nil {
		f.w.rev.Get()
	}
	return f.th.palette(f.c.Theme())
}

func (f *frame) text(s string) ui.Element {
	return ui.Text(s).Style(style.FontSize(f.fs), style.TextColor(func() style.Color { return f.pal().Text }))
}

func (f *frame) muted(s string) ui.Element {
	return ui.Text(s).Style(style.FontSize(f.fs-1.5), style.TextColor(func() style.Color { return f.pal().TextMuted }))
}

func (f *frame) label(s string) ui.Element {
	return ui.Text(s).Style(style.FontSize(f.fs), style.TextColor(func() style.Color { return f.pal().TextSecondary }))
}

// button is a secondary button.
func (f *frame) button(key, label string) ui.Element {
	if f.th.Button != nil {
		return f.th.Button(label).Key(key)
	}
	b := ui.ButtonBase().Key(key).Style(
		style.Padding(6, 15),
		style.Radius(f.r),
		style.Background(func() style.Color { return f.pal().Background }),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color { return f.pal().Border }),
		style.NoShrink(true),
	).Label(label)
	b.Children(func() {
		ui.Text(label).Style(
			style.FontSize(f.fs),
			style.FontWeight(500),
			style.TextColor(func() style.Color { return f.pal().Text }),
			style.NoWrap(true),
		)
	})
	return b
}

// primary is the primary button. disabled may be nil (always enabled).
func (f *frame) primary(key, label string, disabled func() bool) ui.Element {
	isDisabled := func() bool { return disabled != nil && disabled() }
	if f.th.PrimaryButton != nil {
		el := f.th.PrimaryButton(label).Key(key)
		if disabled != nil {
			el.Disabled(isDisabled)
		}
		return el
	}
	b := ui.ButtonBase().Key(key).Style(
		style.Padding(6, 15),
		style.Radius(f.r),
		style.BorderWidth(1),
		style.NoShrink(true),
		style.Dynamic(func() style.Attr {
			p := f.pal()
			if isDisabled() {
				// MyGo already dims disabled controls; use a clear neutral surface
				// instead of stacking extra opacity on top of inverted primary colors.
				return style.Of(style.Background(p.Separator), style.BorderColor(p.Border))
			}
			return style.Of(style.Background(p.PrimaryFill), style.BorderColor(p.PrimaryFill))
		}),
	).Label(label)
	if disabled != nil {
		b.Disabled(isDisabled)
	}
	b.Children(func() {
		ui.Text(label).Style(
			style.FontSize(f.fs),
			style.FontWeight(500),
			style.TextColor(func() style.Color {
				p := f.pal()
				if isDisabled() {
					return p.Text
				}
				return p.PrimaryText
			}),
			style.NoWrap(true),
		)
	})
	return b
}

// link is a text button in the accent color.
func (f *frame) link(key, label string, size float32) ui.Element {
	b := ui.ButtonBase().Key(key).Style(style.Padding(0), style.NoShrink(true)).Role(ui.RoleLink).Label(label)
	b.Children(func() {
		ui.Text(label).Style(
			style.FontSize(size),
			style.TextColor(func() style.Color { return f.pal().Accent }),
			style.NoWrap(true),
		)
	})
	return b
}

// segmented is the Bug / Idea / Question control.
func (f *frame) segmented(key string, sel *ui.Signal[int], labels ...string) ui.Element {
	if f.th.Segmented != nil {
		return f.th.Segmented(sel, labels...).Key(key)
	}
	row := ui.Row().Key(key).Style(
		style.Background(func() style.Color { return f.pal().Track }),
		style.Radius(f.r+1),
		style.Padding(2),
		style.Gap(2),
		style.NoShrink(true),
	).Role(ui.RoleRadioGroup)
	row.Children(func() {
		for i, l := range labels {
			idx := i
			b := ui.ButtonBase().Key(idx).Style(
				style.Padding(4, 13),
				style.Radius(f.r-1),
				style.Dynamic(func() style.Attr {
					if sel.Get() == idx {
						p := f.pal()
						return style.Of(
							style.Background(p.SegmentOn),
							style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: p.Shadow}),
						)
					}
					return style.Attr{}
				}),
			).Role(ui.RoleRadio).Checked(func() bool { return sel.Get() == idx }).Label(l)
			b.Children(func() {
				ui.Text(l).Style(
					style.FontSize(f.fs),
					style.NoWrap(true),
					style.Dynamic(func() style.Attr {
						p := f.pal()
						if sel.Get() == idx {
							return style.Of(style.TextColor(p.Text), style.FontWeight(500))
						}
						return style.TextColor(p.TextSecondary)
					}),
				)
			})
			b.OnClick(func() { sel.Set(idx) })
		}
	})
	return row
}

// toggle is a switch.
func (f *frame) toggle(key string, on *ui.Signal[bool], label string) ui.Element {
	if f.th.Switch != nil {
		return f.th.Switch(on).Key(key).Label(label)
	}
	return ui.Switch(on, "").Key(key).Label(label).Style(style.NoShrink(true))
}

// ---- glyphs ----

// stroke draws a polyline through pts (x, y pairs) with round caps.
func stroke(p *ui.Painter, width float32, col style.Color, pts ...float32) {
	var path ui.Path
	path.MoveTo(pts[0], pts[1])
	for i := 2; i+1 < len(pts); i += 2 {
		path.LineTo(pts[i], pts[i+1])
	}
	p.StrokePath(&path, width, col)
}

func fixedColor(c style.Color) func(*ui.Painter) style.Color {
	return func(*ui.Painter) style.Color { return c }
}

func (f *frame) paintColor(pick func(*Palette) style.Color) func(*ui.Painter) style.Color {
	return func(p *ui.Painter) style.Color { return pick(f.th.palette(p.Theme())) }
}

// cross is an ✕ of side s.
func cross(s, width float32, col func(*ui.Painter) style.Color) ui.Element {
	return ui.Box().Style(style.Width(s), style.Height(s), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		in := s * 0.22
		c := col(p)
		stroke(p, width, c, r.X+in, r.Y+in, r.X+s-in, r.Y+s-in)
		stroke(p, width, c, r.X+s-in, r.Y+in, r.X+in, r.Y+s-in)
	})
}

// plus is a + of side s.
func plus(s, width float32, col func(*ui.Painter) style.Color) ui.Element {
	return ui.Box().Style(style.Width(s), style.Height(s), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		c := col(p)
		p.Line(r.X+s/2, r.Y+1, r.X+s/2, r.Y+s-1, width, c)
		p.Line(r.X+1, r.Y+s/2, r.X+s-1, r.Y+s/2, width, c)
	})
}

// check is a ✓ of side s.
func check(s, width float32, col func(*ui.Painter) style.Color) ui.Element {
	return ui.Box().Style(style.Width(s), style.Height(s), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		x, y := r.X, r.Y
		stroke(p, width, col(p), x+s*0.18, y+s*0.52, x+s*0.42, y+s*0.76, x+s*0.84, y+s*0.26)
	})
}

// chevron points left (dir -1) or right (1).
func chevron(s, width float32, dir float32, col func(*ui.Painter) style.Color) ui.Element {
	return ui.Box().Style(style.Width(s), style.Height(s), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+s/2, r.Y+s/2
		d := s * 0.2
		stroke(p, width, col(p), cx-d*dir, cy-2*d, cx+d*dir, cy, cx-d*dir, cy+2*d)
	})
}

// playButton is the white disc with a triangle over a video's tile.
func playButton(s float32) ui.Element {
	return ui.Box().Style(style.Width(s), style.Height(s), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, style.RGBA(255, 255, 255, 0.88), s/2)
		var tri ui.Path
		cx, cy := r.X+s/2+1.5, r.Y+s/2
		tri.MoveTo(cx-4.5, cy-6).LineTo(cx+5, cy).LineTo(cx-4.5, cy+6).Close()
		p.FillPath(&tri, style.Hex("#111111"))
	})
}

// dot is a filled circle.
func dot(s float32, col func() style.Color) ui.Element {
	return ui.Box().Style(style.Width(s), style.Height(s), style.Radius(s/2), style.Background(col), style.NoShrink(true))
}
