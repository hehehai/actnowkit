package theme

// Design Tokens for the ActNow family: 10-step neutral grey scale, type
// scale (Fs*), spacing scale (Sp*), corner radius scale (Radius*), and
// the semantic colour Tokens struct — all pure Go with zero UI-framework
// dependencies.

// Corner radii, DIPs at 100% scale.
const (
	RadiusTag     = 8  // small tags, badges, compact icon buttons, tooltips
	RadiusControl = 10 // buttons, inputs, textareas, selects, segmented controls, tabs, list/sidebar rows
	RadiusMenu    = 12 // menus, popovers (compact), toasts
	RadiusToast   = 12 // footer toasts
	RadiusTip     = 8  // tooltips and info popups
	RadiusCard    = 14 // cards in pages/dialogs, setting groups, side drawers
	RadiusPopover = 14 // floating popovers, dropdown menus, colour/sound pickers
	RadiusNotice  = 14 // transient activity/status cards
	RadiusDialog  = 22 // modals, dialogs, settings window, command palette
	RadiusWindow  = 26 // macOS 26 toolbar window outer radius (for concentric Inner)
	RadiusChip    = 99 // pill-shaped chips
)

// Inner returns the concentric inner radius for an element inset by pad
// inside an outer panel rounded to outer (at least 4 DIPs).
func Inner(outer, pad float32) float32 { return max(outer-pad, 4) }

// Type scale, DIPs at 100% scale.
const (
	FsTitle     = 20 // hero / empty-state / setup titles
	FsPageTitle = 15 // title bar page titles (regular weight; matches FsSection)
	FsSection   = 15 // section headings, dialog titles
	FsBody      = 13 // primary body text
	FsCaption   = 12 // secondary lines, captions
	FsMicro     = 11 // badges, keyboard hints
)

// Spacing steps, DIPs at 100% scale: 4, 8, 12, 16, 20, 24, 32.
const (
	Sp1 = 4
	Sp2 = 8
	Sp3 = 12
	Sp4 = 16
	Sp5 = 20
	Sp6 = 24
	Sp8 = 32
)

// Standard window chrome dimensions and monospace font stack.
const (
	TitleBarHeight = 52
	SidebarWidth   = 200
	MonoFont       = "ui-monospace, SFMono-Regular, Menlo, monospace"
)

// Greys is the 10-step neutral scale, from page background (0) to
// primary text (9).
type Greys [10]Color

// Base untinted neutral grey scales — identical across Act, Inboxly,
// AudioSmith, and Dicta.
var (
	LightGreys = Greys{
		MustHex("#ffffff"), MustHex("#f7f7f7"), MustHex("#f2f2f2"), MustHex("#ebebeb"), MustHex("#e0e0e0"),
		MustHex("#c7c7c7"), MustHex("#a3a3a3"), MustHex("#6e6e6e"), MustHex("#454545"), MustHex("#111111"),
	}
	DarkGreys = Greys{
		MustHex("#151515"), MustHex("#1c1c1c"), MustHex("#232323"), MustHex("#2b2b2b"), MustHex("#353535"),
		MustHex("#4a4a4a"), MustHex("#6b6b6b"), MustHex("#a3a3a3"), MustHex("#d0d0d0"), MustHex("#f2f2f2"),
	}
)

// LightPageL is the OKLab lightness of a tinted light theme's page
// surface: slightly below pure white so subtle hue tints stay visible.
const LightPageL = 0.988

// surfaceChroma scales a theme variant's surface chroma per neutral stop 0..6.
var surfaceChroma = [2][7]float64{
	{0.6, 1, 1, 1, 1, 0.8, 0.6}, // light
	{1, 1, 1, 1, 1, 0.8, 0.6},   // dark
}

// Neutrals holds the 10-step neutral scale plus secondary/tertiary text
// and ink interaction shades for one appearance.
type Neutrals struct {
	G          Greys
	Text2      Color
	Text3      Color
	InkHover   Color
	InkPressed Color
}

// DefaultNeutrals returns the untinted neutral palette for light or dark
// appearance (matching Act's audited contrast values for Text2/Text3).
func DefaultNeutrals(dark bool) Neutrals {
	if dark {
		return Neutrals{
			G:          DarkGreys,
			Text2:      DarkGreys[7],
			Text3:      DarkGreys[6],
			InkHover:   MustHex("#dcdcdc"),
			InkPressed: MustHex("#c4c4c4"),
		}
	}
	return Neutrals{
		G:          LightGreys,
		Text2:      MustHex("#686868"),
		Text3:      MustHex("#8c8c8c"),
		InkHover:   MustHex("#2e2e2e"),
		InkPressed: MustHex("#454545"),
	}
}

// ThemeNeutrals computes the neutral scale of themeID in light or dark
// appearance. Unknown themeIDs fall back to the default neutral palette.
func ThemeNeutrals(themeID string, dark bool) Neutrals {
	return themeNeutralsWithBase(themeID, dark, DefaultNeutrals(dark))
}

func themeNeutralsWithBase(themeID string, dark bool, n Neutrals) Neutrals {
	v, ok := PresetNamed(themeID).Variant(dark)
	if !ok {
		return n
	}
	side := 0
	if dark {
		side = 1
	}
	for i := range n.G {
		switch {
		case i == 0 && !dark:
			n.G[0] = TintedAt(LightPageL, v.Hue, v.Surface*surfaceChroma[0][0], n.G[0])
		case i < 7:
			n.G[i] = Tinted(n.G[i], v.Hue, v.Surface*surfaceChroma[side][i])
		case i < 9:
			n.G[i] = Tinted(n.G[i], v.Hue, v.Text)
		default:
			n.G[i] = Tinted(n.G[i], v.Hue, v.Text*0.6)
		}
	}
	n.Text2 = Tinted(n.Text2, v.Hue, v.Text)
	n.Text3 = Tinted(n.Text3, v.Hue, v.Text*0.9)
	n.InkHover = Tinted(n.InkHover, v.Hue, v.Text)
	n.InkPressed = Tinted(n.InkPressed, v.Hue, v.Text)

	// Self-correct Text3 and Text2 toward primary text until WCAG targets hold.
	to := n.G[9]
	for i := 1; i <= 20 && (Contrast(n.Text3, n.G[0]) < 3.3 || Contrast(n.Text3, n.G[1]) < 3.1); i++ {
		n.Text3 = n.Text3.Mix(to, 0.02)
	}
	for i := 1; i <= 20 && Contrast(n.Text2, n.G[3]) < 4.6; i++ {
		n.Text2 = n.Text2.Mix(to, 0.02)
	}
	return n
}

// Tokens holds the complete pure-Go semantic colour palette for one
// appearance (light or dark) of a theme and accent.
type Tokens struct {
	G Greys

	// Surfaces.
	Bg      Color // pages, dialogs
	Sidebar Color // sidebar, status bar
	Subtle  Color // card fills
	Hover   Color // ghost buttons and hovered rows
	Pressed Color // pressed controls and chosen rows
	Line    Color // hairlines: dividers, borders

	// Translucent ink overlays for actions/badges sitting over tinted rows.
	ActHover   Color
	ActPressed Color
	BadgeFill  Color

	// Multi-row selection tints.
	Selected      Color
	SelectedHover Color

	// Text hierarchy.
	Text  Color // primary
	Text2 Color // secondary
	Text3 Color // tertiary / muted

	// Primary neutral CTA ink (near-black in light, near-white in dark).
	Ink        Color
	InkHover   Color
	InkPressed Color
	OnInk      Color

	// Accent tokens.
	Accent        Color // state: rings, progress, switches, focus
	AccentSoft    Color // subtle tinted badge/chip background (12% alpha)
	AccentInk     Color // accent as readable text on Bg (WCAG AA >= 4.5:1)
	AccentFill    Color // fill carrying text (buttons, selected pills)
	AccentHover   Color // hovered AccentFill
	AccentPressed Color // pressed AccentFill
	OnAccent      Color // foreground text on AccentFill (WCAG AA >= 4.5:1)

	// Recording / destructive accent (red-orange).
	Record        Color
	RecordSoft    Color
	RecordFill    Color
	RecordHover   Color
	RecordPressed Color
	OnRecord      Color

	// Semantic status colours.
	Success Color
	Warning Color
	Danger  Color
}

// Options customises TokensForWithOptions for apps that preserve specific
// legacy or product-tuned overrides (e.g. Inboxly's darker light-mode
// semantic text colours or stricter multi-surface accent contrast).
// A zero Options uses the family's standard defaults.
type Options struct {
	// LightText2 / LightText3 / DarkText3 override the base Text2/Text3
	// before theme tinting (when non-zero).
	LightText2 Color
	LightText3 Color
	DarkText3  Color

	// LightSuccess / LightWarning / LightDanger override light-mode
	// semantic colours (when non-zero).
	LightSuccess Color
	LightWarning Color
	LightDanger  Color

	// EnforceRowTextContrast ensures Text2 >= 4.5:1 and Text3 >= 3:1
	// against the chosen row surface (G[3] in light, G[4] in dark),
	// matching Inboxly's stricter list-row readability check.
	EnforceRowTextContrast bool

	// EnforceSidebarAccentContrast ensures a resolved accent (preset or
	// custom) meets >= 3:1 against both Bg and Sidebar, and AccentInk
	// meets >= 4.5:1 against Bg, Sidebar, Hover, and chosen row.
	EnforceSidebarAccentContrast bool
}

// TokensFor returns the complete pure-Go Tokens for themeID, accent
// ("" = theme's own, a preset ID in AccentPresets, or a custom hex
// colour), and appearance (light/dark).
func TokensFor(themeID, accent string, dark bool) Tokens {
	return TokensForWithOptions(themeID, accent, dark, Options{})
}

// TokensForWithOptions builds Tokens with optional app-specific overrides.
func TokensForWithOptions(themeID, accent string, dark bool, opts Options) Tokens {
	preset := PresetNamed(themeID)

	base := DefaultNeutrals(dark)
	if !dark {
		if !opts.LightText2.IsZero() {
			base.Text2 = opts.LightText2
		}
		if !opts.LightText3.IsZero() {
			base.Text3 = opts.LightText3
		}
	} else if !opts.DarkText3.IsZero() {
		base.Text3 = opts.DarkText3
	}

	n := themeNeutralsWithBase(preset.ID, dark, base)
	g := n.G

	if opts.EnforceRowTextContrast {
		row := g[3]
		if dark {
			row = g[4]
		}
		n.Text2 = ReadableMix(n.Text2, g[9], MinContrast, row)
		n.Text3 = ReadableMix(n.Text3, g[9], MinContrastLarge, row)
	}

	// Resolve accent colour.
	accColor, isOverride := resolveAccentForTheme(preset, accent, dark, n)
	if opts.EnforceSidebarAccentContrast && isOverride {
		toward := Black
		if dark {
			toward = White
		}
		accColor = ReadableMix(accColor, toward, MinContrastLarge, g[0], g[1])
	}

	k := Tokens{
		G:          g,
		Bg:         g[0],
		Sidebar:    g[1],
		Subtle:     g[1],
		Hover:      g[2],
		Pressed:    g[3],
		Line:       g[3],
		Text:       g[9],
		Text2:      n.Text2,
		Text3:      n.Text3,
		Ink:        g[9],
		InkHover:   n.InkHover,
		InkPressed: n.InkPressed,
		OnInk:      g[0],
	}

	if dark {
		k.ActHover = White.Alpha(0.10)
		k.ActPressed = White.Alpha(0.16)
		k.BadgeFill = White.Alpha(0.06)
		k.Record = MustHex("#ff6b47")
		k.Success = MustHex("#3ccb7f")
		k.Warning = MustHex("#f2a53a")
		k.Danger = k.Record
	} else {
		k.ActHover = Black.Alpha(0.075)
		k.ActPressed = Black.Alpha(0.13)
		k.BadgeFill = Black.Alpha(0.045)
		k.Record = MustHex("#eb5230")
		k.Success = MustHex("#1f9d55")
		k.Warning = MustHex("#c27803")
		k.Danger = k.Record
		if !opts.LightSuccess.IsZero() {
			k.Success = opts.LightSuccess
		}
		if !opts.LightWarning.IsZero() {
			k.Warning = opts.LightWarning
		}
		if !opts.LightDanger.IsZero() {
			k.Danger = opts.LightDanger
		}
	}

	k.Accent = accColor
	k.AccentFill, k.OnAccent = AccentFill(accColor)
	k.AccentHover = k.AccentFill.Mix(Black, 0.12)
	k.AccentPressed = k.AccentFill.Mix(Black, 0.24)
	k.AccentSoft = accColor.Alpha(0.12)
	k.Selected = accColor.Alpha(0.20)
	k.SelectedHover = accColor.Alpha(0.28)

	k.AccentInk = accColor
	if !dark {
		k.AccentInk = accColor.Mix(Black, 0.18)
	}
	toward := Black
	if dark {
		toward = White
	}
	if opts.EnforceSidebarAccentContrast {
		row := k.Pressed
		if dark {
			row = g[4]
		}
		k.AccentInk = ReadableMix(k.AccentInk, k.Text, MinContrast,
			k.Bg, k.Sidebar, k.Hover, row,
			k.AccentSoft.Over(k.Bg), k.AccentSoft.Over(row))
	} else {
		k.AccentInk = ReadableMix(k.AccentInk, toward, MinContrast, k.Bg)
	}

	k.RecordSoft = k.Record.Alpha(0.12)
	k.RecordFill = FillFor(k.Record)
	k.RecordHover = k.RecordFill.Mix(Black, 0.10)
	k.RecordPressed = k.RecordFill.Mix(Black, 0.20)
	k.OnRecord = OnAccent(k.RecordFill)

	return k
}

func resolveAccentForTheme(preset Preset, accent string, dark bool, n Neutrals) (Color, bool) {
	if a, ok := LookupAccent(accent); ok {
		return a.Color(dark), true
	}
	if c, ok := ParseHexOpaque(accent); ok {
		darkBg := DarkGreys[0]
		if dark {
			darkBg = n.G[0]
		}
		lightBg := White
		if !dark {
			lightBg = n.G[0]
		}
		l, d := CustomAccent(c, lightBg, darkBg)
		if dark {
			return d, true
		}
		return l, true
	}
	return preset.Accent(dark), false
}

// Swatch holds the preview colours rendered inside a Settings 4x2 theme
// preview card.
type Swatch struct {
	Bg      Color
	Sidebar Color
	Card    Color
	Thumb   Color
	Line    Color
	Muted   Color
	Text    Color
	Accent  Color
}

// Swatch returns p's preview card colours in light or dark appearance.
func (p Preset) Swatch(dark bool) Swatch {
	n := ThemeNeutrals(p.ID, dark)
	return Swatch{
		Bg:      n.G[0],
		Sidebar: n.G[1],
		Card:    n.G[2],
		Thumb:   n.G[3],
		Line:    n.G[3],
		Muted:   n.G[4],
		Text:    n.G[9],
		Accent:  p.Accent(dark),
	}
}
