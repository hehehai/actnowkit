package feedbackui

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/hehehai/actnowkit/theme"
)

func TestPaletteFromTokens(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tok := theme.TokensFor(theme.IDPine, "#f48", dark)
		p := PaletteFromTokens(&tok)
		check := func(name string, got style.Color, want theme.Color) {
			t.Helper()
			if (theme.Color{R: got.R, G: got.G, B: got.B, A: got.A}) != want {
				t.Errorf("dark=%v: %s: got %v, want %v", dark, name, got, want)
			}
		}
		check("background", p.Background, tok.Bg)
		check("secondary text", p.TextMuted, tok.Text2)
		check("placeholder", p.Placeholder, tok.Text3)
		check("accent fill", p.Accent, tok.AccentFill)
		check("accent text", p.AccentText, tok.OnAccent)
		check("danger card", p.DangerBG, tok.Danger.Alpha(.10).Over(tok.Bg))
		segment := tok.Bg
		if dark {
			segment = tok.G[4]
		}
		check("active segment", p.SegmentOn, segment)
	}
	if got := PaletteFromTokens(nil); *got != *LightPalette() {
		t.Fatal("nil did not preserve the light default")
	}
}
