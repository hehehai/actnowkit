package markdown

import (
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/hehehai/actnowkit/theme"
	"github.com/hehehai/actnowkit/uikit"
)

// Options configures a Markdown view. The zero value uses the current design
// tokens, enables selection, and opens only safe web and mail links.
type Options struct {
	// Size is the body text size at 100% scaling. Zero uses theme.FsBody.
	Size float32
	// Color overrides the primary text token when set.
	Color s.Color
	// OnLink receives the selected destination instead of opening it. The
	// caller decides which destinations (including app routes) it trusts.
	OnLink func(destination string)
	// LinkTip overrides the tooltip. An empty result suppresses the tooltip.
	// By default the Markdown title is used when present, otherwise the URL.
	LinkTip func(destination string) string
	// NoSelect excludes the view's text from text selection.
	NoSelect bool
}

// View parses source at mount time and draws it as a retained column. It
// keeps paragraph line breaks and does not execute HTML or load images.
func View(source string, o Options) ui.Element { return ViewDocument(Parse(source), o) }

// ViewDocument draws the current contents of doc. Nil renders an empty
// column. Later edits to doc are not applied to an already mounted view.
func ViewDocument(doc *parser.Document, o Options) ui.Element {
	if !(o.Size > 0) || math.IsInf(float64(o.Size), 0) {
		o.Size = theme.FsBody
	}
	c := ui.Current()
	v := renderer{o: o, palette: ui.NewMemo(func() palette {
		_ = c.Theme() // Track theme once; the bridge's helpers read untracked.
		return palette{*uikit.TokOf(c), uikit.Px(uikit.Theme(c), 1)}
	})}
	col := ui.Column().Style(s.MinWidth(0), s.Align(s.Stretch), v.styled(func(p palette) s.Attr {
		return s.Gap(p.px(theme.Sp2))
	}))
	if o.NoSelect {
		col.Unselectable()
	} else {
		col.Selectable()
	}
	return col.Children(func() {
		if doc != nil {
			v.blocks(doc, 0, textStyle{size: o.Size})
		}
	})
}

type palette struct {
	theme.Tokens
	scale float32
}

func (p palette) px(dip float32) float32 { return dip * p.scale }

type renderer struct {
	o       Options
	palette *ui.Memo[palette]
}

func (v renderer) styled(fn func(palette) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr { return fn(v.palette.Get()) })
}

type textStyle struct {
	size   float32
	weight s.Weight
	align  s.Alignment
	muted  bool
	strike bool
}

func (v renderer) ink(p palette, st textStyle) s.Color {
	if st.muted {
		return uikit.StyleColor(p.Text2)
	}
	if v.o.Color.IsSet() {
		return v.o.Color
	}
	return uikit.StyleColor(p.Text)
}

func (v renderer) blocks(doc *parser.Document, parent int, st textStyle) {
	for i := range doc.Children(parent) {
		b := doc.Block(i)
		switch b.Kind {
		case parser.Heading:
			h := st
			h.weight = 600
			switch b.Level {
			case 1:
				h.size += theme.FsTitle - theme.FsBody
			case 2:
				h.size += theme.FsSection - theme.FsBody
			}
			v.text(pieces(doc.Inlines(i)), h).Key(i).Role(ui.RoleHeading).Level(b.Level)
		case parser.Paragraph:
			v.text(pieces(doc.Inlines(i)), st).Key(i)
		case parser.CodeBlock, parser.HTMLBlock:
			v.literal(strings.TrimSuffix(doc.Lines(i), "\n"), st, b.Kind == parser.CodeBlock).Key(i)
		case parser.Quote:
			ui.Column().Key(i).Style(s.MinWidth(0), s.Align(s.Stretch), v.styled(func(p palette) s.Attr {
				return s.Of(s.Gap(p.px(theme.Sp1)), s.Padding(0, 0, 0, p.px(theme.Sp3)),
					s.BorderWidth(0, 0, 0, 2), s.BorderColor(uikit.StyleColor(p.Line)))
			})).Children(func() {
				q := st
				q.muted = true
				v.blocks(doc, i, q)
			})
		case parser.ThematicBreak:
			ui.Box().Key(i).Style(s.Height(1), v.styled(func(p palette) s.Attr {
				return s.Background(uikit.StyleColor(p.Line))
			}))
		case parser.List:
			v.list(doc, i, st)
		case parser.Table:
			v.table(doc, i, st)
		}
	}
}

func (v renderer) literal(text string, st textStyle, code bool) ui.Element {
	if !code {
		return v.text([]piece{{runs: []run{{text: text}}}}, st)
	}
	return ui.Column().Style(s.MinWidth(0), s.Align(s.Stretch), v.styled(func(p palette) s.Attr {
		return s.Of(s.Padding(p.px(theme.Sp2), p.px(theme.Sp3)), s.Radius(p.px(theme.RadiusControl)),
			s.Background(uikit.StyleColor(p.Subtle)))
	})).Children(func() {
		ui.Text(text).Style(s.MinWidth(0), s.Font(theme.MonoFont), s.LineHeight(1.45), v.styled(func(p palette) s.Attr {
			return s.Of(s.FontSize(p.px(compact(st.size))), s.TextColor(v.ink(p, st)))
		}))
	})
}

func compact(size float32) float32 { return size * theme.FsCaption / theme.FsBody }

func (v renderer) text(ps []piece, st textStyle) ui.Element {
	attrs := []s.Attr{s.LineHeight(1.5), s.MinWidth(0), s.TextAlign(st.align), v.styled(func(p palette) s.Attr {
		return s.Of(s.FontSize(p.px(st.size)), s.TextColor(v.ink(p, st)))
	})}
	if st.weight != 0 {
		attrs = append(attrs, s.FontWeight(st.weight))
	}
	if st.strike {
		attrs = append(attrs, s.Strikethrough(true))
	}
	if len(ps) == 0 {
		return ui.Text("").Style(attrs...)
	}
	if len(ps) == 1 && ps[0].dest == "" {
		return v.spans(ps[0].runs).Style(attrs...)
	}
	return ui.RichText(func() {
		for i, p := range ps {
			el := v.spans(p.runs).Key(i)
			if p.dest == "" || (v.o.OnLink == nil && !ui.SafeToOpen(p.dest)) {
				continue
			}
			el.Style(s.Cursor(s.CursorPointer), s.Underline(true), v.styled(func(k palette) s.Attr {
				return s.TextColor(uikit.StyleColor(k.AccentInk))
			})).Role(ui.RoleLink).Value(p.dest).OnClick(func() {
				if v.o.OnLink != nil {
					v.o.OnLink(p.dest)
				} else {
					ui.Current().OpenURL(p.dest)
				}
			})
			tip := p.title
			if v.o.LinkTip != nil {
				tip = ui.Untrack(func() string { return v.o.LinkTip(p.dest) })
			} else if tip == "" {
				tip = p.dest
			}
			if tip != "" {
				el.Tooltip(tip)
			}
		}
	}).Style(attrs...)
}

func (v renderer) spans(runs []run) ui.Element {
	for _, r := range runs {
		if r.code {
			return ui.Spans(func() []ui.Span {
				return spans(runs, uikit.StyleColor(v.palette.Get().Hover))
			})
		}
	}
	return ui.Spans(spans(runs, s.Color{}))
}

func spans(runs []run, codeBg s.Color) []ui.Span {
	result := make([]ui.Span, 0, len(runs))
	for _, r := range runs {
		var attrs []s.Attr
		if r.bold {
			attrs = append(attrs, s.FontWeight(600))
		}
		if r.italic {
			attrs = append(attrs, s.Italic(true))
		}
		if r.strike {
			attrs = append(attrs, s.Strikethrough(true))
		}
		if r.code {
			attrs = append(attrs, s.Font(theme.MonoFont), s.Background(codeBg))
		}
		result = append(result, ui.Span{Text: r.text, Style: s.Of(attrs...)})
	}
	return result
}

func (v renderer) list(doc *parser.Document, i int, st textStyle) {
	b := doc.Block(i)
	gap := float32(theme.Sp1)
	if !b.Tight {
		gap = theme.Sp2
	}
	// Reserve enough room for the widest ordered marker on every row.
	n := b.Number
	for range doc.Children(i) {
		n++
	}
	markerWidth := float32(theme.Sp4)
	if b.Ordered {
		markerWidth = max(markerWidth, float32(len(strconv.Itoa(n-1))+1)*v.o.Size*0.65)
	}
	ui.Column().Key(i).Role(ui.RoleList).Style(s.MinWidth(0), s.Align(s.Stretch), v.styled(func(p palette) s.Attr {
		return s.Gap(p.px(gap))
	})).Children(func() {
		n := b.Number
		for j := range doc.Children(i) {
			var marker string
			if b.Ordered {
				marker = strconv.Itoa(n) + string(b.Marker)
			}
			v.listItem(doc, j, marker, markerWidth, gap, st)
			n++
		}
	})
}

func (v renderer) listItem(doc *parser.Document, i int, marker string, width, gap float32, st textStyle) {
	task := doc.Block(i).Task
	ui.Row().Key(i).Role(ui.RoleListItem).Style(s.MinWidth(0), s.Align(s.Start), v.styled(func(p palette) s.Attr {
		return s.Gap(p.px(theme.Sp1))
	})).Children(func() {
		ui.Row().Unselectable().Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.End), v.styled(func(p palette) s.Attr {
			return s.Of(s.Width(p.px(width)), s.Height(p.px(st.size*1.5)))
		})).Children(func() { v.marker(doc, i, marker, st) })
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Stretch), v.styled(func(p palette) s.Attr {
			return s.Gap(p.px(gap))
		})).Children(func() {
			detail := st
			if task == parser.Checked {
				detail.muted, detail.strike = true, true
			}
			v.blocks(doc, i, detail)
		})
	})
}

func (v renderer) marker(doc *parser.Document, i int, marker string, st textStyle) {
	switch task := doc.Block(i).Task; {
	case task != parser.NoTask:
		checked := task == parser.Checked
		var label string
		for j := range doc.Children(i) {
			label = parser.PlainText(doc.Inlines(j))
			break
		}
		ui.Box().Role(ui.RoleCheckBox).Label(label).ReadOnly(true).Checked(checked).
			Style(s.Align(s.Center), s.Justify(s.Center), v.styled(func(p palette) s.Attr {
				size := p.px(theme.Sp3)
				shape := s.Of(s.Width(size), s.Height(size), s.Radius(size/4))
				if checked {
					return s.Of(shape, s.Background(uikit.StyleColor(p.AccentFill)))
				}
				return s.Of(shape, s.BorderWidth(1.5), s.BorderColor(uikit.StyleColor(p.Text3)))
			})).Children(func() {
			if checked {
				ui.Text("✓").AccessHidden(true).Style(s.FontWeight(600), v.styled(func(p palette) s.Attr {
					return s.Of(s.FontSize(p.px(theme.FsMicro)), s.TextColor(uikit.StyleColor(p.OnAccent)))
				}))
			}
		})
	case marker != "":
		ui.Text(marker).Style(s.SingleLine(true), v.styled(func(p palette) s.Attr {
			return s.Of(s.FontSize(p.px(st.size)), s.TextColor(uikit.StyleColor(p.Text2)))
		}))
	default:
		ui.Box().Style(v.styled(func(p palette) s.Attr {
			d := p.px(theme.Sp1)
			return s.Of(s.Width(d), s.Height(d), s.Radius(d/2), s.Background(uikit.StyleColor(p.Text2)))
		}))
	}
}

func (v renderer) table(doc *parser.Document, i int, st textStyle) {
	table := doc.Block(i)
	ui.Column().Key(i).Role(ui.RoleTable).Style(s.MinWidth(0), s.Align(s.Stretch), s.Overflow(s.Clip), v.styled(func(p palette) s.Attr {
		return s.Of(s.BorderWidth(1), s.BorderColor(uikit.StyleColor(p.Line)), s.Radius(p.px(theme.RadiusControl)))
	})).Children(func() {
		for j := range doc.Children(i) {
			header := doc.Block(j).Header
			ui.Row().Key(j).Role(ui.RoleRow).Style(s.Align(s.Stretch), v.styled(func(p palette) s.Attr {
				if header {
					return s.Background(uikit.StyleColor(p.Subtle))
				}
				return s.Of(s.BorderWidth(1, 0, 0, 0), s.BorderColor(uikit.StyleColor(p.Line)))
			})).Children(func() {
				col := 0
				for k := range doc.Children(j) {
					ct, role := st, ui.RoleCell
					ct.size = compact(st.size)
					if header {
						ct.weight, role = 600, ui.RoleColumnHeader
					}
					if col < len(table.Align) {
						switch table.Align[col] {
						case parser.AlignCenter:
							ct.align = s.Center
						case parser.AlignRight:
							ct.align = s.End
						}
					}
					v.text(pieces(doc.Inlines(k)), ct).Key(k).Role(role).Style(s.Grow(1), s.Basis(0), v.styled(func(p palette) s.Attr {
						return s.Padding(p.px(theme.Sp1), p.px(theme.Sp2))
					}))
					col++
				}
			})
		}
	})
}
