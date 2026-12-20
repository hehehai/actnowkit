package theme

// WCAG 2.1 relative-luminance contrast helpers shared across the ActNow
// apps: computing contrast ratios, mixing colours just enough to meet AA
// targets on one or more grounds, and deriving readable fills/text on
// accent and semantic colours.

const (
	// MinContrast is WCAG 2.1 AA for normal text (4.5:1).
	MinContrast = 4.5
	// MinContrastLarge is WCAG 2.1 AA for large/bold text and non-text UI
	// components such as icons, focus rings, and switches (3:1).
	MinContrastLarge = 3.0
)

// OnAccentDark is the near-black foreground text used on bright accent fills.
var OnAccentDark = MustHex("#101010")

// maxFillDarken is the maximum black mix FillFor may apply before
// AccentFill prefers OnAccentDark on the original colour instead.
const maxFillDarken = 0.3

// RelativeLuminance returns the WCAG 2.1 relative luminance of c (opaque)
// in [0, 1]. Note that for all 256 8-bit sRGB channel values, thresholds
// 0.03928 (WCAG 2.0) and 0.04045 (WCAG 2.1 / IEC 61966-2-1) produce the
// exact same result.
func RelativeLuminance(c Color) float64 {
	return 0.2126*ToLinear(c.R) + 0.7152*ToLinear(c.G) + 0.0722*ToLinear(c.B)
}

// Contrast returns the WCAG contrast ratio (1..21) of fg over bg.
// Translucent fg is composited over bg first.
func Contrast(fg, bg Color) float64 {
	if fg.A < 255 {
		fg = bg.Mix(Color{R: fg.R, G: fg.G, B: fg.B, A: 255}, float32(fg.A)/255)
	}
	a, b := RelativeLuminance(fg), RelativeLuminance(bg)
	if a < b {
		a, b = b, a
	}
	return (a + 0.05) / (b + 0.05)
}

// ReadableMix keeps c as close to itself as possible while achieving at
// least minimum contrast against every colour in grounds, mixing toward
// the endpoint in 1% sRGB steps.
func ReadableMix(c, toward Color, minimum float64, grounds ...Color) Color {
	if len(grounds) == 0 {
		return c
	}
	for step := 0; step < 100; step++ {
		x := c.Mix(toward, float32(step)/100)
		ok := true
		for _, bg := range grounds {
			if Contrast(x, bg) < minimum {
				ok = false
				break
			}
		}
		if ok {
			return x
		}
	}
	return toward
}

// OnAccent returns the foreground text colour on bg: White when White
// reaches MinContrastLarge (3:1) or beats OnAccentDark, else OnAccentDark.
func OnAccent(bg Color) Color {
	if c := Contrast(White, bg); c >= MinContrastLarge || c >= Contrast(OnAccentDark, bg) {
		return White
	}
	return OnAccentDark
}

// FillFor returns the fill carrying white text for c: c itself if White
// already reads at MinContrast (4.5:1) on c, else c mixed with as little
// Black as needed (in 1% steps).
func FillFor(c Color) Color {
	for i := 0; i <= 100; i++ {
		f := c.Mix(Black, float32(i)/100)
		if Contrast(White, f) >= MinContrast {
			return f
		}
	}
	return Black
}

// OnAccentMuted returns OnAccent(bg) with reduced opacity for secondary
// text on bg: 80% if that passes MinContrast, else stepping up through
// 85%, 90%, 95% to opaque.
func OnAccentMuted(bg Color) Color {
	fg := OnAccent(bg)
	for _, a := range []float32{0.8, 0.85, 0.9, 0.95} {
		if Contrast(fg.Alpha(a), bg) >= MinContrast {
			return fg.Alpha(a)
		}
	}
	return fg
}

// AccentFill returns the fill and foreground text colour for controls
// carrying text on accent c: White on FillFor(c) unless c had to darken
// past 30% and OnAccentDark already reads at MinContrast on c itself
// (for bright accents such as dark-mode amber or mint).
func AccentFill(c Color) (fill, on Color) {
	fill = FillFor(c)
	if darkenOf(c, fill) <= maxFillDarken || Contrast(OnAccentDark, c) < MinContrast {
		return fill, OnAccent(fill)
	}
	return c, OnAccentDark
}

// darkenOf returns the smallest black mix fraction (0..1, in 1% steps)
// that produces fill from c.
func darkenOf(c, fill Color) float32 {
	for i := 0; i <= 100; i++ {
		if c.Mix(Black, float32(i)/100) == fill {
			return float32(i) / 100
		}
	}
	return 1
}
