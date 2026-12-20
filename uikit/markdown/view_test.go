package markdown

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
	"github.com/hehehai/actnowkit/uikit"
)

func TestViewBlocksAndLink(t *testing.T) {
	var clicked, tipped string
	const source = "## Notes\n\n- [x] Task complete\n- [**Citation**](/notes/a?at=3)\n\n> Quote\n\n~~~\ncode block\n~~~\n\n| Header |\n| --- |\n| Cell |\n"
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Padding(16)).Children(func() {
			View(source, Options{
				OnLink:  func(url string) { clicked = url },
				LinkTip: func(url string) string { tipped = url; return "Citation details" },
			})
		})
	}, 480, 460)
	defer tt.Close()
	tt.Frame()
	for _, text := range []string{"Notes", "Task complete", "Citation", "Quote", "code block", "Header", "Cell"} {
		if !tt.HasText(text) {
			t.Errorf("%q not shown: %q", text, tt.Texts())
		}
	}
	if heading, ok := tt.AccessByRole(ui.RoleHeading, "Notes"); !ok || heading.Level != 2 {
		t.Errorf("heading not exposed at level 2: %+v", heading)
	}
	if box, ok := tt.AccessByRole(ui.RoleCheckBox, "Task complete"); !ok || !box.Checked {
		t.Errorf("checked task not exposed: %+v", box)
	}
	clickText(t, tt, "Citation")
	if clicked != "/notes/a?at=3" || tipped != clicked || len(tt.OpenedURLs()) != 0 {
		t.Errorf("link clicked %q, tooltip called with %q, opened %q", clicked, tipped, tt.OpenedURLs())
	}
}

func TestViewDefaultLinks(t *testing.T) {
	tt := ui.NewTester(func() {
		View("[Web](https://example.com)\n\n[Relative](/notes/a)\n\n[Local file](file:///notes/a)", Options{})
	}, 320, 160)
	defer tt.Close()
	tt.Frame()
	clickText(t, tt, "Relative")
	clickText(t, tt, "Local file")
	clickText(t, tt, "Web")
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{"https://example.com"}) {
		t.Errorf("opened %q, want only web URL", got)
	}
}

func TestViewSelection(t *testing.T) {
	for _, noSelect := range []bool{false, true} {
		tt := ui.NewTester(func() {
			View("First **line**\n\nSecond line", Options{NoSelect: noSelect})
		}, 300, 140)
		tt.Frame()
		clickText(t, tt, "First line")
		tt.SetClipboard("unchanged")
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Key(ui.Cmd, ui.KeyC)
		want := "First line\nSecond line"
		if noSelect {
			want = "unchanged"
		}
		if got := tt.Clipboard(); got != want {
			t.Errorf("NoSelect %v: copied %q, want %q", noSelect, got, want)
		}
		tt.Close()
	}
}

func TestViewThemeUpdateKeepsTree(t *testing.T) {
	var ctx *ui.Context
	mounted := 0
	light, dark := theme.TokensFor("", "", false), theme.TokensFor("", "", true)
	tt := ui.NewTester(func() {
		mounted++
		ctx = ui.Current()
		ctx.SetTheme(uikit.StyleTheme(&light))
		View("Measured text", Options{})
	}, 320, 140)
	defer tt.Close()
	tt.Frame()
	before, ok := tt.Find("Measured text")
	if !ok {
		t.Fatal("text not shown")
	}
	ctx.SetTheme(uikit.StyleTheme(&dark, uikit.WithScale(1.75)))
	tt.Frame()
	after, ok := tt.Find("Measured text")
	if !ok || after.H <= before.H || mounted != 1 {
		t.Errorf("theme update: before %+v, after %+v, mounts %d", before, after, mounted)
	}
}

func clickText(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("no %q in %q", text, tt.Texts())
	}
	tt.ClickAt(ui.Point{X: r.X + 6, Y: r.Y + r.H/2})
	tt.Frame()
}
