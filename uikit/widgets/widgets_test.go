package widgets

import (
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestNumSpec(t *testing.T) {
	s := NumSpec{Min: 0, Max: 1, Step: .07, Hi: 2, Scale: 100, Unit: "%"}
	if got := s.Format(.07); got != "7" {
		t.Errorf("Format(.07) = %q, want 7", got)
	}
	for input, want := range map[string]float64{" 153% ": 1.53, "250 %": 2, "-1": 0, "5,2": .05, "5\uFF0C8": .06} {
		if got, ok := s.Parse(input); !ok || math.Abs(got-want) > 1e-9 {
			t.Errorf("Parse(%q) = %v, %v, want %v, true", input, got, ok, want)
		}
	}
	for _, input := range []string{"", "NaN", "+Inf", "1..2", "4px"} {
		if _, ok := s.Parse(input); ok {
			t.Errorf("Parse(%q) accepted invalid input", input)
		}
	}
	bounded := NumSpec{Min: 0.3, Max: 2, Step: 1}
	if got, ok := bounded.Parse("0.2"); got != 0.3 || !ok {
		t.Errorf("rounding must not cross bounds: %v, %v", got, ok)
	}
}

func TestFormat(t *testing.T) {
	if HumanBytes(12_400_000) != "12.4 MB" || HumanBytes(-42) != "0 B" {
		t.Error("unexpected bytes format")
	}
	if ClockDuration(3599.5) != "1:00:00" || ClockAt(3599.5) != "59:59" || FormatDuration(3900) != "1 h 05 min" {
		t.Error("unexpected duration format")
	}
	if ClockAt(math.NaN()) != "0:00" || TruncMiddle("αβγδεζ", 4) != "αβ…ζ" || TruncMiddle("abc", 0) != "" {
		t.Error("unexpected formatting of edge cases")
	}
	now := time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)
	at := now.Add(-2 * time.Hour)
	if got := TimeAgoAt(at, now); got != "2 hours ago" {
		t.Errorf("TimeAgoAt = %q", got)
	}
	loc := FormatTexts{
		Format: func(string, ...any) string { return "format" },
		Plural: func(n int, singular, plural string, args ...any) string {
			if n != 2 || singular != "%d hour ago" || plural != "%d hours ago" || len(args) != 1 || args[0] != 2 {
				t.Errorf("unexpected plural arguments: %d %s %s %v", n, singular, plural, args)
			}
			return "plural"
		},
		DateTime: func(time.Time) string { return "date" },
	}
	if TimeAgoAt(at, now, loc) != "plural" || TimeAgoAt(at, now.AddDate(0, 0, 1), loc) != "date" || OrDash("", loc) != "format" {
		t.Error("formatters did not use localized text")
	}
}

func TestShortPath(t *testing.T) {
	home := filepath.Join(t.TempDir(), "home")
	match := filepath.Join(home, "..valid")
	other := filepath.Join(home+"other", "file")
	for path, want := range map[string]string{home: "~", match: "~" + string(filepath.Separator) + "..valid", other: other, "file": "file"} {
		if got := shortPath(path, home); got != want {
			t.Errorf("shortPath(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestScrimProgress(t *testing.T) {
	light := ScrimOf(nil, ScrimLight)
	deep := ScrimOf(nil, ScrimDialog)
	dark := ScrimOf(&ui.Theme{Dark: true}, ScrimDialog)
	if !(light.Dim < deep.Dim && deep.Dim < dark.Dim && dark.Dim < dark.SolidDim) {
		t.Fatalf("unexpected scrim strengths: %#v %#v %#v", light, deep, dark)
	}
	if got := ScrimMaterialAt(nil, ScrimDialog, 0.5).(ScrimLook); got.Blur != 6 || got.Dim != deep.Dim*.75 {
		t.Errorf("unexpected midpoint: %#v", got)
	}
	if ScrimMaterialAt(nil, ScrimDialog, 0) != (ScrimLook{}) || ScrimMaterialAt(nil, ScrimKind(42), 1) != deep {
		t.Error("scrim progress/kind fallback failed")
	}
}

func TestAlertDialog(t *testing.T) {
	open := ui.NewSignal(false)
	picked := ""
	tt := ui.NewTester(func() {
		ui.Button("Open").OnClick(func() { open.Set(true) })
		AlertDialog(open, "Confirm action", "This cannot be undone.",
			ui.AlertButton{Label: "Cancel", OnClick: func() { picked = "cancel" }},
			ui.AlertButton{Label: "Remove", Destructive: true, OnClick: func() { picked = "remove" }},
		)
	}, 460, 320)
	defer tt.Close()
	click(t, tt, "Open")
	if !open.Peek() || !tt.Focused("Cancel") || !tt.HasText("Confirm action") {
		t.Fatalf("alert did not open with safe default: %v", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: 5, Y: 5})
	if !open.Peek() || picked != "" {
		t.Fatal("outside click dismissed or chose an action")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || picked != "" {
		t.Fatal("Escape did not dismiss without choosing")
	}
	click(t, tt, "Open")
	tt.Key(0, ui.KeyEnter)
	if open.Peek() || picked != "cancel" {
		t.Fatalf("Enter picked %q, want cancel", picked)
	}
}

func TestIconSelectSearch(t *testing.T) {
	value := ui.NewSignal("one")
	chosen := ""
	tt := ui.NewTester(func() {
		IconSelect{
			Label: "Mode", SearchFrom: 1, OnChange: func(id string) { chosen = id },
			Options: []IconOption{{ID: "one", Label: "First"}, {ID: "two", Label: "Second", Detail: "Beta"}},
			Texts:   Texts{Search: "Filter modes"},
		}.View(value)
	}, 480, 320)
	defer tt.Close()
	click(t, tt, "Mode")
	if !tt.Focused("Filter modes") {
		t.Fatal("search field is not focused")
	}
	tt.Type("beta")
	if !tt.HasText("Second") {
		t.Fatalf("filter did not match the option's detail: %v", tt.Texts())
	}
	click(t, tt, "Second")
	if value.Peek() != "two" || chosen != "two" {
		t.Fatalf("select value/callback = %q/%q", value.Peek(), chosen)
	}
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}
