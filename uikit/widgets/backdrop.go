package widgets

import (
	"math"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrimKind selects the strength of a modal backdrop.
type ScrimKind int

const (
	ScrimLight  ScrimKind = iota // command palettes and similar lightweight overlays
	ScrimDialog                  // modal dialogs, sheets and alerts
)

// ScrimLook describes a blurred, dimmed backdrop and implements ui.Material.
type ScrimLook struct {
	Blur     float32 // Gaussian blur radius in DIPs
	Dim      float32 // black veil opacity, from 0 to 1
	SolidDim float32 // black veil opacity with Reduce Transparency enabled
}

// ScrimOf resolves the backdrop appearance. An unknown kind uses ScrimDialog.
func ScrimOf(t *ui.Theme, kind ScrimKind) ScrimLook {
	dark := t != nil && t.Dark
	if kind == ScrimLight {
		if dark {
			return ScrimLook{Blur: 5, Dim: 0.36, SolidDim: 0.48}
		}
		return ScrimLook{Blur: 5, Dim: 0.24, SolidDim: 0.34}
	}
	if dark {
		return ScrimLook{Blur: 8, Dim: 0.54, SolidDim: 0.70}
	}
	return ScrimLook{Blur: 8, Dim: 0.38, SolidDim: 0.52}
}

// PaintMaterial paints the dim veil and, unless Reduce Transparency is
// enabled, blurs the content behind it.
func (l ScrimLook) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if p.Preferences().ReduceTransparency {
		if l.SolidDim > 0 {
			p.FillRadii(box, radii, style.RGBA(0, 0, 0, l.SolidDim))
		}
		return
	}
	if l.Blur >= 0.25 {
		glass.Blur{Radius: l.Blur}.PaintMaterial(p, box, radii)
	}
	if l.Dim > 0 {
		p.FillRadii(box, radii, style.RGBA(0, 0, 0, l.Dim))
	}
}

// ScrimMaterialAt returns a backdrop material faded in at progress in [0, 1].
// The values are eased out; nonpositive and NaN progress display no scrim.
func ScrimMaterialAt(t *ui.Theme, kind ScrimKind, progress float32) ui.Material {
	if progress <= 0 || math.IsNaN(float64(progress)) {
		return ScrimLook{}
	}
	l := ScrimOf(t, kind)
	if progress < 1 {
		f := 1 - (1-progress)*(1-progress)
		l.Blur *= f
		l.Dim *= f
		l.SolidDim *= f
	}
	return l
}

// Backdrop gives el a themed scrim without changing its layout or input
// behavior. Use it on the backdrop of a full-window overlay or dialog.
func Backdrop(el ui.Element, kind ScrimKind) ui.Element {
	c := ui.Current()
	return el.MaterialFunc(func() ui.Material { return ScrimOf(c.Theme(), kind) })
}

// DialogOverlay builds a MyGo modal dialog with a shared backdrop. Escape
// and outside presses dismiss the dialog as in ui.DialogBase.
func DialogOverlay(open *ui.Signal[bool], kind ScrimKind, view func(backdrop, panel ui.Element)) {
	if open == nil || view == nil {
		return
	}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		Backdrop(backdrop, kind)
		view(backdrop, panel)
	})
}
