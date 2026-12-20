package feedbackui

// The layers over the window: the preview of an attachment (an image
// enlarged, the video played) and "What is sent".

import (
	"encoding/json"
	"path/filepath"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/family"
)

// sheet is "What is sent": the diagnostics, or the error report.
type sheet struct {
	open        bool
	title, sub  string
	text        string
	loading     bool
	copied      bool
	diagnostics bool
}

func (w *Window) openDiagnosticsSheet() {
	if w.m == nil {
		return
	}
	if w.opt.BeforeCollect != nil {
		w.opt.BeforeCollect()
	}
	w.sheet = sheet{open: true, title: w.tx(w.texts.WhatIsSent), sub: w.tx(w.texts.WhatIsSentDiag), loading: true, diagnostics: true}
	w.invalidate()
	m, email := w.m, w.f.Email
	w.async(func() {
		text := m.Diagnostics(email).Preview()
		w.post(func() {
			if w.sheet.open && w.sheet.diagnostics {
				w.sheet.text, w.sheet.loading = text, false
			}
		})
	})
}

func (w *Window) openReportSheet() {
	r := w.f.Report
	if r == nil {
		return
	}
	data, _ := json.MarshalIndent(r, "", "  ")
	w.sheet = sheet{open: true, title: w.tx(w.texts.WhatIsSent), sub: w.tx(w.texts.WhatIsSentReport), text: string(data)}
	w.invalidate()
}

// overlayText binds a translated string even when a custom translator changes
// without changing Lang. Only the text (or a custom button's label) follows it.
func (w *Window) overlayText(text family.Text) func() string {
	return ui.NewMemo(func() string {
		w.rev.Get()
		return w.tx(text)
	}).Get
}

func overlayMuted(f *frame, label func() string) ui.Element {
	return ui.Text(label).Style(s.FontSize(f.fs-1.5), s.TextColor(func() s.Color { return f.pal().TextMuted }))
}

func (w *Window) sheetLayer(f *frame) {
	winSize := ui.Current().Size()
	ui.Watch(w.sheetOpenSig.Get, func(open, _ bool) {
		if !open && w.sheet.open {
			w.sheet = sheet{}
		}
	})
	ui.DialogBase(w.sheetOpenSig, func(backdrop, panel ui.Element) {
		state := ui.NewMemo(func() sheet {
			w.rev.Get()
			return w.sheet
		})
		title := func() string { return state.Get().title }
		loading := func() bool { return state.Get().loading }
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.45)))
		panel.Key("fb-sheet").Style(
			s.Width(func() s.Length { return s.Px(min(winSize.Get().Width-40, 520)) }),
			s.MaxHeight(func() s.Length { return s.Px(winSize.Get().Height - 40) }),
			s.Background(func() s.Color { return f.pal().Background }),
			s.Radius(12),
			s.BorderWidth(1),
			s.BorderColor(func() s.Color { return f.pal().Border }),
			s.Shadow(s.BoxShadow{Y: 12, Blur: 40, Color: s.RGBA(0, 0, 0, 0.35)}),
			s.Padding(16, padX),
			s.Gap(12),
		).Label(title)
		ui.Column().Style(s.Gap(2), s.NoShrink(true)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(15), s.FontWeight(600),
				s.TextColor(func() s.Color { return f.pal().Text }),
			).Role(ui.RoleHeading)
			overlayMuted(f, func() string { return state.Get().sub })
		})
		ui.ScrollView().Key("fb-sheet-scroll").Style(
			s.Grow(1), s.MinHeight(80),
			s.Background(func() s.Color { return f.pal().Raised }),
			s.BorderWidth(1),
			s.BorderColor(func() s.Color { return f.pal().Border }),
			s.Radius(f.r+1),
		).Children(func() {
			ui.Show(loading, func() {
				ui.Row().Style(s.Padding(10), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Spinner().Style(s.Width(14), s.Height(14))
					overlayMuted(f, w.overlayText(w.texts.Loading))
				})
			}, func() {
				ui.Text(func() string { return state.Get().text }).Style(
					s.Font(f.th.mono()), s.FontSize(11),
					s.TextColor(func() s.Color { return f.pal().Text }),
					s.Padding(10),
				).Selectable()
			})
		})
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			ui.Show(func() bool { return state.Get().copied }, func() {
				overlayMuted(f, w.overlayText(w.texts.Copied))
			})
			ui.Box().Style(s.Grow(1))
			// Custom theme button constructors take a plain string. Remount
			// only that button if its translated label actually changes.
			ui.DynamicOn(w.overlayText(w.texts.Copy), func(label string) {
				f.button("fb-sheet-copy", label).Disabled(loading).OnClick(func() {
					ui.Current().WriteClipboard(w.sheet.text)
					w.sheet.copied = true
					w.invalidate()
				})
			})
			ui.DynamicOn(w.overlayText(w.texts.Done), func(label string) {
				f.primary("fb-sheet-done", label, nil).OnClick(func() {
					w.sheet = sheet{}
					w.invalidate()
				})
			})
		})
	})
}

type viewerMedia struct {
	path  string
	video bool
}

type viewerSelection struct {
	viewerMedia
	index, count, images int
}

// viewerSelection reads the selected file and the metadata the chrome uses.
// It avoids copying the attachment list on each invalidation.
func (w *Window) viewerSelection() viewerSelection {
	w.rev.Get()
	i := w.viewerSig.Get()
	images := len(w.f.Images)
	count := images
	if w.f.Video != "" {
		count++
	}
	sel := viewerSelection{index: i, count: count, images: images}
	switch {
	case i >= 0 && i < images:
		sel.path = w.f.Images[i]
	case i == images && i < count:
		sel.viewerMedia = viewerMedia{path: w.f.Video, video: true}
	}
	return sel
}

// viewerLayer previews the attachment w.viewer: an image fitted to the
// window, or the video in a web view; ‹ › go through them.
func (w *Window) viewerLayer(f *frame) {
	winSize := ui.Current().Size()
	picW := func() s.Length { return s.Px(min(winSize.Get().Width-120, 760)) }
	picH := func() s.Length { return s.Px(min(winSize.Get().Height-140, 475)) }
	ui.Watch(w.viewerOpenSig.Get, func(open, _ bool) {
		if !open && w.viewer >= 0 {
			w.viewer = -1
			if w.viewerSig.Peek() != -1 {
				w.viewerSig.Set(-1)
			}
			w.video.stop()
		}
	})
	ui.DialogBase(w.viewerOpenSig, func(backdrop, panel ui.Element) {
		sel := ui.NewMemo(w.viewerSelection)
		media := ui.NewMemo(func() viewerMedia { return sel.Get().viewerMedia })
		ui.Watch(media.Get, func(m, _ viewerMedia) {
			if !m.video {
				w.video.stop()
			}
			if m.path != "" {
				w.picture(m.path, thumbPx) // caption size; request outside the reader
			}
		})
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.78)))
		panel.Key("fb-viewer").Style(
			s.Background(s.Transparent),
			s.Align(s.Center),
			s.Gap(10),
		).Label(func() string {
			if path := media.Get().path; path != "" {
				return filepath.Base(path)
			}
			return ""
		})
		// ← and → go through the attachments while the preview shows.
		ui.Shortcut(0, ui.KeyLeft, func() { w.moveViewer(-1) })
		ui.Shortcut(0, ui.KeyRight, func() { w.moveViewer(1) })
		ui.Show(func() bool { return media.Get().path != "" }, func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(14)).Children(func() {
				w.navButton("fb-prev", -1, sel.Get)
				ui.DynamicOn(media.Get, func(m viewerMedia) {
					if m.video {
						w.videoBox(m.path, picW, picH)
					} else {
						w.imageBox(m.path, picW, picH)
					}
				})
				w.navButton("fb-next", 1, sel.Get)
			})
			w.viewerBar(sel, media)
		})
	})
}

func (w *Window) moveViewer(dir int) {
	next := w.viewer + dir
	if w.viewer >= 0 && next >= 0 && next < len(w.files()) {
		w.viewer = next
		w.invalidate()
	}
}

func (w *Window) viewerBar(sel *ui.Memo[viewerSelection], media *ui.Memo[viewerMedia]) {
	white := s.Hex("#ffffff")
	removeDisabled := ui.NewMemo(func() bool {
		w.rev.Get()
		return w.busy() || w.failed()
	})
	ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Text(func() string {
			w.rev.Get() // the cached thumbnail's size and translation are form-owned
			p := sel.Get()
			if p.path == "" {
				return ""
			}
			var size int64
			if t := w.thumbs[p.path]; t != nil {
				size = t.size
			}
			name := filepath.Base(p.path)
			if p.video {
				return w.tx(w.texts.VideoOf, "name", name, "size", humanBytes(size))
			}
			return w.tx(w.texts.ImageOf, "n", strconv.Itoa(p.index+1), "count", strconv.Itoa(p.images), "name", name, "size", humanBytes(size))
		}).Style(s.FontSize(12.5), s.TextColor(s.Hex("#eeeeee")))
		ui.Show(func() bool { return media.Get().video }, func() {
			barButton("fb-open-with", w.overlayText(w.texts.OpenWith)).OnClick(func() {
				if p := media.Peek(); p.video {
					w.openFile(p.path)
				}
			})
		})
		barButton("fb-viewer-remove", w.overlayText(w.texts.Remove)).Disabled(removeDisabled).OnClick(func() {
			w.removeFile(sel.Peek().index)
			if len(w.files()) == 0 {
				w.viewer = -1
				w.video.stop()
				w.invalidate()
			}
		})
		x := ui.ButtonBase().Key("fb-viewer-close").Style(s.Padding(5, 10), s.Radius(7), s.Background(s.RGBA(255, 255, 255, 0.14))).Label(w.overlayText(w.texts.Close))
		x.Children(func() { cross(12, 1.5, fixedColor(white)) })
		x.OnClick(func() {
			w.viewer = -1
			w.video.stop()
			w.invalidate()
		})
	})
}

func barButton(key string, label func() string) ui.Element {
	b := ui.ButtonBase().Key(key).Style(s.Padding(5, 10), s.Radius(7), s.Background(s.RGBA(255, 255, 255, 0.14))).Label(label)
	b.Children(func() { ui.Text(label).Style(s.FontSize(12.5), s.TextColor(s.Hex("#eeeeee")), s.NoWrap(true)) })
	return b
}

func (w *Window) navButton(key string, dir int, selection func() viewerSelection) {
	label := w.texts.Next
	if dir < 0 {
		label = w.texts.Previous
	}
	disabled := func() bool {
		p := selection()
		return p.index+dir < 0 || p.index+dir >= p.count
	}
	b := ui.ButtonBase().Key(key).Style(
		s.Width(36), s.Height(36), s.Radius(18), s.Background(s.RGBA(255, 255, 255, 0.16)), s.NoShrink(true),
		s.When(disabled, s.Opacity(0.3)),
		s.Invisible(func() bool { return selection().count <= 1 }),
	).Label(w.overlayText(label)).Disabled(disabled)
	b.Children(func() { chevron(18, 2, float32(dir), fixedColor(s.Hex("#ffffff"))) })
	b.OnClick(func() { w.moveViewer(dir) })
}

// previewBitmap follows only the selected preview's decoded bitmap.
func (w *Window) previewBitmap(t *thumb) *ui.Memo[*ui.Bitmap] {
	return ui.NewMemo(func() *ui.Bitmap {
		w.rev.Get()
		return t.bmp
	})
}

func (w *Window) imageBox(path string, bw, bh func() s.Length) {
	t := w.picture(path, fullPx)
	bitmap := w.previewBitmap(t)
	white := s.Hex("#ffffff")
	ui.Box().Key("fb-pic").Style(s.Width(bw), s.Height(bh), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Show(func() bool { return bitmap.Get() != nil }, func() {
			ui.Image(func() ui.ImageSource { return previewSource(bitmap.Get()) }).Fit(ui.Contain).Style(s.Width(bw), s.Height(bh), s.Radius(10))
		}, func() {
			ui.Show(func() bool { w.rev.Get(); return t.loading }, func() {
				ui.Spinner().Style(s.Width(20), s.Height(20), s.TextColor(white))
			}, func() {
				ui.Text(filepath.Base(path)).Style(s.TextColor(white))
			})
		})
	})
}

func previewSource(bmp *ui.Bitmap) ui.ImageSource {
	if bmp == nil {
		return nil
	}
	return bmp
}

// videoBox plays the video in the window's web view; without one (a
// test, or WebKit refused) its first frame and Open in QuickTime Player.
func (w *Window) videoBox(path string, bw, bh func() s.Length) {
	win := w.NativeWindow()
	if win != nil {
		w.video.load(win, path)
	}
	if w.video.wv != nil && w.video.path == path {
		ui.WebView(w.video.wv).Key("fb-video").Style(s.Width(bw), s.Height(bh), s.Radius(10))
		return
	}
	bitmap := w.previewBitmap(w.picture(path, fullPx))
	ui.Box().Key("fb-video").Style(s.Width(bw), s.Height(bh), s.Radius(10), s.Background(s.Hex("#000000")), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Show(func() bool { return bitmap.Get() != nil }, func() {
			ui.Image(func() ui.ImageSource { return previewSource(bitmap.Get()) }).Fit(ui.Contain).
				Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(bw), s.Height(bh))
		})
		playButton(44)
	})
}
