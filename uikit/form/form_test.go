package form

import (
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
	"github.com/hehehai/actnowkit/uikit"
)

func TestSettingGroup(t *testing.T) {
	note := ui.NewSignal("Applies to all windows")
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			SettingGroup("appearance", "Appearance", func() {
				SettingRow("size", "Text size", "Reading comfort", func() {
					ui.Button("Change size").OnClick(func() { clicks++ })
				})
				SettingFoot("size-note", func() { Footnote(note) })
			}, nil, func() {
				SettingBlock("more", func() { ui.Text("More options") })
			})
		})
	}, 640, 300)
	defer tt.Close()
	if h, ok := tt.AccessByRole(ui.RoleHeading, "Appearance"); !ok || h.Level != 2 {
		t.Fatalf("section heading: %+v, found %t", h, ok)
	}
	for _, text := range []string{"Text size", "Reading comfort", note.Peek(), "More options"} {
		if !tt.HasExactText(text) {
			t.Errorf("missing %q", text)
		}
	}
	title, _ := tt.Find("Text size")
	button := rectOf(t, tt, "Change size")
	if button.X <= title.X || button.Y+button.H <= title.Y {
		t.Fatalf("control not on the right of its title: %v, %v", button, title)
	}
	note.Set("Applies to this window")
	tt.Frame()
	if !tt.HasExactText(note.Peek()) {
		t.Fatal("footnote did not update")
	}
	if err := tt.Click("Change size"); err != nil || clicks != 1 {
		t.Fatalf("control not active: %v, clicks=%d", err, clicks)
	}
}

func TestThemeGridGeometryAndKeyboard(t *testing.T) {
	selected := ui.NewSignal(theme.IDDefault)
	var previews []ThemePreview
	var changes []string
	name := func(p theme.Preset) string { return "Preset: " + p.EnName }
	windowLight := theme.TokensFor(theme.IDSnow, "blue", false)
	windowDark := theme.TokensFor(theme.IDPine, "green", true)
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(uikit.StyleTheme(&windowLight))
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			ThemeGrid(selected, ThemeGridOptions{
				Texts: Texts{ThemeLabel: "Palettes", ThemeName: name},
				Preview: func(preview ThemePreview) {
					previews = append(previews, preview)
					ui.Button("Preview only").OnClick(func() { t.Error("preview received input") })
				},
				OnChange: func(p theme.Preset) { changes = append(changes, p.ID) },
			})
			ui.Button("Switch window appearance").OnClick(func() { c.SetTheme(uikit.StyleTheme(&windowDark)) })
		})
	}, 640, 420)
	defer tt.Close()
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, "Palettes"); !ok {
		t.Fatal("localized radio group missing")
	}
	if _, ok := tt.AccessNamed("Preview only"); ok {
		t.Fatal("decorative preview is exposed to assistive technology")
	}
	if len(previews) != 8 {
		t.Fatalf("preview builds = %d, want 8", len(previews))
	}
	var bounds [8]ui.Rect
	for i, p := range theme.Presets {
		if previews[i].Preset.ID != p.ID || previews[i].Swatch != p.Swatch(p.Dark) {
			t.Fatalf("preview %d does not show its native swatch", i)
		}
		radio, ok := tt.AccessByRole(ui.RoleRadio, name(p))
		if !ok || !radio.Focusable || radio.Checked != (i == 0) || radio.Bounds.W <= 0 || radio.Bounds.H <= 0 {
			t.Fatalf("radio %d: %+v, found %t", i, radio, ok)
		}
		bounds[i] = radio.Bounds
		if math.Abs(float64(bounds[i].W-bounds[0].W)) > 1 {
			t.Fatalf("unequal card widths: %v and %v", bounds[0], bounds[i])
		}
		if (i < 4 && bounds[i].Y != bounds[0].Y) || (i >= 4 && (bounds[i].Y <= bounds[0].Y || bounds[i].X != bounds[i-4].X)) {
			t.Fatalf("card %d not in 4x2 grid: %v", i, bounds[i])
		}
	}
	first, second := name(theme.Presets[0]), name(theme.Presets[1])
	tt.Key(0, ui.KeyTab)
	if !tt.Focused(first) {
		t.Fatal("Tab did not enter the selected theme")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused(second) {
		t.Fatal("Right did not move to the next theme")
	}
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != theme.IDSnow || len(changes) != 1 || changes[0] != theme.IDSnow {
		t.Fatalf("Enter did not select Snow Blue: %q, changes %v", selected.Peek(), changes)
	}
	click(t, tt, "Switch window appearance")
	if err := tt.Hover(first); err != nil {
		t.Fatal(err)
	}
	if len(previews) != 8 {
		t.Fatalf("selection and window theme changes remounted previews: %d", len(previews))
	}
	for i, p := range theme.Presets {
		// Find by role: the hovered card's tooltip has the same name
		// and Tester's name-only lookup searches overlays first.
		radio, ok := tt.AccessByRole(ui.RoleRadio, name(p))
		if !ok || radio.Bounds != bounds[i] {
			t.Errorf("card %q jittered: %v to %v, found %t", p.ID, bounds[i], radio.Bounds, ok)
		}
	}
}

func rectOf(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("no visible bounds for %q: %v", name, r)
	}
	return r
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
}
