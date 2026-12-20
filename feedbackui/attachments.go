package feedbackui

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/feedback"
)

type attachment struct {
	path  string
	index int
	video bool
}

// attachments retains the grid across progress and thumbnail updates. Only
// changed file rows, a changed thumbnail and individual status labels update.
func (w *Window) attachments(f *frame) {
	counts := ui.NewMemo(func() [2]int {
		w.rev.Get()
		n := [2]int{len(w.f.Images), 0}
		if w.f.Video != "" {
			n[1] = 1
		}
		return n
	})
	busy := ui.NewMemo(func() bool {
		w.rev.Get()
		return w.busy() || w.failed()
	})
	files := ui.NewMemoFunc(func() []attachment {
		w.rev.Get()
		items := make([]attachment, 0, len(w.f.Images)+1)
		for i, path := range w.f.Images {
			items = append(items, attachment{path: path, index: i})
		}
		if path := w.f.Video; path != "" {
			items = append(items, attachment{path: path, index: len(items), video: true})
		}
		return items
	}, slices.Equal)
	hasFiles := func() bool { return counts.Get() != [2]int{} }
	fileError := ui.NewMemo(func() string {
		w.rev.Get()
		return w.fileErr
	})
	ui.Column().Style(style.Gap(6)).Children(func() {
		ui.Row().Key("fb-att-head").Style(style.Align(style.End)).Children(func() {
			f.label(w.tx(w.texts.Attachments)).Style(style.Grow(1))
			ui.Show(hasFiles, func() {
				ui.Text(func() string {
					n := counts.Get()
					return w.tx(w.texts.AttachCount, "images", strconv.Itoa(n[0]), "videos", strconv.Itoa(n[1]))
				}).Style(style.FontSize(f.fs-1.5), style.TextColor(func() style.Color { return f.pal().TextMuted }))
			})
		})
		grid := ui.Row().Key("fb-grid").Style(style.Gap(8)).OnFileDrop(func(fs []string) {
			if len(fs) > 0 && !w.busy() && !w.failed() {
				w.addFiles(fs)
			}
		})
		grid.Children(func() {
			ui.For(files, func(a attachment) attachment { return a }, func(a attachment) { w.tile(f, a, busy) })
			ui.Show(func() bool {
				n := counts.Get()
				return !busy.Get() && (n[0] < feedback.MaxImages || n[1] == 0)
			}, func() {
				ui.Show(hasFiles, func() { w.attachmentAddTile(f) }, func() { w.attachmentAddWide(f) })
			})
		})
		ui.Show(hasFiles, func() { f.muted(w.tx(w.texts.AttachHint)) })
		ui.Show(func() bool { return fileError.Get() != "" }, func() {
			ui.Text(fileError).Key("fb-file-err").Style(
				style.FontSize(f.fs-1.5),
				style.TextColor(func() style.Color { return f.pal().Danger }),
			)
		})
		w.problemLine(f, "fb-files-problem", feedback.ProblemTooManyImages, feedback.ProblemImageMissing, feedback.ProblemImageTooLarge,
			feedback.ProblemImageType, feedback.ProblemVideoMissing, feedback.ProblemVideoTooLarge, feedback.ProblemVideoType)
	})
}

func (w *Window) attachmentAddWide(f *frame) {
	addLabel := w.tx(w.texts.Add)
	if sub := w.tx(w.texts.AddSub); sub != "" {
		if w.zh() {
			addLabel += sub
		} else {
			addLabel += " " + sub
		}
	}
	add := ui.ButtonBase().Key("fb-add").Style(
		style.Grow(1), style.MinWidth(0), style.Radius(f.r+2),
		style.Background(func() style.Color { return f.pal().Raised }),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color { return f.pal().BorderStrong }),
		style.BorderStyle(style.Dashed),
		style.Align(style.Center), style.Justify(style.Start),
		style.Gap(10), style.Padding(10, 12),
	).Label(w.tx(w.texts.AddFiles))
	add.Children(func() {
		ui.Box().Style(
			style.Width(28), style.Height(28), style.Radius(f.r),
			style.Background(func() style.Color { return f.pal().Track }),
			style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
		).Children(func() {
			plus(13, 1.4, f.paintColor(func(p *Palette) style.Color { return p.TextSecondary }))
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
			ui.Text(addLabel).Style(
				style.FontSize(f.fs), style.FontWeight(500),
				style.TextColor(func() style.Color { return f.pal().Text }),
			)
			f.muted(w.tx(w.texts.AttachHint))
		})
	})
	add.OnClick(func() { w.pickFiles() })
}

func (w *Window) attachmentAddTile(f *frame) {
	add := ui.ButtonBase().Key("fb-add").Style(
		style.Width(tileSide), style.Height(tileSide), style.Radius(f.r+2),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color { return f.pal().BorderStrong }),
		style.BorderStyle(style.Dashed),
		style.Direction(style.Vertical), style.Align(style.Center), style.Justify(style.Center),
		style.Gap(3), style.Padding(0, 6), style.NoShrink(true),
	).Label(w.tx(w.texts.AddFiles))
	add.Children(func() {
		plus(16, 1.3, f.paintColor(func(p *Palette) style.Color { return p.TextMuted })).Style(style.Margin(0, 0, 2, 0))
		ui.Text(w.tx(w.texts.Add)).Style(
			style.FontSize(11),
			style.TextColor(func() style.Color { return f.pal().TextMuted }),
			style.TextAlign(style.Center),
		)
	})
	add.OnClick(func() { w.pickFiles() })
}

// tile is an attachment's thumbnail: a click previews it, ✕ removes it.
func (w *Window) tile(f *frame, a attachment, busy *ui.Memo[bool]) {
	path, video, idx := a.path, a.video, a.index
	t := w.picture(path, thumbPx)
	preview := ui.NewMemo(func() thumb {
		w.rev.Get()
		return *t
	})
	name := filepath.Base(path)
	b := ui.ButtonBase().Key("tile:"+path).Style(
		style.Width(tileSide), style.Height(tileSide), style.Radius(f.r+3),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color { return f.pal().Border }),
		style.Background(func() style.Color { return f.pal().Track }),
		style.Overflow(style.Clip), style.NoShrink(true),
	).Label(name)
	b.Children(func() {
		ui.Dynamic(func() {
			t := preview.Get()
			switch {
			case t.bmp != nil:
				ui.Image(t.bmp).Fit(ui.Cover).Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Width(tileSide), style.Height(tileSide))
			case t.loading:
				ui.Spinner().Style(style.Width(14), style.Height(14))
			case video:
				ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Width(tileSide), style.Height(tileSide), style.Background(style.Hex("#1a1a1a")))
			default:
				ui.Text(strings.ToUpper(strings.TrimPrefix(filepath.Ext(name), "."))).Style(
					style.FontSize(11),
					style.TextColor(func() style.Color { return f.pal().TextMuted }),
				)
			}
		})
		if video {
			playButton(28).Style(style.Position(style.Absolute), style.Left((tileSide-28)/2), style.Top((tileSide-28)/2))
			ui.Show(func() bool { return preview.Get().dur > 0 }, func() {
				ui.Box().Style(style.Position(style.Absolute), style.Left(6), style.Bottom(6), style.Background(style.RGBA(0, 0, 0, 0.62)), style.Radius(5), style.Padding(1, 5)).Children(func() {
					ui.Text(func() string { return clock(preview.Get().dur) }).Style(style.FontSize(10.5), style.TextColor(style.Hex("#ffffff")))
				})
			})
		}
		ui.Show(func() bool { return !busy.Get() }, func() {
			rm := ui.ButtonBase().Key("rm").Style(
				style.Position(style.Absolute), style.Top(5), style.Right(5),
				style.Width(18), style.Height(18), style.Radius(9),
				style.Background(style.RGBA(0, 0, 0, 0.6)),
			).Label(w.tx(w.texts.Remove) + " " + name)
			rm.Children(func() {
				cross(10, 1.4, fixedColor(style.Hex("#ffffff")))
			})
			rm.OnClick(func() {
				w.removeFile(idx)
			})
		})
	})
	b.OnClick(func() {
		w.viewer = idx
		w.invalidate()
	})
}
