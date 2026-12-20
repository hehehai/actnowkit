package uikit

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
)

func TestColorRoundTrip(t *testing.T) {
	for a := range 256 {
		c := theme.Color{R: 51, G: 127, B: 254, A: uint8(a)}
		s := StyleColor(c)
		if got := ThemeColor(s); got != c || !s.IsSet() {
			t.Fatalf("round trip %v => %v (set: %t)", c, got, s.IsSet())
		}
	}
}

func TestThemeMapping(t *testing.T) {
	for _, p := range theme.Presets {
		for _, dark := range []bool{false, true} {
			tok := theme.TokensFor(p.ID, "#f48", dark)
			th := StyleTheme(&tok, WithFont("monospace"), WithScale(1.25))
			if th.Dark != dark || th.Font != "monospace" || th.Spacing != 5 ||
				th.Radius != 1.25*theme.RadiusControl || th.DialogRadius != 1.25*theme.RadiusDialog {
				t.Errorf("%q dark=%t: incorrect mode, font or metrics", p.ID, dark)
			}
			if th.Background != StyleColor(tok.Bg) || th.TextMuted != StyleColor(tok.Text2) ||
				th.AccentFill() != StyleColor(tok.AccentFill) || th.AccentText != StyleColor(tok.OnAccent) {
				t.Errorf("%q dark=%t: incorrect background, text or accent mapping", p.ID, dark)
			}
			if *tokensOf(th) != tok || tokensOf(th) == &tok {
				t.Errorf("%q dark=%t: expected a copied token snapshot", p.ID, dark)
			}
		}
	}
	if Inner(22, 8) != 14 || Inner(5, 8) != 4 || Px(nil, 5) != 5 {
		t.Fatal("incorrect concentric radius or unit scale")
	}
}

func TestThemeBinding(t *testing.T) {
	light := theme.TokensFor("", "#f48", false)
	dark := theme.TokensFor("", "#3ae", true)
	var reads, peeks int
	var got, peek theme.Color
	var prefs ui.Preferences
	tt := ui.NewTester(func() {
		c := ui.Current()
		BindTheme(c, &light, &dark)
		ui.Text("example").Style(style.TextColor(func() style.Color {
			reads++
			got = Tokens(c).Accent
			return StyleColor(got)
		}))
		ui.Effect(func() {
			peeks++
			peek = TokOf(c).Accent
			prefs = Preferences(c)
		})
	}, 160, 80)
	defer tt.Close()
	tt.SetDark(false)
	if got != light.Accent || peek != light.Accent || reads == 0 || peeks != 1 {
		t.Fatalf("light: tracked %v (%d reads), untracked %v (%d reads)", got, reads, peek, peeks)
	}
	n := reads
	tt.SetDark(true)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if got != dark.Accent || peek != light.Accent || reads <= n || peeks != 1 || prefs.ReduceMotion {
		t.Fatalf("dark: tracked %v (%d reads), untracked %v (%d reads), prefs %+v", got, reads, peek, peeks, prefs)
	}
}

func TestMutableLightDark(t *testing.T) {
	pair := NewLightDark(theme.Black, theme.White)
	if got := ThemeColor(ui.DarkTheme().Resolve(pair)); got != theme.White {
		t.Fatalf("initial dark color = %v", got)
	}
	l, d := theme.MustHex("#1238"), theme.MustHex("#2346")
	if !SetLightDark(pair, l, d) {
		t.Fatal("could not update mutable pair")
	}
	if ThemeColor(ui.LightTheme().Resolve(pair)) != l || ThemeColor(ui.DarkTheme().Resolve(pair)) != d {
		t.Fatal("light/dark pair did not update both sides")
	}
	if SetLightDark(style.LightDark(StyleColor(l), StyleColor(d)), theme.Black, theme.White) {
		t.Fatal("immutable MyGo pair was mutated")
	}
}
