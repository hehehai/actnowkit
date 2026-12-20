package theme

// Perceptual colour space helpers in OKLab / OKLCH (Björn Ottosson, 2020).
// Matches the exact matrices and gamut-backoff algorithm used by Act,
// Inboxly, and AudioSmith so tinted theme neutrals reproduce bit-for-bit.

import "math"

// ToLinear converts an 8-bit sRGB channel (0..255) to linear light [0, 1].
func ToLinear(v uint8) float64 {
	x := float64(v) / 255
	if x <= 0.04045 {
		return x / 12.92
	}
	return math.Pow((x+0.055)/1.055, 2.4)
}

// FromLinear converts linear light [0, 1] to an 8-bit sRGB channel (0..255).
func FromLinear(x float64) uint8 {
	x = max(0, min(x, 1))
	if x <= 0.0031308 {
		x *= 12.92
	} else {
		x = 1.055*math.Pow(x, 1/2.4) - 0.055
	}
	return uint8(math.Round(max(0, min(x, 1)) * 255))
}

// RGBToOKLab converts an sRGB Color (ignoring alpha) to OKLab (L, a, b).
func RGBToOKLab(c Color) (L, a, b float64) {
	r, g, bl := ToLinear(c.R), ToLinear(c.G), ToLinear(c.B)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*bl)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*bl)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*bl)
	return 0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.8086757660*s
}

// OklabL returns c's perceptual OKLab lightness in [0, 1].
func OklabL(c Color) float64 {
	l, _, _ := RGBToOKLab(c)
	return l
}

// OKLabToLinearRGB converts OKLab (L, a, b) to linear sRGB, which may fall
// outside [0, 1] when out of the sRGB gamut.
func OKLabToLinearRGB(L, a, b float64) (r, g, bl float64) {
	l1 := L + 0.3963377774*a + 0.2158037573*b
	m1 := L - 0.1055613458*a - 0.0638541728*b
	s1 := L - 0.0894841775*a - 1.2914855480*b
	l3, m3, s3 := l1*l1*l1, m1*m1*m1, s1*s1*s1
	return 4.0767416621*l3 - 3.3077115913*m3 + 0.2309699292*s3,
		-1.2684380046*l3 + 2.6097574011*m3 - 0.3413193965*s3,
		-0.0041960863*l3 - 0.7034186147*m3 + 1.7076147010*s3
}

// OklchLinear converts OKLCH (L, C, hueDegrees) to linear sRGB, which may
// fall outside [0, 1] when out of the sRGB gamut.
func OklchLinear(l, c, h float64) (r, g, b float64) {
	rad := h * math.Pi / 180
	return OKLabToLinearRGB(l, c*math.Cos(rad), c*math.Sin(rad))
}

// Tinted returns c at its OKLab lightness with chroma ch at hue (degrees),
// backing off chroma when sRGB has less gamut at that lightness (e.g. near white).
func Tinted(c Color, hue, ch float64) Color {
	return TintedAt(OklabL(c), hue, ch, c)
}

// TintedAt converts OKLCH (l, ch, hue) to an opaque sRGB Color, backing off
// chroma in 1% steps until it fits inside the sRGB gamut; returns orElse if
// even zero chroma is outside gamut.
func TintedAt(l, hue, ch float64, orElse Color) Color {
	const eps = 1e-4
	for k := 0; k <= 100; k++ {
		r, g, b := OklchLinear(l, ch*float64(100-k)/100, hue)
		if r >= -eps && r <= 1+eps && g >= -eps && g <= 1+eps && b >= -eps && b <= 1+eps {
			return RGB(FromLinear(r), FromLinear(g), FromLinear(b))
		}
	}
	return orElse
}

// MixOKLab perceptually interpolates from c1 to c2 in OKLab space by t
// clamped to [0, 1]. Alpha is interpolated linearly.
func MixOKLab(c1, c2 Color, t float64) Color {
	t = max(0, min(t, 1))
	if t == 0 {
		return c1
	}
	if t == 1 {
		return c2
	}
	l1, a1, b1 := RGBToOKLab(c1)
	l2, a2, b2 := RGBToOKLab(c2)
	L := l1 + (l2-l1)*t
	a := a1 + (a2-a1)*t
	b := b1 + (b2-b1)*t
	r, g, bl := OKLabToLinearRGB(L, a, b)
	// If out of sRGB gamut, back off chroma along the same hue.
	const eps = 1e-4
	if r < -eps || r > 1+eps || g < -eps || g > 1+eps || bl < -eps || bl > 1+eps {
		ch := math.Hypot(a, b)
		hue := math.Atan2(b, a) * 180 / math.Pi
		out := TintedAt(L, hue, ch, RGB(FromLinear(r), FromLinear(g), FromLinear(bl)))
		out.A = uint8(math.Round(float64(c1.A)*(1-t) + float64(c2.A)*t))
		return out
	}
	alpha := uint8(math.Round(float64(c1.A)*(1-t) + float64(c2.A)*t))
	return Color{R: FromLinear(r), G: FromLinear(g), B: FromLinear(bl), A: alpha}
}
