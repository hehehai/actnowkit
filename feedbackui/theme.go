package feedbackui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
)

// Palette is the colors of the window, light or dark. The names follow
// the grey scale of the design (g0 the window, g9 the text).
type Palette struct {
	Background    style.Color // g0: the window, cards, the chosen segment's face (light)
	Raised        style.Color // g1: text fields, the footer
	Track         style.Color // g2: the segmented control's track, tiles loading, the number's chip
	Separator     style.Color // g3: lines between the rows
	Border        style.Color // g4: fields, tiles, buttons
	BorderStrong  style.Color // g5: the dashed "Add" tile
	Placeholder   style.Color // g6
	TextMuted     style.Color // g7: hints, captions
	TextSecondary style.Color // g8: labels
	Text          style.Color // g9
	SegmentOn     style.Color // the chosen segment's face
	Accent        style.Color // links, switches, check boxes, the progress
	AccentText    style.Color // text on Accent
	Danger        style.Color
	DangerBG      style.Color // the error report's card
	PrimaryFill   style.Color // the primary button (g9)
	PrimaryText   style.Color // its text (g0)
	Shadow        style.Color
}

// LightPalette is Dicta's light colors, the default.
func LightPalette() *Palette {
	return &Palette{
		Background: style.Hex("#ffffff"), Raised: style.Hex("#f7f7f7"), Track: style.Hex("#f2f2f2"), Separator: style.Hex("#ebebeb"),
		Border: style.Hex("#e0e0e0"), BorderStrong: style.Hex("#c7c7c7"), Placeholder: style.Hex("#a3a3a3"), TextMuted: style.Hex("#6e6e6e"),
		TextSecondary: style.Hex("#454545"), Text: style.Hex("#111111"), SegmentOn: style.Hex("#ffffff"),
		Accent: style.Hex("#0d9384"), AccentText: style.Hex("#ffffff"), Danger: style.Hex("#d93a33"), DangerBG: style.Hex("#fdf0ef"),
		PrimaryFill: style.Hex("#111111"), PrimaryText: style.Hex("#ffffff"), Shadow: style.RGBA(0, 0, 0, 0.12),
	}
}

// DarkPalette is Dicta's dark colors, the default.
func DarkPalette() *Palette {
	return &Palette{
		Background: style.Hex("#151515"), Raised: style.Hex("#1c1c1c"), Track: style.Hex("#232323"), Separator: style.Hex("#2b2b2b"),
		Border: style.Hex("#353535"), BorderStrong: style.Hex("#4a4a4a"), Placeholder: style.Hex("#6b6b6b"), TextMuted: style.Hex("#a3a3a3"),
		TextSecondary: style.Hex("#d0d0d0"), Text: style.Hex("#f2f2f2"), SegmentOn: style.Hex("#353535"),
		Accent: style.Hex("#2bb3a3"), AccentText: style.Hex("#06201c"), Danger: style.Hex("#ff6b61"), DangerBG: style.Hex("#33201f"),
		PrimaryFill: style.Hex("#f2f2f2"), PrimaryText: style.Hex("#151515"), Shadow: style.RGBA(0, 0, 0, 0.4),
	}
}

// PaletteFromTokens maps a shared theme palette to feedback UI. Pass the
// light and dark results to Theme.Light and Theme.Dark. A nil tok returns
// LightPalette. The returned palette does not alias tok.
func PaletteFromTokens(tok *theme.Tokens) *Palette {
	if tok == nil {
		return LightPalette()
	}
	color := func(c theme.Color) style.Color {
		return style.RGBA(c.R, c.G, c.B, float32(c.A)/255)
	}
	g := tok.G
	segment, shadow := tok.Bg, theme.Black.Alpha(.12)
	if theme.RelativeLuminance(tok.Bg) < theme.RelativeLuminance(tok.Text) {
		segment, shadow = g[4], theme.Black.Alpha(.4)
	}
	return &Palette{
		Background: color(tok.Bg), Raised: color(tok.Subtle), Track: color(g[2]), Separator: color(tok.Line),
		Border: color(g[4]), BorderStrong: color(g[5]), Placeholder: color(tok.Text3), TextMuted: color(tok.Text2),
		TextSecondary: color(g[8]), Text: color(tok.Text), SegmentOn: color(segment),
		Accent: color(tok.AccentFill), AccentText: color(tok.OnAccent),
		Danger: color(tok.Danger), DangerBG: color(tok.Danger.Alpha(.10).Over(tok.Bg)),
		PrimaryFill: color(tok.Ink), PrimaryText: color(tok.OnInk), Shadow: color(shadow),
	}
}

// PaletteOf derives a palette from a MyGo theme (an app whose own theme
// is set on its windows: Theme.FromMyGo).
func PaletteOf(t *ui.Theme) *Palette {
	p := LightPalette()
	if t.Dark {
		p = DarkPalette()
	}
	p.Background, p.Raised, p.Track = t.Background, t.Surface, t.SurfaceHover
	p.Border, p.BorderStrong = t.Border, t.Border
	p.Text, p.TextSecondary, p.TextMuted, p.Placeholder = t.Text, t.Text, t.TextMuted, t.TextMuted
	p.Accent, p.AccentText, p.Danger = t.Accent, t.AccentText, t.Danger
	p.PrimaryFill, p.PrimaryText = t.Text, t.Background
	p.SegmentOn = t.Background
	if t.Dark {
		p.SegmentOn = t.SurfacePressed
	}
	return p
}

// Theme is how the window looks. The zero Theme is Dicta's look (the
// design's), light or dark as the system is.
type Theme struct {
	// Light and Dark replace the default palettes (nil: LightPalette,
	// DarkPalette).
	Light, Dark *Palette
	// FromMyGo takes the colors from the MyGo theme of the window
	// (ui.Current().Theme(): the system's, or the one the app sets) instead.
	FromMyGo bool
	// DarkMode overrides the system's appearance: the app's own setting
	// (nil, or a func answering nil: the system's).
	DarkMode func() *bool
	// Radius of the buttons and fields (0: 7); the cards and tiles are 3
	// more.
	Radius float32
	// Font and MonoFont families ("": the system's; MonoFont "monospace"),
	// FontSize of the body text (0: 13).
	Font, MonoFont string
	FontSize       float32

	// Optional drawing of the controls, for an app whose own differ (nil:
	// the window's). They return the element; the window attaches OnClick,
	// Disabled and Label.
	PrimaryButton func(label string) ui.Element
	Button        func(label string) ui.Element
	Segmented     func(selected *ui.Signal[int], labels ...string) ui.Element
	Switch        func(on *ui.Signal[bool]) ui.Element
}

// dark: the app's appearance, else the theme's (the system's).
func (th *Theme) dark(t *ui.Theme) bool {
	if th.DarkMode != nil {
		if d := th.DarkMode(); d != nil {
			return *d
		}
	}
	return t.Dark
}

// palette for a MyGo theme t.
func (th *Theme) palette(t *ui.Theme) *Palette {
	if d := th.dark(t); d != t.Dark {
		base := ui.LightTheme()
		if d {
			base = ui.DarkTheme()
		}
		base.FontSize, base.Font = t.FontSize, t.Font
		t = base
	}
	switch {
	case th.FromMyGo:
		return PaletteOf(t)
	case t.Dark && th.Dark != nil:
		return th.Dark
	case t.Dark:
		return darkDefault
	case th.Light != nil:
		return th.Light
	}
	return lightDefault
}

var lightDefault, darkDefault = LightPalette(), DarkPalette()

func (th *Theme) radius() float32 {
	if th.Radius > 0 {
		return th.Radius
	}
	return 7
}

func (th *Theme) fontSize() float32 {
	if th.FontSize > 0 {
		return th.FontSize
	}
	return 13
}

func (th *Theme) mono() string {
	if th.MonoFont != "" {
		return th.MonoFont
	}
	return "monospace"
}

// mygoTheme is base in the palette's colors, for the widgets the window
// takes from MyGo (text fields, switches, check boxes).
func (th *Theme) mygoTheme(base *ui.Theme, p *Palette) *ui.Theme {
	t := *base
	t.Background, t.Surface, t.Border = p.Background, p.Raised, p.Border
	t.SurfaceHover, t.SurfacePressed = p.Track, p.Separator
	t.Text, t.TextMuted = p.Text, p.TextMuted
	t.Accent, t.AccentHover, t.AccentPressed, t.AccentText = p.Accent, p.Accent, p.Accent, p.AccentText
	t.Danger = p.Danger
	t.Focus = style.RGBA(p.Accent.R, p.Accent.G, p.Accent.B, 0.5)
	t.Selection = style.RGBA(p.Accent.R, p.Accent.G, p.Accent.B, 0.3)
	t.Radius = th.radius()
	t.FontSize = th.fontSize()
	if th.Font != "" {
		t.Font = th.Font
	}
	return &t
}

// applyWindowThemes configures the window's MyGo theme(s) so native widgets
// follow the palette and, unless DarkMode fixes it, the system appearance.
func (th *Theme) applyWindowThemes(c *ui.Context) {
	if th.FromMyGo {
		return
	}
	if th.DarkMode != nil {
		if d := th.DarkMode(); d != nil {
			base := ui.LightTheme()
			if *d {
				base = ui.DarkTheme()
			}
			c.SetTheme(th.mygoTheme(base, th.palette(base)))
			return
		}
	}
	lightBase := ui.LightTheme()
	darkBase := ui.DarkTheme()
	lightP := lightDefault
	if th.Light != nil {
		lightP = th.Light
	}
	darkP := darkDefault
	if th.Dark != nil {
		darkP = th.Dark
	}
	c.SetThemes(th.mygoTheme(lightBase, lightP), th.mygoTheme(darkBase, darkP))
}
