package feedbackui

// The layers over the window: the preview of an attachment (an image
// enlarged, the video played) and "What is sent".

import (
	"encoding/json"
	"path/filepath"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

func (w *Window) sheetLayer(f *frame) {
	c := ui.Current()
	winSize := c.Size()
	ui.Effect(func() {
		if !w.sheetOpenSig.Get() && w.sheet.open {
			w.sheet = sheet{}
		}
	})
	ui.DialogBase(w.sheetOpenSig, func(backdrop, panel ui.Element) {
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
		).Label(func() string {
			w.rev.Get()
			return w.sheet.title
		})
		ui.Dynamic(func() {
			w.rev.Get()
			ui.Column().Style(s.Gap(2), s.NoShrink(true)).Children(func() {
				ui.Text(w.sheet.title).Style(
					s.FontSize(15), s.FontWeight(600),
					s.TextColor(func() s.Color { return f.pal().Text }),
				).Role(ui.RoleHeading)
				f.muted(w.sheet.sub)
			})
			ui.ScrollView().Key("fb-sheet-scroll").Style(
				s.Grow(1), s.MinHeight(80),
				s.Background(func() s.Color { return f.pal().Raised }),
				s.BorderWidth(1),
				s.BorderColor(func() s.Color { return f.pal().Border }),
				s.Radius(f.r+1),
			).Children(func() {
				if w.sheet.loading {
					ui.Row().Style(s.Padding(10), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Spinner().Style(s.Width(14), s.Height(14))
						f.muted(w.tx(w.texts.Loading))
					})
					return
				}
				ui.Text(w.sheet.text).Style(
					s.Font(f.th.mono()), s.FontSize(11),
					s.TextColor(func() s.Color { return f.pal().Text }),
					s.Padding(10),
				).Selectable()
			})
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				if w.sheet.copied {
					f.muted(w.tx(w.texts.Copied))
				}
				ui.Box().Style(s.Grow(1))
				f.button("fb-sheet-copy", w.tx(w.texts.Copy)).Disabled(w.sheet.loading).OnClick(func() {
					ui.Current().WriteClipboard(w.sheet.text)
					w.sheet.copied = true
					w.invalidate()
				})
				f.primary("fb-sheet-done", w.tx(w.texts.Done), nil).OnClick(func() {
					w.sheet = sheet{}
					w.invalidate()
				})
			})
		})
	})
}

// viewerLayer previews the attachment w.viewer: an image fitted to the
// window, or the video in a web view; ‹ › go through them.
func (w *Window) viewerLayer(f *frame) {
	c := ui.Current()
	winSize := c.Size()
	ui.Watch(w.viewerOpenSig.Get, func(open, _ bool) {
		if !open && w.viewer >= 0 {
			w.viewer = -1
			w.viewerSig.Set(-1)
			w.video.stop()
		}
	})
	white := s.Hex("#ffffff")
	ui.DialogBase(w.viewerOpenSig, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.78)))
		panel.Key("fb-viewer").Style(
			s.Background(s.Transparent),
			s.Align(s.Center),
			s.Gap(10),
		).Label(func() string {
			w.rev.Get()
			i := w.viewerSig.Get()
			files := w.files()
			if i >= 0 && i < len(files) {
				return filepath.Base(files[i])
			}
			return ""
		})
		// ← and → go through the attachments while the preview shows.
		ui.Shortcut(0, ui.KeyLeft, func() {
			if w.viewer > 0 {
				w.viewer--
				w.invalidate()
			}
		})
		ui.Shortcut(0, ui.KeyRight, func() {
			if w.viewer >= 0 && w.viewer < len(w.files())-1 {
				w.viewer++
				w.invalidate()
			}
		})
		ui.Dynamic(func() {
			w.rev.Get()
			i := w.viewerSig.Get()
			files := w.files()
			if i < 0 || i >= len(files) {
				if w.video.path != "" {
					w.video.stop()
				}
				return
			}
			path := files[i]
			video := i == len(w.f.Images) && w.f.Video != ""
			if !video && w.video.path != "" {
				w.video.stop()
			}
			sz := winSize.Get()
			picW, picH := min(sz.Width-120, 760), min(sz.Height-140, 475)
			ui.Row().Style(s.Align(s.Center), s.Gap(14)).Children(func() {
				w.navButton("fb-prev", -1, i > 0, len(files))
				if video {
					w.videoBox(path, picW, picH)
				} else {
					t := w.picture(path, fullPx)
					box := ui.Box().Key("fb-pic").Style(s.Width(picW), s.Height(picH), s.Align(s.Center), s.Justify(s.Center))
					box.Children(func() {
						switch {
						case t.bmp != nil:
							ui.Image(t.bmp).Fit(ui.Contain).Style(s.Width(picW), s.Height(picH), s.Radius(10))
						case t.loading:
							ui.Spinner().Style(s.Width(20), s.Height(20), s.TextColor(white))
						default:
							ui.Text(filepath.Base(path)).Style(s.TextColor(white))
						}
					})
				}
				w.navButton("fb-next", 1, i < len(files)-1, len(files))
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				t := w.picture(path, thumbPx)
				name := filepath.Base(path)
				var caption string
				if video {
					caption = w.tx(w.texts.VideoOf, "name", name, "size", humanBytes(t.size))
				} else {
					caption = w.tx(w.texts.ImageOf, "n", strconv.Itoa(i+1), "count", strconv.Itoa(len(w.f.Images)), "name", name, "size", humanBytes(t.size))
				}
				ui.Text(caption).Style(s.FontSize(12.5), s.TextColor(s.Hex("#eeeeee")))
				if video {
					barButton("fb-open-with", w.tx(w.texts.OpenWith)).OnClick(func() {
						w.openFile(path)
					})
				}
				idx := i
				barButton("fb-viewer-remove", w.tx(w.texts.Remove)).Disabled(w.busy() || w.failed()).OnClick(func() {
					w.removeFile(idx)
					if len(w.files()) == 0 {
						w.viewer = -1
						w.video.stop()
						w.invalidate()
					}
				})
				x := ui.ButtonBase().Key("fb-viewer-close").Style(s.Padding(5, 10), s.Radius(7), s.Background(s.RGBA(255, 255, 255, 0.14))).Label(w.tx(w.texts.Close))
				x.Children(func() {
					cross(12, 1.5, fixedColor(white))
				})
				x.OnClick(func() {
					w.viewer = -1
					w.video.stop()
					w.invalidate()
				})
			})
		})
	})
}

func barButton(key, label string) ui.Element {
	b := ui.ButtonBase().Key(key).Style(s.Padding(5, 10), s.Radius(7), s.Background(s.RGBA(255, 255, 255, 0.14))).Label(label)
	b.Children(func() { ui.Text(label).Style(s.FontSize(12.5), s.TextColor(s.Hex("#eeeeee")), s.NoWrap(true)) })
	return b
}

func (w *Window) navButton(key string, dir int, enabled bool, n int) {
	label := w.tx(w.texts.Next)
	if dir < 0 {
		label = w.tx(w.texts.Previous)
	}
	attrs := []s.Attr{s.Width(36), s.Height(36), s.Radius(18), s.Background(s.RGBA(255, 255, 255, 0.16)), s.NoShrink(true)}
	if !enabled {
		attrs = append(attrs, s.Opacity(0.3))
	}
	if n <= 1 {
		attrs = append(attrs, s.Invisible(true))
	}
	b := ui.ButtonBase().Key(key).Style(attrs...).Label(label).Disabled(!enabled)
	b.Children(func() { chevron(18, 2, float32(dir), fixedColor(s.Hex("#ffffff"))) })
	b.OnClick(func() {
		w.viewer += dir
		w.invalidate()
	})
}

// videoBox plays the video in the window's web view; without one (a
// test, or WebKit refused) its first frame and Open in QuickTime Player.
func (w *Window) videoBox(path string, bw, bh float32) {
	win := w.NativeWindow()
	if win != nil {
		w.video.load(win, path)
	}
	if w.video.wv != nil && w.video.path == path {
		ui.WebView(w.video.wv).Key("fb-video").Style(s.Width(bw), s.Height(bh), s.Radius(10))
		return
	}
	t := w.picture(path, fullPx)
	ui.Box().Key("fb-video").Style(s.Width(bw), s.Height(bh), s.Radius(10), s.Background(s.Hex("#000000")), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		if t.bmp != nil {
			ui.Image(t.bmp).Fit(ui.Contain).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(bw), s.Height(bh))
		}
		playButton(44)
	})
}
