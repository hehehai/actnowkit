package feedbackui

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/feedback"
)

// Metrics of the design, in DIPs.
const (
	padX     = 20
	tileSide = 80
)

func (w *Window) frame() *frame {
	th := &w.opt.Theme
	return &frame{c: ui.Current(), w: w, th: th, fs: th.fontSize(), r: th.radius()}
}

// View draws the window; the window's Content calls it (an app may show
// it elsewhere, e.g. in a test or a sheet of its own).
func (w *Window) View() {
	c := ui.Current()
	f := w.frame()
	f.th.applyWindowThemes(c)
	ui.Effect(func() { w.f.Kind = w.kindSig.Get() })
	ui.Effect(func() { w.f.Body = w.bodySig.Get() })
	ui.Effect(func() { w.f.Email = w.emailSig.Get() })
	ui.Effect(func() { w.f.Diagnostics = w.diagSig.Get() })
	ui.Effect(func() { w.f.IncludeReport = w.includeReportSig.Get() })
	ui.Effect(func() { w.replyText = w.replySig.Get() })
	ui.Effect(func() {
		w.rev.Get()
		f.th.applyWindowThemes(c)
		if nw := w.NativeWindow(); nw != nil {
			if t := w.title(); nw.Title() != t {
				nw.SetTitle(t) // the app's language changed
			}
		}
	})
	titleBar := c.TitleBar()
	ui.Column().Key("fb-root").Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(func() style.Color { return f.pal().Background }),
	).Children(func() {
		ui.Show(func() bool { return titleBar.Get().Height > 0 }, func() {
			ui.Box().Key("fb-titlebar").Style(
				style.Height(func() style.Length { return style.Px(titleBar.Get().Height) }),
				style.NoShrink(true),
			).DragWindow()
		})
		ui.Dynamic(func() {
			_ = w.langSig.Get()
			switch w.pageSig.Get() {
			case pageDone:
				w.donePage(f)
			case pageHistory:
				w.historyPage(f)
			case pageThread:
				w.threadPage(f)
			default:
				w.formPage(f)
			}
		})
	})
	w.viewerLayer(f)
	w.sheetLayer(f)
}

// header is the window's head: the app's icon, the title and to whom it
// goes. The native window provides its own close traffic light.
func (w *Window) header(f *frame, title func() string) {
	titleBar := ui.Current().TitleBar()
	ui.Row().Key("fb-head").Style(
		style.Align(style.Center),
		style.Gap(10),
		style.Dynamic(func() style.Attr {
			topPad := float32(14)
			if titleBar.Get().Height > 0 {
				topPad = 4
			}
			return style.Padding(topPad, padX, 12, padX)
		}),
		style.NoShrink(true),
	).DragWindow().Children(func() {
		w.icon(f)
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(1)).Children(func() {
			ui.Text(title).Style(
				style.FontSize(15),
				style.FontWeight(600),
				style.TextColor(func() style.Color { return f.pal().Text }),
			).Role(ui.RoleHeading)
			ui.Text(func() string {
				w.rev.Get()
				return w.tx(w.texts.WindowSub)
			}).Style(
				style.FontSize(12),
				style.TextColor(func() style.Color { return f.pal().TextMuted }),
			)
		})
	})
	ui.Box().Style(
		style.Height(1),
		style.Background(func() style.Color { return f.pal().Separator }),
		style.NoShrink(true),
	)
}

func (w *Window) icon(_ *frame) {
	if w.opt.Icon != nil {
		ui.Image(w.opt.Icon).Fit(ui.Cover).Style(style.Width(28), style.Height(28), style.Radius(7), style.NoShrink(true))
		return
	}
	initial := "?"
	for _, r := range w.opt.AppName {
		initial = string(unicode.ToUpper(r))
		break
	}
	ui.Box().Style(
		style.Width(28), style.Height(28), style.Radius(7), style.NoShrink(true),
		ui.GradientFill(ui.LinearGradient{From: style.Hex("#0d9384"), To: style.Hex("#2bb3a3"), Angle: 135}),
		style.Align(style.Center), style.Justify(style.Center),
	).Children(func() {
		ui.Text(initial).Style(style.FontSize(14), style.FontWeight(700), style.TextColor(style.Hex("#ffffff")))
	})
}

// ---- the form ----

func (w *Window) formPage(f *frame) {
	w.header(f, func() string {
		w.rev.Get()
		if w.f.Report != nil {
			return w.tx(w.texts.ReportTitle)
		}
		return w.tx(w.texts.WindowTitle)
	})
	isBusy := func() bool {
		w.rev.Get()
		return w.busy() || w.failed()
	}
	ui.ScrollView().Key("fb-body").Style(style.Grow(1), style.MinHeight(0)).Children(func() {
		ui.Column().Style(style.Padding(14, padX, 14, padX), style.Gap(14)).Children(func() {
			ui.Dynamic(func() {
				w.rev.Get()
				if w.f.Report != nil {
					w.contextCard(f)
				}
			})
			ui.Row().Key("fb-kind").Style(style.Align(style.Center), style.Gap(12)).Children(func() {
				f.label(w.tx(w.texts.Kind)).Style(style.Grow(1), style.MinWidth(0))
				labels := make([]string, len(feedback.Kinds))
				for i, k := range feedback.Kinds {
					labels[i] = w.tx(w.kindText(k))
				}
				f.segmented("fb-kind-seg", w.kindSig, labels...).Label(w.tx(w.texts.Kind)).Disabled(isBusy)
			})
			ui.Column().Style(style.Gap(6)).Children(func() {
				f.label(w.tx(w.texts.Body))
				ui.TextArea(w.bodySig).Placeholder(w.tx(w.texts.BodyPlaceholder)).Key("fb-body-in").Style(
					style.Height(func() style.Length {
						w.rev.Get()
						if w.f.Report != nil {
							return style.Px(76)
						}
						return style.Px(104)
					}),
					style.Background(func() style.Color { return f.pal().Raised }),
					style.BorderWidth(1),
					style.BorderColor(func() style.Color { return f.pal().Border }),
					style.Radius(f.r+1),
					style.Padding(8, 10),
					style.FontSize(f.fs),
					style.TextColor(func() style.Color { return f.pal().Text }),
				).Label(w.tx(w.texts.Body)).Disabled(isBusy)
				w.problemLine(f, "fb-body-problem", feedback.ProblemBodyShort, feedback.ProblemBodyLong, feedback.ProblemKind)
			})
			w.attachments(f)
			w.options(f, isBusy)
		})
	})
	w.footer(f)
}

// problemLine shows the form's problem among ps, once Send was pressed.
func (w *Window) problemLine(f *frame, key string, ps ...feedback.Problem) {
	ui.Dynamic(func() {
		w.rev.Get()
		if !w.tried {
			return
		}
		for _, x := range w.problems {
			if slices.Contains(ps, x) {
				ui.Text(w.problemText(x)).Key(key).Style(
					style.FontSize(f.fs-1.5),
					style.TextColor(func() style.Color { return f.pal().Danger }),
					style.Margin(4, 0, 0, 0),
				)
				return
			}
		}
	})
}

// contextCard is the error report the window was opened with.
func (w *Window) contextCard(f *frame) {
	r := w.f.Report
	ui.Column().Key("fb-context").Style(
		style.Background(func() style.Color { return f.pal().DangerBG }),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color {
			d := f.pal().Danger
			return style.RGBA(d.R, d.G, d.B, 0.35)
		}),
		style.Radius(f.r+3),
		style.Padding(10, 12),
		style.Gap(8),
	).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.Box().Style(
				style.Width(16), style.Height(16), style.Radius(8),
				style.Background(func() style.Color { return f.pal().Danger }),
				style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
			).Children(func() {
				ui.Text("!").Style(style.FontSize(11), style.FontWeight(700), style.TextColor(style.Hex("#ffffff")))
			})
			title := r.Title
			if title == "" {
				title = w.tx(w.texts.ReportTitle)
			}
			ui.Text(title).Style(
				style.FontSize(f.fs), style.FontWeight(600),
				style.TextColor(func() style.Color { return f.pal().Danger }),
				style.Grow(1), style.MinWidth(0),
			)
		})
		ui.Column().Style(style.Gap(3)).Children(func() {
			for _, kv := range w.contextRows(r) {
				ui.Row().Key("ctx-" + kv[0]).Style(style.Gap(10)).Children(func() {
					ui.Text(kv[0]).Style(
						style.FontSize(12),
						style.TextColor(func() style.Color { return f.pal().TextMuted }),
						style.Width(88), style.NoShrink(true),
					)
					ui.Text(kv[1]).Style(
						style.FontSize(12),
						style.TextColor(func() style.Color { return f.pal().Text }),
						style.Grow(1), style.MinWidth(0),
					).Selectable()
				})
			}
		})
		ui.Row().Key("fb-include").Style(style.Align(style.Center), style.Gap(4), style.Wrap(true)).Children(func() {
			ui.Checkbox(w.includeReportSig, w.tx(w.texts.IncludeReport, "count", strconv.Itoa(len(r.Logs)))).Key("fb-include-box").
				Style(
					style.FontSize(12),
					style.TextColor(func() style.Color { return f.pal().TextSecondary }),
				).Disabled(func() bool {
				w.rev.Get()
				return w.busy() || w.failed()
			})
			ui.Text("·").Style(style.FontSize(12), style.TextColor(func() style.Color { return f.pal().TextMuted }))
			f.link("fb-report-preview", w.tx(w.texts.Preview), 12).OnClick(func() {
				w.openReportSheet()
			})
		})
	})
}

// contextRows are the report's lines: Error, Where, When, Steps, Report.
func (w *Window) contextRows(r *feedback.Report) [][2]string {
	var rows [][2]string
	add := func(k, v string) {
		if v != "" {
			rows = append(rows, [2]string{k, v})
		}
	}
	errLine := r.Kind
	switch {
	case r.Kind != "" && r.Code != "":
		if w.zh() {
			errLine = r.Kind + "（" + r.Code + "）"
		} else {
			errLine = r.Kind + " (" + r.Code + ")"
		}
	case r.Code != "":
		errLine = r.Code
	case errLine == "":
		errLine = r.Error
	}
	add(w.tx(w.texts.ContextError), errLine)
	add(w.tx(w.texts.ContextWhere), r.Where)
	if !r.At.IsZero() {
		at := r.At.Local()
		when := at.Format("2006-01-02 15:04:05")
		if y, m, d := time.Now().Date(); at.Year() == y && at.Month() == m && at.Day() == d {
			when = w.tx(w.texts.Today) + " " + at.Format("15:04:05")
		}
		if r.Version != "" {
			when += " · " + w.opt.AppName + " " + r.Version
		}
		add(w.tx(w.texts.ContextWhen), when)
	}
	if len(r.Steps) > 0 {
		steps := r.Steps
		if len(steps) > 5 {
			steps = steps[len(steps)-5:]
		}
		names := make([]string, len(steps))
		for i, s := range steps {
			names[i] = w.stepName(s.Name)
		}
		add(w.tx(w.texts.ContextSteps), strings.Join(names, " → "))
	}
	add(w.tx(w.texts.ContextReport), w.tx(w.texts.ReportLines, "id", r.ID, "count", strconv.Itoa(len(r.Logs))))
	return rows
}

func (w *Window) stepName(s string) string {
	if w.opt.StepName != nil {
		if n := w.opt.StepName(s); n != "" {
			return n
		}
	}
	s = strings.NewReplacer("_", " ", "-", " ", ".", " ").Replace(s)
	rs := []rune(s)
	if len(rs) > 0 {
		rs[0] = unicode.ToUpper(rs[0])
	}
	return string(rs)
}

// attachments is the grid of the images and the video.
func (w *Window) attachments(f *frame) {
	ui.Dynamic(func() {
		w.rev.Get()
		busy := w.busy() || w.failed()
		nImg, nVid := len(w.f.Images), 0
		if w.f.Video != "" {
			nVid = 1
		}
		ui.Column().Style(style.Gap(6)).Children(func() {
			ui.Row().Key("fb-att-head").Style(style.Align(style.End)).Children(func() {
				f.label(w.tx(w.texts.Attachments)).Style(style.Grow(1))
				if nImg+nVid > 0 {
					f.muted(w.tx(w.texts.AttachCount, "images", strconv.Itoa(nImg), "videos", strconv.Itoa(nVid)))
				}
			})
			grid := ui.Row().Key("fb-grid").Style(style.Gap(8)).OnFileDrop(func(fs []string) {
				if len(fs) > 0 && !w.busy() && !w.failed() {
					w.addFiles(fs)
				}
			})
			grid.Children(func() {
				if nImg+nVid == 0 {
					if !busy {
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
					return
				}
				for i, path := range w.files() {
					w.tile(f, i, path, busy)
				}
				if (nImg < feedback.MaxImages || nVid == 0) && !busy {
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
			})
			if nImg+nVid > 0 {
				f.muted(w.tx(w.texts.AttachHint))
			}
			if w.fileErr != "" {
				ui.Text(w.fileErr).Key("fb-file-err").Style(
					style.FontSize(f.fs-1.5),
					style.TextColor(func() style.Color { return f.pal().Danger }),
				)
			}
			w.problemLine(f, "fb-files-problem", feedback.ProblemTooManyImages, feedback.ProblemImageMissing, feedback.ProblemImageTooLarge,
				feedback.ProblemImageType, feedback.ProblemVideoMissing, feedback.ProblemVideoTooLarge, feedback.ProblemVideoType)
		})
	})
}

// tile is an attachment's thumbnail: a click previews it, ✕ removes it.
func (w *Window) tile(f *frame, i int, path string, busy bool) {
	t := w.picture(path, thumbPx)
	video := w.f.Video == path && i == len(w.f.Images)
	name := filepath.Base(path)
	idx := i
	b := ui.ButtonBase().Key("tile:"+path).Style(
		style.Width(tileSide), style.Height(tileSide), style.Radius(f.r+3),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color { return f.pal().Border }),
		style.Background(func() style.Color { return f.pal().Track }),
		style.Overflow(style.Clip), style.NoShrink(true),
	).Label(name)
	b.Children(func() {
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
		if video {
			playButton(28).Style(style.Position(style.Absolute), style.Left((tileSide-28)/2), style.Top((tileSide-28)/2))
			if t.dur > 0 {
				ui.Box().Style(style.Position(style.Absolute), style.Left(6), style.Bottom(6), style.Background(style.RGBA(0, 0, 0, 0.62)), style.Radius(5), style.Padding(1, 5)).Children(func() {
					ui.Text(clock(t.dur)).Style(style.FontSize(10.5), style.TextColor(style.Hex("#ffffff")))
				})
			}
		}
		if !busy {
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
		}
	})
	b.OnClick(func() {
		w.viewer = idx
		w.invalidate()
	})
}
