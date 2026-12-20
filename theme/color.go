// Package theme provides the ActNow family's pure-Go colour primitives,
// OKLab/OKLCH perceptual tinting and mixing, WCAG 2.1 contrast helpers,
// the 8 standard 4x2 OKLCH colour themes (plus legacy preset compatibility),
// accent presets/custom accent adaptation, and Design Tokens.
//
// This package has zero UI-framework dependencies so apps, CLI tools,
// generators, and settings validators can share one source of truth.
package theme

import (
	"fmt"
	"strings"
)

// Color is a straight-alpha sRGB colour.
// Zero value {0, 0, 0, 0} is fully transparent black.
type Color struct {
	R, G, B, A uint8
}

// Common neutral endpoints.
var (
	Transparent = Color{0, 0, 0, 0}
	Black       = Color{0, 0, 0, 255}
	White       = Color{255, 255, 255, 255}
)

// RGB returns an opaque sRGB colour.
func RGB(r, g, b uint8) Color { return Color{R: r, G: g, B: b, A: 255} }

// RGBA returns an sRGB colour with alpha in [0, 1].
func RGBA(r, g, b uint8, alpha float32) Color {
	return Color{R: r, G: g, B: b, A: alphaByte(alpha)}
}

// IsZero reports whether c is the zero value.
func (c Color) IsZero() bool { return c == (Color{}) }

// Opaque returns c with A = 255.
func (c Color) Opaque() Color {
	c.A = 255
	return c
}

// Hex returns the canonical lowercase hex string: "#rrggbb" when opaque,
// or "#rrggbbaa" when translucent.
func (c Color) Hex() string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

// HexRGB returns the opaque lowercase "#rrggbb" spelling, ignoring alpha.
func (c Color) HexRGB() string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// String implements fmt.Stringer using Hex.
func (c Color) String() string { return c.Hex() }

// MustHex parses "#rgb", "#rgba", "#rrggbb", or "#rrggbbaa" (optional "#")
// and panics on invalid input. Use for package-level constants.
func MustHex(s string) Color {
	c, err := ParseHex(s)
	if err != nil {
		panic(err)
	}
	return c
}

// ParseHex parses "#rgb", "#rgba", "#rrggbb", or "#rrggbbaa" (optional "#").
func ParseHex(s string) (Color, error) {
	h := strings.TrimPrefix(strings.TrimSpace(s), "#")
	var v [8]uint8
	for i := 0; i < len(h) && i < len(v); i++ {
		d, ok := hexDigit(h[i])
		if !ok {
			return Color{}, fmt.Errorf("theme: invalid hex color %q", s)
		}
		v[i] = d
	}
	switch len(h) {
	case 3, 4:
		a := uint8(15)
		if len(h) == 4 {
			a = v[3]
		}
		return Color{R: v[0] * 17, G: v[1] * 17, B: v[2] * 17, A: a * 17}, nil
	case 6, 8:
		a := uint8(255)
		if len(h) == 8 {
			a = v[6]<<4 | v[7]
		}
		return Color{R: v[0]<<4 | v[1], G: v[2]<<4 | v[3], B: v[4]<<4 | v[5], A: a}, nil
	}
	return Color{}, fmt.Errorf("theme: invalid hex color %q", s)
}

// NormalizeHex parses an opaque sRGB hex string ("#rgb", "rgb", "#rrggbb",
// or "rrggbb") and returns its canonical lowercase "#rrggbb" spelling.
func NormalizeHex(s string) (string, bool) {
	h := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(s), "#"))
	if len(h) != 3 && len(h) != 6 {
		return "", false
	}
	for i := range len(h) {
		if _, ok := hexDigit(h[i]); !ok {
			return "", false
		}
	}
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	return "#" + h, true
}

// ParseHexOpaque parses an opaque sRGB hex string ("#rgb", "rgb", "#rrggbb",
// or "rrggbb") as an opaque Color.
func ParseHexOpaque(s string) (Color, bool) {
	canon, ok := NormalizeHex(s)
	if !ok {
		return Color{}, false
	}
	c, err := ParseHex(canon)
	if err != nil {
		return Color{}, false
	}
	return c, true
}

// Alpha returns c with its alpha channel multiplied by a in [0, 1].
// Matches mygo/style.Color.Alpha bit-for-bit.
func (c Color) Alpha(a float32) Color {
	c.A = alphaByte(float32(c.A) / 255 * a)
	return c
}

// Mix linearly interpolates from c to o in sRGB by t clamped to [0, 1].
// Matches mygo/style.Color.Mix bit-for-bit.
func (c Color) Mix(o Color, t float32) Color {
	t = max(0, min(t, 1))
	m := func(a, b uint8) uint8 { return uint8(float32(a)*(1-t) + float32(b)*t + 0.5) }
	return Color{R: m(c.R, o.R), G: m(c.G, o.G), B: m(c.B, o.B), A: m(c.A, o.A)}
}

// Over composites c over base using standard Porter-Duff source-over
// blending on straight-alpha sRGB colours. Matches mygo/style.Color.Over
// bit-for-bit.
func (c Color) Over(base Color) Color {
	ca, ba := float32(c.A)/255, float32(base.A)/255
	a := ca + ba*(1-ca)
	if a <= 0 {
		return Transparent
	}
	o := c.Mix(base, ba*(1-ca)/a)
	o.A = alphaByte(a)
	return o
}

func hexDigit(c byte) (uint8, bool) {
	switch {
	case '0' <= c && c <= '9':
		return c - '0', true
	case 'a' <= c && c <= 'f':
		return c - 'a' + 10, true
	case 'A' <= c && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

func alphaByte(a float32) uint8 {
	if a <= 0 {
		return 0
	}
	if a >= 1 {
		return 255
	}
	return uint8(a*255 + 0.5)
}
