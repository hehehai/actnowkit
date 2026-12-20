// Package uikit bridges ActNow design tokens to MyGo retained-mode UI.
package uikit

import (
	"math"
	"runtime"
	"sync"
	"time"
	"weak"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
)

// StyleColor converts a straight-alpha sRGB token without changing its channels.
func StyleColor(c theme.Color) style.Color { return style.RGBA(c.R, c.G, c.B, float32(c.A)/255) }

// ThemeColor converts a concrete style color to straight-alpha sRGB. Resolve
// Palette or LightDark colors with ui.Theme.Resolve before calling ThemeColor.
func ThemeColor(c style.Color) theme.Color { return theme.Color{R: c.R, G: c.G, B: c.B, A: c.A} }

// NewLightDark reserves a private MyGo color pair. Keep it in stable theme
// state, not in a render callback. Use style.Palette for built-in roles;
// MyGo limits the number of custom pairs per process.
func NewLightDark(light, dark theme.Color) style.Color {
	return style.NewLightDark(StyleColor(light), StyleColor(dark))
}

// SetLightDark updates a pair made by NewLightDark without remounting its
// consumers. It returns false if MyGo could not reserve a private pair.
// After updating all pairs, reapply a fresh window theme to trigger repaint.
func SetLightDark(pair style.Color, light, dark theme.Color) bool {
	return style.SetLightDark(pair, StyleColor(light), StyleColor(dark))
}

// ThemeOption customizes the base UI theme before the tokens are applied.
// Use it for typography, density or widget behavior rather than token colors.
type ThemeOption func(*ui.Theme)

// WithFont selects a font family (empty uses the platform default).
func WithFont(family string) ThemeOption { return func(t *ui.Theme) { t.Font = family } }

// WithScale scales the platform's default font size and the shared spacing
// unit. Non-positive and non-finite scales leave the theme unchanged.
func WithScale(scale float32) ThemeOption {
	return func(t *ui.Theme) {
		if scale > 0 && !math.IsInf(float64(scale), 0) {
			t.FontSize, t.Spacing = baseFontSize*scale, theme.Sp1*scale
		}
	}
}

var baseFontSize = ui.LightTheme().FontSize

// Px scales a size designed at 100% to the theme's font scale. With a nil
// theme or an unset font size it returns dip unchanged.
func Px(t *ui.Theme, dip float32) float32 {
	if t == nil || !(t.FontSize > 0) || math.IsInf(float64(t.FontSize), 0) {
		return dip
	}
	return dip * (t.FontSize / baseFontSize)
}

// Inner returns the concentric radius of an inset surface, at least 4.
func Inner(outer, pad float32) float32 { return theme.Inner(outer, pad) }

func isDark(tok *theme.Tokens) bool {
	// Tokens carry the colors rather than an appearance flag.
	return theme.RelativeLuminance(tok.Bg) < theme.RelativeLuminance(tok.Text)
}

// StyleTheme makes a MyGo theme using tok (nil means default light).
// The color polarity determines the appearance. Tokens are copied to bind
// them to this theme independently of other windows or caller mutations.
func StyleTheme(tok *theme.Tokens, opts ...ThemeOption) *ui.Theme {
	t := ui.LightTheme()
	if tok != nil && isDark(tok) {
		t = ui.DarkTheme()
	}
	for _, opt := range opts {
		if opt != nil {
			opt(t)
		}
	}
	ApplyTheme(t, tok)
	return t
}

// ApplyTheme maps tokens onto t without changing its font or focus geometry.
// A nil tok uses the default tokens for t.Dark. Configure a fresh theme before
// installing it: mutating an already installed theme does not notify MyGo.
func ApplyTheme(t *ui.Theme, tok *theme.Tokens) {
	if tok == nil {
		tok = defaults(t.Dark)
	}
	t.Dark = isDark(tok)
	t.Background, t.Surface = StyleColor(tok.Bg), StyleColor(tok.G[2])
	t.SurfaceHover, t.SurfacePressed = StyleColor(tok.G[3]), StyleColor(tok.G[4])
	t.Border, t.BorderStrong = StyleColor(tok.Line), StyleColor(tok.G[5])
	if t.Dark {
		t.Border = StyleColor(tok.G[4])
	}
	t.Text, t.TextMuted = StyleColor(tok.Text), StyleColor(tok.Text2)
	t.Accent, t.AccentText = StyleColor(tok.Accent), StyleColor(tok.OnAccent)
	t.SetAccentFill(StyleColor(tok.AccentFill))
	t.AccentHover, t.AccentPressed = StyleColor(tok.AccentHover), StyleColor(tok.AccentPressed)
	t.InactiveAccent = StyleColor(tok.G[7])
	t.Danger, t.Warning, t.Success = StyleColor(tok.Danger), StyleColor(tok.Warning), StyleColor(tok.Success)
	t.Selection, t.Focus = StyleColor(tok.Accent.Alpha(.22)), StyleColor(tok.Accent.Alpha(.5))
	t.Inverse, t.InverseText = StyleColor(tok.Ink), StyleColor(tok.OnInk)
	thumb, hover, active := float32(.20), float32(.34), float32(.46)
	if t.Dark {
		t.Inverse, t.InverseText = StyleColor(tok.G[3]), t.Text
		thumb, hover, active = .22, .36, .48
	}
	t.Scrollbar, t.ScrollbarWidth = StyleColor(tok.Text.Alpha(thumb)), Px(t, 5)
	t.ScrollbarStyle = ui.ScrollbarStyle{
		TrackWidth: Px(t, 10), ThumbWidth: t.ScrollbarWidth, Radius: Px(t, 2.5), MinLength: Px(t, 28),
		Track: style.Transparent, Thumb: t.Scrollbar, Hover: StyleColor(tok.Text.Alpha(hover)), Active: StyleColor(tok.Text.Alpha(active)),
	}
	t.Radius, t.DialogRadius = Px(t, theme.RadiusControl), Px(t, theme.RadiusDialog)
	t.PopupRadius, t.ToastRadius, t.TooltipRadius = Px(t, theme.RadiusPopover), Px(t, theme.RadiusToast), Px(t, theme.RadiusTip)
	t.TitleWeight = 400
	t.TooltipDelay, t.TooltipRest = 700*time.Millisecond, true
	t.TooltipFadeIn, t.TooltipFadeOut = 130*time.Millisecond, 100*time.Millisecond
	bindTokens(t, tok)
}

// BindTheme installs a window's two token palettes and follows system light
// and dark appearance. A nil palette uses that side's default tokens. For a
// fixed appearance use c.SetTheme(StyleTheme(tok, opts...)) instead.
func BindTheme(c *ui.Context, light, dark *theme.Tokens, opts ...ThemeOption) {
	if light == nil {
		light = defaults(false)
	}
	if dark == nil {
		dark = defaults(true)
	}
	c.SetThemes(StyleTheme(light, opts...), StyleTheme(dark, opts...))
}

// Theme reads the current MyGo theme without subscribing to changes.
func Theme(c *ui.Context) *ui.Theme { return ui.Untrack(c.Theme) }

// Preferences reads the desktop preferences without subscribing to changes.
func Preferences(c *ui.Context) ui.Preferences { return ui.Untrack(c.Preferences) }

// TokOf reads the current tokens without subscribing to theme changes. Treat
// the result as read-only. An unbound MyGo theme gets the matching defaults.
func TokOf(c *ui.Context) *theme.Tokens { return tokensOf(Theme(c)) }

// Tokens is the subscribing counterpart of TokOf, for reactive attributes.
// Read the result without mutation, and never change themes in the reader.
func Tokens(c *ui.Context) *theme.Tokens { return tokensOf(c.Theme()) }

var (
	defaultLight = theme.TokensFor("", "", false)
	defaultDark  = theme.TokensFor("", "", true)
	// The registry owns neither UI themes nor windows. A cleanup removes the
	// snapshot after MyGo drops its last reference to a theme.
	themeTokens sync.Map // weak.Pointer[ui.Theme] -> *theme.Tokens
)

func defaults(dark bool) *theme.Tokens {
	if dark {
		return &defaultDark
	}
	return &defaultLight
}

func bindTokens(t *ui.Theme, tok *theme.Tokens) {
	snapshot := *tok
	key := weak.Make(t)
	if _, exists := themeTokens.Swap(key, &snapshot); !exists {
		runtime.AddCleanup(t, func(k weak.Pointer[ui.Theme]) { themeTokens.Delete(k) }, key)
	}
}

func tokensOf(t *ui.Theme) *theme.Tokens {
	if tok, ok := themeTokens.Load(weak.Make(t)); ok {
		return tok.(*theme.Tokens)
	}
	return defaults(t.Dark)
}
