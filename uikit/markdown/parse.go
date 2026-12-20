// Package markdown renders selectable Markdown with ActNow design tokens.
package markdown

import "github.com/egoist/mygo/ui/markdown/parser"

// Parse parses CommonMark with tables, task lists and strikethrough. Each call
// returns a separate document; the parser lazily computes inlines, so a single
// document should not be used concurrently without synchronization.
func Parse(source string) *parser.Document {
	doc := parser.New(parser.ExtTables | parser.ExtTaskLists | parser.ExtStrikethrough)
	doc.Set(source)
	return doc
}

type run struct {
	text                       string
	bold, italic, strike, code bool
}

// piece is a sequence of styled runs, optionally one whole link. Keeping
// the link's identity separate preserves its target and tooltip even when its
// label mixes bold, italic and code.
type piece struct {
	runs        []run
	dest, title string
}

func pieces(in []parser.Inline) []piece {
	var out []piece
	var plain []run
	flush := func() {
		if len(plain) != 0 {
			out = append(out, piece{runs: plain})
			plain = nil
		}
	}
	var walk func(int, int, run, *[]run, int)
	walk = func(start, end int, base run, dst *[]run, depth int) {
		// Beyond this purely visual nesting limit, keep the label's text.
		if depth == 64 {
			base.text = parser.PlainText(in[start:end])
			if base.text != "" {
				*dst = append(*dst, base)
			}
			return
		}
		for i := start; i < end; i = in[i].Next {
			n := in[i]
			r := base
			r.text = n.Text
			switch n.Kind {
			case parser.Emphasis, parser.Strong, parser.Strikethrough:
				r.italic = r.italic || n.Kind == parser.Emphasis
				r.bold = r.bold || n.Kind == parser.Strong
				r.strike = r.strike || n.Kind == parser.Strikethrough
				walk(i+1, n.Next, r, dst, depth+1)
				continue
			case parser.Link:
				if dst == &plain && n.Dest != "" && !n.Pending {
					flush()
					p := piece{dest: n.Dest, title: n.Title}
					walk(i+1, n.Next, r, &p.runs, depth+1)
					if len(p.runs) != 0 {
						out = append(out, p)
					}
				} else {
					walk(i+1, n.Next, r, dst, depth+1)
				}
				continue
			case parser.Image:
				// Render only the user-provided description; never fetch the image.
				r.text = parser.PlainText(in[i+1 : n.Next])
			case parser.SoftBreak, parser.LineBreak:
				r.text = "\n"
			case parser.Code:
				r.code = true
			}
			if r.text != "" {
				*dst = append(*dst, r)
			}
		}
	}
	walk(0, len(in), run{}, &plain, 0)
	flush()
	return out
}
