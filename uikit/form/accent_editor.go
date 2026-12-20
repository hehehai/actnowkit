package form

import (
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
	"github.com/hehehai/actnowkit/uikit"
)

// accentEditor is mounted with the popover, so these drafts and key handlers
// exist only while it is open. Its reactive read functions never write state.
func accentEditor(px func(float32) float32, texts Texts, initial theme.Color, choose func(string)) {
	x := hsvOf(initial)
	hue := ui.NewSignal(x.h)
	sv := ui.NewSignal([2]float64{x.s, x.v})
	draft := ui.NewSignal(initial.HexRGB())
	apply := func() {
		p := sv.Peek()
		hex := (hsv{hue.Peek(), p[0], p[1]}).color().HexRGB()
		if draft.Peek() != hex {
			draft.Set(hex)
		}
		choose(hex)
	}
	updateSquare := func(s, v float64) {
		p := [2]float64{unit(s), unit(v)}
		if sv.Peek() != p {
			sv.Set(p)
			apply()
		}
	}
	square := ui.Box().Key("accent-sv").Label(texts.Saturation).Focusable().Style(
		style.Height(px(126)), style.NoShrink(true), style.Radius(px(theme.RadiusTag)), style.Overflow(style.Clip),
		style.Cursor(style.CursorCrosshair), style.Dynamic(func() style.Attr {
			tint := uikit.StyleColor((hsv{hue.Get(), 1, 1}).color())
			return ui.GradientFill(ui.LinearGradient{From: uikit.StyleColor(theme.White), To: tint, Angle: 90})
		}),
	)
	size := square.Size()
	square.OnPointer(func(e ui.PointerEvent) {
		if e.Button == 0 && (e.Kind == ui.PointerPress || e.Kind == ui.PointerMove) {
			if b := size.Peek(); b.Width > 0 && b.Height > 0 {
				updateSquare(float64(e.X/b.Width), 1-float64(e.Y/b.Height))
			}
		}
	}).OnKey(func(e ui.KeyEvent) bool {
		if e.Mods != 0 {
			return false
		}
		p := sv.Peek()
		switch e.Key {
		case ui.KeyLeft:
			p[0] -= 0.01
		case ui.KeyRight:
			p[0] += 0.01
		case ui.KeyDown:
			p[1] -= 0.01
		case ui.KeyUp:
			p[1] += 0.01
		default:
			return false
		}
		updateSquare(p[0], p[1])
		return true
	}).Children(func() {
		ui.Box().IgnoreInput(true).AccessHidden(true).Style(style.Position(style.Absolute), style.Insets(0),
			ui.GradientFill(ui.LinearGradient{From: style.Transparent, To: uikit.StyleColor(theme.Black), Angle: 180}),
		)
		ui.Box().IgnoreInput(true).AccessHidden(true).Style(style.Position(style.Absolute),
			style.Left(func() style.Length { return style.Percent(float32(100 * sv.Get()[0])) }),
			style.Top(func() style.Length { return style.Percent(float32(100 * (1 - sv.Get()[1]))) }),
			style.Margin(-px(6), 0, 0, -px(6)), style.Width(px(12)), style.Height(px(12)), style.Radius(px(6)),
			style.BorderWidth(2), style.BorderColor(uikit.StyleColor(theme.White)),
			style.Shadow(style.BoxShadow{Blur: 2, Color: uikit.StyleColor(theme.Black)}),
		)
	})
	ui.StepSlider(hue, 0, 360, 1).Key("accent-hue").Label(texts.Hue).OnChange(apply)
	ui.Row().Style(style.Gap(px(theme.Sp2)), style.Align(style.Center)).Children(func() {
		accentDisc(px(18)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(func() style.Color {
			p := sv.Get()
			return uikit.StyleColor((hsv{hue.Get(), p[0], p[1]}).color())
		}))
		takeHex := func(submit bool) {
			input := draft.Peek()
			// Don't treat a partially typed #rrggbb as a complete #rgb.
			if !submit && len(strings.TrimPrefix(strings.TrimSpace(input), "#")) != 6 {
				return
			}
			if color, ok := theme.ParseHexOpaque(input); ok {
				v := hsvOf(color)
				if v.s > 0 && hue.Peek() != v.h {
					hue.Set(v.h)
				}
				if next := [2]float64{v.s, v.v}; sv.Peek() != next {
					sv.Set(next)
				}
				hex := color.HexRGB()
				if submit && input != hex {
					draft.Set(hex)
				}
				choose(hex)
			}
		}
		in := ui.TextInput(draft)
		in.Key("accent-hex").Label(texts.HexColor).Style(style.Grow(1), style.MinWidth(0))
		in.OnChange(func() { takeHex(false) }).OnSubmit(func() { takeHex(true) })
	})
}

type hsv struct{ h, s, v float64 }

func hsvOf(c theme.Color) hsv {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := max(r, g, b), min(r, g, b)
	d := hi - lo
	if d == 0 {
		return hsv{v: hi}
	}
	var h float64
	switch hi {
	case r:
		h = (g - b) / d
	case g:
		h = 2 + (b-r)/d
	default:
		h = 4 + (r-g)/d
	}
	return hsv{math.Mod(360+60*h, 360), d / hi, hi}
}

func (x hsv) color() theme.Color {
	channel := func(n float64) uint8 {
		k := math.Mod(n+x.h/60, 6)
		return uint8(math.Round(255 * x.v * (1 - x.s*max(0, min(k, 4-k, 1)))))
	}
	return theme.RGB(channel(5), channel(3), channel(1))
}

func unit(x float64) float64 { return max(0, min(x, 1)) }
