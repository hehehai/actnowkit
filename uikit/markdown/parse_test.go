package markdown

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/markdown/parser"
)

func TestParseBlocks(t *testing.T) {
	doc := Parse(strings.Join([]string{
		"# 周会纪要", "", "First line", "Second line", "",
		"- [x] completed", "  - nested", "- [ ] queued", "", "7) numbered", "",
		"> quoted", "> > inner", "", "---", "",
		"~~~go", "  fmt.Println(1)", "~~~", "",
		"| Name | Count |", "| :--- | ---: |", "| A\\|B | **2** |",
	}, "\r\n"))
	root := slices.Collect(doc.Children(0))
	want := []parser.Kind{parser.Heading, parser.Paragraph, parser.List, parser.List, parser.Quote, parser.ThematicBreak, parser.CodeBlock, parser.Table}
	if got := kinds(doc, root); !slices.Equal(got, want) {
		t.Fatalf("blocks = %v, want %v", got, want)
	}
	if b := doc.Block(root[0]); b.Level != 1 || parser.PlainText(doc.Inlines(root[0])) != "周会纪要" {
		t.Errorf("heading = %+v", b)
	}
	if got := plain(pieces(doc.Inlines(root[1]))); got != "First line\nSecond line" {
		t.Errorf("paragraph = %q", got)
	}
	items := slices.Collect(doc.Children(root[2]))
	if len(items) != 2 || doc.Block(items[0]).Task != parser.Checked || doc.Block(items[1]).Task != parser.Unchecked {
		t.Fatalf("unexpected task items %v", items)
	}
	if got := kinds(doc, slices.Collect(doc.Children(items[0]))); !slices.Equal(got, []parser.Kind{parser.Paragraph, parser.List}) {
		t.Errorf("nested item blocks = %v", got)
	}
	if b := doc.Block(root[3]); !b.Ordered || b.Number != 7 || b.Marker != ')' {
		t.Errorf("ordered list = %+v", b)
	}
	if got := kinds(doc, slices.Collect(doc.Children(root[4]))); !slices.Equal(got, []parser.Kind{parser.Paragraph, parser.Quote}) {
		t.Errorf("quote blocks = %v", got)
	}
	if b := doc.Block(root[6]); !b.Fenced || b.Language() != "go" || doc.Lines(root[6]) != "  fmt.Println(1)\n" {
		t.Errorf("code block = %+v, %q", b, doc.Lines(root[6]))
	}
	table := doc.Block(root[7])
	rows := slices.Collect(doc.Children(root[7]))
	if len(rows) != 2 || !doc.Block(rows[0]).Header || !slices.Equal(table.Align, []parser.Align{parser.AlignLeft, parser.AlignRight}) {
		t.Fatalf("table = %+v, rows %v", table, rows)
	}
	cells := slices.Collect(doc.Children(rows[1]))
	if len(cells) != 2 || parser.PlainText(doc.Inlines(cells[0])) != "A|B" || parser.PlainText(doc.Inlines(cells[1])) != "2" {
		t.Errorf("table cells = %v", cells)
	}
}

func TestInlinePieces(t *testing.T) {
	doc := Parse("snake_case \\*lit\\* [**粗 *斜* `码`**](/notes/a(b) \"title\") ~~删~~尾")
	ps := pieces(doc.Inlines(1))
	if got := plain(ps); got != "snake_case *lit* 粗 斜 码 删尾" {
		t.Errorf("plain text = %q", got)
	}
	if len(ps) != 3 || ps[1].dest != "/notes/a(b)" || ps[1].title != "title" {
		t.Fatalf("pieces = %+v", ps)
	}
	var bold, italic, code, strike bool
	for _, p := range ps {
		for _, r := range p.runs {
			bold = bold || r.bold && strings.Contains(r.text, "粗")
			italic = italic || r.bold && r.italic && r.text == "斜"
			code = code || r.bold && r.code && r.text == "码"
			strike = strike || r.strike && r.text == "删"
		}
	}
	if !bold || !italic || !code || !strike {
		t.Errorf("formatting: bold %v, italic %v, code %v, strike %v", bold, italic, code, strike)
	}
}

func TestListStopsAtFollowingBlock(t *testing.T) {
	for input, next := range map[string]parser.Kind{
		"- item\n# Heading":                parser.Heading,
		"- item\n---":                      parser.ThematicBreak,
		"- item\n> quoted":                 parser.Quote,
		"- item\n  continued\n~~~\nx\n~~~": parser.CodeBlock,
	} {
		doc := Parse(input)
		got := kinds(doc, slices.Collect(doc.Children(0)))
		if !slices.Equal(got, []parser.Kind{parser.List, next}) {
			t.Errorf("Parse(%q) blocks = %v", input, got)
		}
	}
}

func kinds(doc *parser.Document, indexes []int) []parser.Kind {
	ks := make([]parser.Kind, len(indexes))
	for j, i := range indexes {
		ks[j] = doc.Block(i).Kind
	}
	return ks
}

func plain(ps []piece) string {
	var s strings.Builder
	for _, p := range ps {
		for _, r := range p.runs {
			s.WriteString(r.text)
		}
	}
	return s.String()
}
