package theme

import (
	"math"
	"slices"
	"testing"
)

func TestColorHexAndOps(t *testing.T) {
	valid := map[string]Color{
		"#fa0":       {0xff, 0xaa, 0x00, 0xff},
		"fa0":        {0xff, 0xaa, 0x00, 0xff},
		"#fa08":      {0xff, 0xaa, 0x00, 0x88},
		"#1A2b3c":    {0x1a, 0x2b, 0x3c, 0xff},
		"1a2b3c":     {0x1a, 0x2b, 0x3c, 0xff},
		"#10203040":  {0x10, 0x20, 0x30, 0x40},
		"  #0d9384 ": {0x0d, 0x93, 0x84, 0xff},
	}
	for in, want := range valid {
		got, err := ParseHex(in)
		if err != nil {
			t.Errorf("ParseHex(%q) unexpected err: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("ParseHex(%q) = %+v, want %+v", in, got, want)
		}
	}

	for _, bad := range []string{"", "#", "#12", "#12345", "#1234567", "#123456789", "#gggggg", "##fff", "-12345"} {
		if _, err := ParseHex(bad); err == nil {
			t.Errorf("ParseHex(%q) expected error", bad)
		}
	}

	if got := MustHex("#0D9384").Hex(); got != "#0d9384" {
		t.Errorf("opaque Hex() = %q, want #0d9384", got)
	}
	if got := MustHex("#10203040").Hex(); got != "#10203040" {
		t.Errorf("translucent Hex() = %q, want #10203040", got)
	}
	if got := MustHex("#10203040").HexRGB(); got != "#102030" {
		t.Errorf("HexRGB() = %q, want #102030", got)
	}

	// Mix endpoints & midpoint.
	if got := Black.Mix(White, 0); got != Black {
		t.Errorf("Mix(0) = %v, want Black", got)
	}
	if got := Black.Mix(White, 1); got != White {
		t.Errorf("Mix(1) = %v, want White", got)
	}
	if got := Black.Mix(White, 0.5); got != RGB(128, 128, 128) {
		t.Errorf("Mix(0.5) = %v, want #808080", got)
	}

	// Alpha and Over.
	halfBlack := Black.Alpha(0.5)
	if halfBlack.A != 128 {
		t.Errorf("Alpha(0.5).A = %d, want 128", halfBlack.A)
	}
	overWhite := halfBlack.Over(White)
	if overWhite.A != 255 {
		t.Errorf("Over opaque base A = %d, want 255", overWhite.A)
	}
	if overWhite.R < 126 || overWhite.R > 128 {
		t.Errorf("halfBlack Over White = %v, expected ~#7f7f7f", overWhite)
	}
	if got := Transparent.Over(Transparent); got != Transparent {
		t.Errorf("Transparent.Over(Transparent) = %v, want Transparent", got)
	}
}

func TestNormalizeHexAndAccent(t *testing.T) {
	cases := map[string]string{
		"#fa0":      "#ffaa00",
		"fa0":       "#ffaa00",
		" #1A2b3c ": "#1a2b3c",
		"0d9384":    "#0d9384",
	}
	for in, want := range cases {
		got, ok := NormalizeHex(in)
		if !ok || got != want {
			t.Errorf("NormalizeHex(%q) = (%q, %v), want (%q, true)", in, got, ok, want)
		}
	}
	for _, bad := range []string{"", "#", "#1234", "#10203040", "#zzzzzz", "blue"} {
		if _, ok := NormalizeHex(bad); ok {
			t.Errorf("NormalizeHex(%q) unexpectedly succeeded", bad)
		}
	}

	// NormalizeAccent handles presets, hex, and falls back to "" on invalid input.
	accentCases := map[string]string{
		"":           "",
		"  ":         "",
		"TEAL":       "teal",
		" indigo ":   "indigo",
		"#F0A":       "#ff00aa",
		"2f6bf0":     "#2f6bf0",
		"#2F6BF0":    "#2f6bf0",
		"unknown":    "",
		"#12345678":  "",
		"not-a-hex!": "",
	}
	for in, want := range accentCases {
		if got := NormalizeAccent(in); got != want {
			t.Errorf("NormalizeAccent(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestOKLabAndMixOKLab(t *testing.T) {
	// Round-trip sRGB -> OKLab -> linear sRGB -> sRGB for primary and mid colours.
	samples := []Color{
		Black, White,
		MustHex("#0d9384"), MustHex("#2563eb"), MustHex("#b03a6a"),
		MustHex("#7c6cff"), MustHex("#f0b849"), MustHex("#ff8a4c"),
		MustHex("#6e6e6e"), MustHex("#1c1c1c"),
	}
	for _, c := range samples {
		L, a, b := RGBToOKLab(c)
		r, g, bl := OKLabToLinearRGB(L, a, b)
		got := RGB(FromLinear(r), FromLinear(g), FromLinear(bl))
		if absDiff(got.R, c.R) > 1 || absDiff(got.G, c.G) > 1 || absDiff(got.B, c.B) > 1 {
			t.Errorf("OKLab round-trip %s -> %s", c, got)
		}
	}

	// Tinted preserves perceptual lightness closely.
	base := MustHex("#6e6e6e")
	baseL := OklabL(base)
	for _, hue := range []float64{28, 75, 168, 218, 262, 292, 358} {
		tc := Tinted(base, hue, 0.022)
		if math.Abs(OklabL(tc)-baseL) > 0.015 {
			t.Errorf("Tinted(%s, hue=%v) shifted OKLab L from %.4f to %.4f", base, hue, baseL, OklabL(tc))
		}
	}

	// MixOKLab endpoints, midpoint, and alpha interpolation.
	c1 := RGBA(0x25, 0x63, 0xeb, 1.0)
	c2 := RGBA(0xff, 0x8a, 0x4c, 0.5)
	if got := MixOKLab(c1, c2, 0); got != c1 {
		t.Errorf("MixOKLab(0) = %v, want %v", got, c1)
	}
	if got := MixOKLab(c1, c2, 1); got != c2 {
		t.Errorf("MixOKLab(1) = %v, want %v", got, c2)
	}
	mid := MixOKLab(c1, c2, 0.5)
	l1, l2 := OklabL(c1), OklabL(c2)
	wantL := (l1 + l2) / 2
	if math.Abs(OklabL(mid)-wantL) > 0.02 {
		t.Errorf("MixOKLab(0.5) lightness = %.4f, want ~%.4f", OklabL(mid), wantL)
	}
	if mid.A < 190 || mid.A > 193 {
		t.Errorf("MixOKLab(0.5) alpha = %d, want ~191", mid.A)
	}
}

func TestWCAGContrastHelpers(t *testing.T) {
	// Verify 0.03928 vs 0.04045 equivalence across all 256 uint8 channel values.
	for v := range 256 {
		x := float64(v) / 255
		old := x / 12.92
		if x > 0.03928 {
			old = math.Pow((x+0.055)/1.055, 2.4)
		}
		if got := ToLinear(uint8(v)); got != old {
			t.Fatalf("ToLinear(%d) = %v, differs from 0.03928 threshold %v", v, got, old)
		}
	}

	if r := Contrast(Black, White); math.Abs(r-21.0) > 1e-6 {
		t.Errorf("Contrast(Black, White) = %v, want 21", r)
	}
	if r := Contrast(White, White); math.Abs(r-1.0) > 1e-6 {
		t.Errorf("Contrast(White, White) = %v, want 1", r)
	}

	// Translucent foreground composites over bg before contrast.
	semi := Black.Alpha(0.5)
	if r := Contrast(semi, White); r <= 3.5 || r >= 4.5 {
		t.Errorf("Contrast(50%% Black, White) = %.2f, expected ~3.95", r)
	}

	// FillFor guarantees white text >= 4.5:1 on any accent.
	for _, hex := range []string{"#0d9384", "#2bb3a3", "#f0b849", "#ff8a4c", "#feff32", "#ffffff"} {
		c := MustHex(hex)
		fill := FillFor(c)
		if got := Contrast(White, fill); got < MinContrast {
			t.Errorf("FillFor(%s) = %s: Contrast(White, fill) = %.2f < %.1f", hex, fill, got, MinContrast)
		}
	}

	// Bright yellow prefers dark text on original colour in AccentFill.
	yellow := MustHex("#f3be58")
	fill, on := AccentFill(yellow)
	if fill != yellow || on != OnAccentDark {
		t.Errorf("AccentFill(#f3be58) = (%s, %s), want (#f3be58, %s)", fill, on, OnAccentDark)
	}
	if got := Contrast(on, fill); got < MinContrast {
		t.Errorf("Contrast(on, fill) = %.2f < 4.5", got)
	}

	// OnAccentMuted always meets 4.5:1 against an AA-compliant fill.
	tealFill := FillFor(MustHex("#0d9384"))
	if muted := OnAccentMuted(tealFill); Contrast(muted, tealFill) < MinContrast {
		t.Errorf("OnAccentMuted(%s) contrast = %.2f < 4.5", tealFill, Contrast(muted, tealFill))
	}
}

func TestPresetsOrderAndLookup(t *testing.T) {
	// Standard 4x2 order: 4 light-first, then 4 dark-first.
	wantIDs := []string{"", "snow", "sakura", "paper", "midnight", "graphite", "pine", "sunset"}
	wantDark := []bool{false, false, false, false, true, true, true, true}
	if len(Presets) != 8 {
		t.Fatalf("len(Presets) = %d, want 8", len(Presets))
	}
	if got := PresetIDs(); !slices.Equal(got, wantIDs) {
		t.Fatalf("PresetIDs() = %v, want %v", got, wantIDs)
	}
	for i, p := range Presets {
		if p.ID != wantIDs[i] || p.Dark != wantDark[i] {
			t.Errorf("Presets[%d] = {%q dark=%v}, want {%q dark=%v}", i, p.ID, p.Dark, wantIDs[i], wantDark[i])
		}
		if p.EnName == "" {
			t.Errorf("Presets[%d] empty EnName", i)
		}
		if p.ID != "" {
			for _, v := range []Variant{p.LightVariant, p.DarkVariant} {
				if _, ok := NormalizeHex(v.Accent); !ok || v.Surface <= 0 || v.Text <= 0 {
					t.Errorf("preset %q invalid variant %+v", p.ID, v)
				}
			}
		}
	}

	// AudioSmith compatibility preset "ocean" is discoverable via LookupPreset/PresetNamed/AllPresets.
	if len(AllPresets) != 9 {
		t.Fatalf("len(AllPresets) = %d, want 9", len(AllPresets))
	}
	if p, ok := LookupPreset(IDOcean); !ok || p.ID != IDOcean || p.Dark {
		t.Errorf("LookupPreset(ocean) = (%+v, %v)", p, ok)
	}
	if IsValidPreset(IDOcean) {
		t.Errorf("IsValidPreset(ocean) should be false (outside standard 4x2 grid)")
	}
	if !IsKnownPreset(IDOcean) {
		t.Errorf("IsKnownPreset(ocean) should be true")
	}
	if NormalizeThemeID(IDOcean) != "" {
		t.Errorf("NormalizeThemeID(ocean) = %q, want empty", NormalizeThemeID(IDOcean))
	}
	if NormalizeKnownThemeID(IDOcean) != IDOcean {
		t.Errorf("NormalizeKnownThemeID(ocean) = %q, want ocean", NormalizeKnownThemeID(IDOcean))
	}
	if PresetNamed("nonexistent").ID != "" {
		t.Errorf("unknown preset should fall back to default")
	}
}

func TestDefaultThemeExactValues(t *testing.T) {
	// Untinted default light & dark tokens must match existing family colours bit-for-bit.
	light := TokensFor("", "", false)
	if light.G != LightGreys {
		t.Fatalf("default light greys mismatch: %v", light.G)
	}
	if light.Bg != MustHex("#ffffff") || light.Sidebar != MustHex("#f7f7f7") || light.Line != MustHex("#ebebeb") {
		t.Errorf("default light surfaces mismatch: bg=%s sidebar=%s line=%s", light.Bg, light.Sidebar, light.Line)
	}
	if light.Text != MustHex("#111111") || light.Text2 != MustHex("#686868") || light.Text3 != MustHex("#8c8c8c") {
		t.Errorf("default light text mismatch: %s %s %s", light.Text, light.Text2, light.Text3)
	}
	if light.Accent != MustHex("#0d9384") || light.AccentInk != MustHex("#0d9384").Mix(Black, 0.18) {
		t.Errorf("default light accent mismatch: accent=%s ink=%s", light.Accent, light.AccentInk)
	}
	if light.Record != MustHex("#eb5230") || light.Success != MustHex("#1f9d55") || light.Warning != MustHex("#c27803") {
		t.Errorf("default light semantics mismatch")
	}

	dark := TokensFor("", "", true)
	if dark.G != DarkGreys {
		t.Fatalf("default dark greys mismatch: %v", dark.G)
	}
	if dark.Bg != MustHex("#151515") || dark.Sidebar != MustHex("#1c1c1c") || dark.Line != MustHex("#2b2b2b") {
		t.Errorf("default dark surfaces mismatch")
	}
	if dark.Text != MustHex("#f2f2f2") || dark.Text2 != MustHex("#a3a3a3") || dark.Text3 != MustHex("#6b6b6b") {
		t.Errorf("default dark text mismatch")
	}
	if dark.Accent != MustHex("#2bb3a3") || dark.AccentInk != MustHex("#2bb3a3") {
		t.Errorf("default dark accent mismatch: accent=%s ink=%s", dark.Accent, dark.AccentInk)
	}
	if dark.Record != MustHex("#ff6b47") || dark.Success != MustHex("#3ccb7f") || dark.Warning != MustHex("#f2a53a") {
		t.Errorf("default dark semantics mismatch")
	}
}

func TestAllPresetsReadabilityAndConsistency(t *testing.T) {
	// Verify all 9 presets (standard 8 + ocean) x 2 appearances = 18 variants.
	seenBgLight := map[Color]string{}
	for _, p := range AllPresets {
		for _, dark := range []bool{false, true} {
			k := TokensFor(p.ID, "", dark)
			sw := p.Swatch(dark)

			// Swatch must mirror Tokens surfaces/accent.
			if sw.Bg != k.Bg || sw.Sidebar != k.Sidebar || sw.Card != k.Hover ||
				sw.Line != k.Line || sw.Text != k.Text || sw.Accent != k.Accent {
				t.Errorf("%q dark=%v swatch mismatch vs tokens", p.ID, dark)
			}

			// Text readability across page, sidebar, and pressed row.
			if c := Contrast(k.Text, k.Bg); c < 10 {
				t.Errorf("%q dark=%v primary text contrast %.2f < 10", p.ID, dark, c)
			}
			if c := Contrast(k.Text2, k.Bg); c < MinContrast {
				t.Errorf("%q dark=%v Text2 on Bg contrast %.2f < 4.5", p.ID, dark, c)
			}
			if c := Contrast(k.Text2, k.Pressed); c < MinContrast {
				t.Errorf("%q dark=%v Text2 on Pressed contrast %.2f < 4.5", p.ID, dark, c)
			}
			if c := Contrast(k.Text3, k.Bg); c < MinContrastLarge {
				t.Errorf("%q dark=%v Text3 on Bg contrast %.2f < 3.0", p.ID, dark, c)
			}
			if c := Contrast(k.Text3, k.Sidebar); c < MinContrastLarge {
				t.Errorf("%q dark=%v Text3 on Sidebar contrast %.2f < 3.0", p.ID, dark, c)
			}
			if c := Contrast(k.Accent, k.Bg); c < MinContrastLarge {
				t.Errorf("%q dark=%v Accent on Bg contrast %.2f < 3.0", p.ID, dark, c)
			}
			if c := Contrast(k.AccentInk, k.Bg); c < MinContrast {
				t.Errorf("%q dark=%v AccentInk on Bg contrast %.2f < 4.5", p.ID, dark, c)
			}
			if c := Contrast(k.OnAccent, k.AccentFill); c < MinContrast {
				t.Errorf("%q dark=%v OnAccent on AccentFill contrast %.2f < 4.5", p.ID, dark, c)
			}
			if c := Contrast(k.OnRecord, k.RecordFill); c < MinContrast {
				t.Errorf("%q dark=%v OnRecord on RecordFill contrast %.2f < 4.5", p.ID, dark, c)
			}

			// Every tinted theme must differ from untinted default greys.
			if p.ID != "" && k.G == DefaultNeutrals(dark).G {
				t.Errorf("%q dark=%v did not tint greys", p.ID, dark)
			}
			if !dark {
				if prev, dup := seenBgLight[k.Bg]; dup {
					t.Errorf("light Bg %s duplicated between %q and %q", k.Bg, prev, p.ID)
				}
				seenBgLight[k.Bg] = p.ID
			}
		}
	}
}

func TestAccentPresetsAndCustomAccentsAcrossAllThemes(t *testing.T) {
	if len(AccentPresets) != 9 {
		t.Fatalf("len(AccentPresets) = %d, want 9", len(AccentPresets))
	}

	// Test all 9 preset accents + extreme custom hex inputs + invalid fallbacks.
	inputs := append(AccentPresetIDs(),
		"#000000", "#ffffff", "#888888", "#feff32", "#370d38", "#31f8b0", "#c60b00", "#fa0", "102030",
	)

	inboxlyOpts := Options{
		LightText2:                   MustHex("#6a6a6a"),
		LightText3:                   MustHex("#808080"),
		DarkText3:                    MustHex("#7a7a7a"),
		LightSuccess:                 MustHex("#188a4a"),
		LightWarning:                 MustHex("#b06d00"),
		LightDanger:                  MustHex("#c2361a"),
		EnforceRowTextContrast:       true,
		EnforceSidebarAccentContrast: true,
	}

	for _, p := range AllPresets {
		for _, dark := range []bool{false, true} {
			base := TokensFor(p.ID, "", dark)
			for _, acc := range inputs {
				k := TokensFor(p.ID, acc, dark)
				// Accent override must never alter neutral greys or semantics.
				if k.G != base.G || k.Record != base.Record || k.Success != base.Success || k.Warning != base.Warning {
					t.Fatalf("%q dark=%v accent=%q mutated neutrals/semantics", p.ID, dark, acc)
				}
				if c := Contrast(k.Accent, k.Bg); c < MinContrastLarge {
					t.Errorf("%q dark=%v accent=%q: Accent on Bg = %.2f < 3.0", p.ID, dark, acc, c)
				}
				if c := Contrast(k.AccentInk, k.Bg); c < MinContrast {
					t.Errorf("%q dark=%v accent=%q: AccentInk on Bg = %.2f < 4.5", p.ID, dark, acc, c)
				}
				if c := Contrast(k.OnAccent, k.AccentFill); c < MinContrast {
					t.Errorf("%q dark=%v accent=%q: OnAccent on AccentFill = %.2f < 4.5", p.ID, dark, acc, c)
				}

				// Inboxly strict multi-surface profile.
				ki := TokensForWithOptions(p.ID, acc, dark, inboxlyOpts)
				row := ki.Pressed
				if dark {
					row = ki.G[4]
				}
				for _, bg := range []Color{ki.Bg, ki.Sidebar} {
					if c := Contrast(ki.Accent, bg); c < MinContrastLarge {
						t.Errorf("strict %q dark=%v accent=%q: Accent contrast %.2f < 3.0", p.ID, dark, acc, c)
					}
				}
				for _, bg := range []Color{ki.Bg, ki.Sidebar, ki.Hover, row, ki.AccentSoft.Over(ki.Bg), ki.AccentSoft.Over(row)} {
					if c := Contrast(ki.AccentInk, bg); c < MinContrast {
						t.Errorf("strict %q dark=%v accent=%q: AccentInk contrast %.2f < 4.5", p.ID, dark, acc, c)
					}
				}
				if c := Contrast(ki.Text2, row); c < MinContrast {
					t.Errorf("strict %q dark=%v: Text2 on row %.2f < 4.5", p.ID, dark, c)
				}
				if c := Contrast(ki.Text3, row); c < MinContrastLarge {
					t.Errorf("strict %q dark=%v: Text3 on row %.2f < 3.0", p.ID, dark, c)
				}
			}

			// Invalid accent falls back cleanly to theme's own accent.
			if got := TokensFor(p.ID, "not-a-valid-accent", dark); got != base {
				t.Errorf("%q dark=%v invalid accent did not fall back to theme default", p.ID, dark)
			}
		}
	}
}

func TestDesignTokenScales(t *testing.T) {
	if !(FsMicro < FsCaption && FsCaption < FsBody && FsBody < FsSection && FsSection <= FsTitle) {
		t.Errorf("type scale not monotonic")
	}
	if !(Sp1 < Sp2 && Sp2 < Sp3 && Sp3 < Sp4 && Sp4 < Sp5 && Sp5 < Sp6 && Sp6 < Sp8) {
		t.Errorf("spacing scale not monotonic")
	}
	if Inner(14, 4) != 10 || Inner(6, 4) != 4 {
		t.Errorf("Inner radius unexpected: %v, %v", Inner(14, 4), Inner(6, 4))
	}
}

func absDiff(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}
