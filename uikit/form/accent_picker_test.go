package form

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
)

func TestAccentPickerRetainsCustomOnPresetAndReset(t *testing.T) {
	state := ui.NewSignal(AccentValue{CustomAccent: "#123456"})
	var changes []AccentValue
	tt := ui.NewTester(func() {
		AccentPicker(state, AccentPickerOptions{
			Texts: Texts{
				AccentLabel: "Tint", ResetAccent: "Default tint", HexColor: "Enter RGB hex",
				AccentName: func(p theme.AccentPreset) string { return "Preset: " + p.EnName },
				CustomAccent: func(h string) string {
					if h == "" {
						return "Edit tint"
					}
					return "Edit tint " + h
				},
			},
			OnChange: func(v AccentValue) {
				if state.Peek() != v {
					t.Errorf("callback called before updating the signal: %+v", v)
				}
				changes = append(changes, v)
			},
		})
	}, 640, 380)
	defer tt.Close()
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Tint"); !ok {
		t.Fatal("localized group missing")
	}
	for _, p := range theme.AccentPresets {
		if el, ok := tt.AccessByRole(ui.RoleButton, "Preset: "+p.EnName); !ok || !el.Focusable {
			t.Errorf("missing focusable preset %s", p.ID)
		}
	}
	assertValue := func(want AccentValue, events int) {
		t.Helper()
		if state.Peek() != want || len(changes) != events {
			t.Fatalf("accent = %+v, changes = %+v; want %+v, %d events", state.Peek(), changes, want, events)
		}
	}
	click(t, tt, "Preset: Blue")
	assertValue(AccentValue{Accent: "blue", CustomAccent: "#123456"}, 1)
	click(t, tt, "Edit tint #123456")
	assertValue(AccentValue{Accent: "blue", CustomAccent: "#123456"}, 1)
	const label = "Enter RGB hex"
	if field, ok := tt.AccessByRole(ui.RoleTextField, label); !ok || field.Value != "#123456" {
		t.Fatalf("custom editor did not open to saved tint: %+v, found %t", field, ok)
	}
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(ui.Shift, ui.KeyEnd)
	tt.Type("#abc")
	assertValue(AccentValue{Accent: "blue", CustomAccent: "#123456"}, 1)
	tt.Key(0, ui.KeyEnter)
	assertValue(AccentValue{Accent: "#aabbcc", CustomAccent: "#aabbcc"}, 2)
	tt.Key(0, ui.KeyEscape)
	click(t, tt, "Default tint")
	assertValue(AccentValue{CustomAccent: "#aabbcc"}, 3)
	click(t, tt, "Default tint")
	assertValue(AccentValue{CustomAccent: "#aabbcc"}, 3)
	click(t, tt, "Edit tint #aabbcc")
	if field, ok := tt.AccessByRole(ui.RoleTextField, label); !ok || field.Value != "#aabbcc" {
		t.Fatalf("reset lost custom hex: %+v, found %t", field, ok)
	}
	assertValue(AccentValue{CustomAccent: "#aabbcc"}, 3)
}

func TestAccentColorMath(t *testing.T) {
	for _, hex := range []string{"#000000", "#ffffff", "#999999", "#d33700", "#00b091", "#2060e0", "#cf27ca"} {
		c := theme.MustHex(hex)
		if got := hsvOf(c).color(); got != c {
			t.Errorf("round trip %s = %s", hex, got)
		}
	}
	v := AccentValue{Accent: "#DEF"}.choose("pink")
	if v != (AccentValue{Accent: "pink", CustomAccent: "#ddeeff"}) {
		t.Errorf("preset change lost legacy custom accent: %+v", v)
	}
}
