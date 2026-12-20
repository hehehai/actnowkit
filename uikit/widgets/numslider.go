package widgets

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
	"github.com/hehehai/actnowkit/uikit"
)

// NumSpec describes the value units, display and callbacks of a NumSlider.
// Min and Max must be finite and ordered.
type NumSpec struct {
	Key   string
	Label string // accessibility label for the slider
	Min   float64
	Max   float64
	Step  float64 // slider step in value units; nonpositive means continuous
	// Lo and Hi bound typed values and field arrow keys. When both are zero,
	// Min and Max apply. They may extend beyond the slider's usual range.
	Lo, Hi float64
	Unit   string
	// UnitWidth reserves this many unscaled DIPs for the unit, to align rows.
	// Zero lets the unit take its natural width.
	UnitWidth float32
	// Scale is the display multiplier; nonpositive or non-finite means 1.
	Scale    float64
	Disabled bool
	OnChange func(float64) // user changes only
	Texts    Texts
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func (s NumSpec) scale() float64 {
	if s.Scale <= 0 || !finite(s.Scale) {
		return 1
	}
	return s.Scale
}

func (s NumSpec) bounds() (float64, float64) {
	if s.Lo == 0 && s.Hi == 0 {
		return s.Min, s.Max
	}
	return s.Lo, s.Hi
}

func (s NumSpec) decimals() int {
	st := s.Step * s.scale()
	if st <= 0 || !finite(st) {
		return 2
	}
	// Ignore floating point artifacts such as .07 × 100 = 7.000000000000001.
	for places, p := 0, 1.0; places < 3; places, p = places+1, p*10 {
		v := st * p
		if n := math.Round(v); n >= 1 && math.Abs(n-v) <= 1e-9 {
			return places
		}
	}
	return 3
}

// Format returns v in display units, without the unit suffix.
func (s NumSpec) Format(v float64) string {
	return strconv.FormatFloat(v*s.scale(), 'f', s.decimals(), 64)
}

// Parse reads a decimal value, optionally followed by Unit, into stored value
// units and clamps it to the field's range. A comma may be the decimal mark.
// Malformed, non-finite or unrepresentable values return false.
func (s NumSpec) Parse(text string) (float64, bool) {
	text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(text), s.Unit))
	text = strings.NewReplacer(",", ".", "\uFF0C", ".").Replace(text)
	f, err := strconv.ParseFloat(text, 64)
	lo, hi := s.bounds()
	if err != nil || !finite(f) || !finite(lo) || !finite(hi) || lo > hi {
		return 0, false
	}
	scale := s.scale()
	value := max(lo, min(f/scale, hi))
	p := math.Pow10(s.decimals())
	if display := value * scale * p; finite(display) {
		value = max(lo, min(math.Round(display)/p/scale, hi))
	}
	return value, finite(value)
}

// NumSlider mounts a slider, an editable value and an optional unit. While
// the field has focus, edits are not overwritten by external signal changes;
// losing focus restores a canonical display of the current value.
func NumSlider(value *ui.Signal[float64], s NumSpec) ui.Element {
	t := uikit.Theme(ui.Current())
	row := ui.Row().Key(s.Key).Style(style.Gap(uikit.Px(t, 6)), style.Align(style.Center), style.Grow(1), style.MinWidth(0))
	if value == nil || !finite(s.Min) || !finite(s.Max) || s.Min > s.Max {
		return row
	}
	lo, hi := s.bounds()
	set := func(v float64) {
		if s.Disabled || !finite(v) || !finite(lo) || !finite(hi) || lo > hi {
			return
		}
		v = max(lo, min(v, hi))
		if v != value.Peek() {
			value.Set(v)
			if s.OnChange != nil {
				s.OnChange(v)
			}
		}
	}
	text := ui.NewSignal(s.Format(value.Peek()))
	focused := ui.NewSignal(false)
	ui.Watch(func() string {
		if focused.Get() {
			return text.Peek()
		}
		return s.Format(value.Get())
	}, func(v, _ string) { syncValue(text, v) })
	return row.Children(func() {
		var slider ui.Element
		step := s.Step
		if step > 0 && finite(step) {
			slider = ui.StepSlider(value, s.Min, s.Max, step)
		} else {
			slider = ui.Slider(value, s.Min, s.Max)
			step = (s.Max - s.Min) / 20 // match the native slider's arrow-key step
		}
		slider.Key("slider").Label(s.Label).Disabled(s.Disabled).Style(style.Grow(1), style.MinWidth(uikit.Px(t, 64)))
		if s.OnChange != nil {
			slider.OnChange(func() { s.OnChange(value.Peek()) })
		}
		ui.TextInput(text).Key("field").Label(s.Texts.numberValueLabel(s.Label)).Disabled(s.Disabled).Style(
			style.Width(uikit.Px(t, 60)), style.NoShrink(true), style.TextAlign(style.End),
			style.Padding(uikit.Px(t, theme.Sp1), uikit.Px(t, 6)),
		).OnFocus(func(in bool) {
			syncValue(focused, in)
			if !in {
				syncValue(text, s.Format(value.Peek()))
			}
		}).OnChange(func() {
			if v, ok := s.Parse(text.Peek()); ok {
				set(v)
			}
		}).OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || (ev.Key != ui.KeyUp && ev.Key != ui.KeyDown) {
				return false
			}
			if ev.Key == ui.KeyUp {
				set(value.Peek() + step)
			} else {
				set(value.Peek() - step)
			}
			syncValue(text, s.Format(value.Peek()))
			return true
		})
		if s.Unit != "" || s.UnitWidth > 0 {
			unit := ui.Text(s.Unit).Style(style.NoShrink(true), style.SingleLine(true),
				style.FontSize(uikit.Px(t, theme.FsCaption)), style.TextColor(style.Palette.TextMuted))
			if s.UnitWidth > 0 {
				unit.Style(style.Width(uikit.Px(t, s.UnitWidth)))
			}
		}
	})
}
