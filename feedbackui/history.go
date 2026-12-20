package feedbackui

// Your feedback: this Mac's feedback (the window's second page, and the
// panel an app puts in its Settings), a feedback with its replies, the
// submissions waiting to be sent; and the "Report this problem…" link.

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/feedback"
)

// pageHead is the head of the second pages: Back, the title, an action.
func (w *Window) pageHead(f *frame, title, sub func() string, back func(), action func()) {
	titleBar := ui.Current().TitleBar()
	ui.Row().Key("fb-page-head").Style(
		style.Align(style.Center), style.Gap(8),
		style.Dynamic(func() style.Attr {
			topPad := float32(14)
			if titleBar.Get().Height > 0 {
				topPad = 4
			}
			return style.Padding(topPad, padX, 12, padX)
		}),
		style.NoShrink(true),
	).DragWindow().Children(func() {
		b := ui.ButtonBase().Key("fb-back").Style(style.Width(26), style.Height(26), style.Radius(6), style.NoShrink(true)).Label(w.tx(w.texts.Back))
		b.Children(func() {
			chevron(16, 1.8, -1, f.paintColor(func(p *Palette) style.Color { return p.TextSecondary }))
		})
		b.OnClick(back)
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(1)).Children(func() {
			ui.Text(title).Style(
				style.FontSize(15), style.FontWeight(600),
				style.TextColor(func() style.Color { return f.pal().Text }),
				style.MaxLines(2),
			).Role(ui.RoleHeading)
			if sub != nil {
				ui.Show(func() bool { return sub() != "" }, func() {
					ui.Text(sub).Style(
						style.FontSize(12),
						style.TextColor(func() style.Color { return f.pal().TextMuted }),
					)
				})
			}
		})
		if action != nil {
			action()
		}
	})
	ui.Box().Style(
		style.Height(1),
		style.Background(func() style.Color { return f.pal().Separator }),
		style.NoShrink(true),
	)
}

func (w *Window) historyPage(f *frame) {
	if !w.refreshed {
		w.Refresh()
	}
	w.pageHead(f,
		func() string { return w.tx(w.texts.History) },
		func() string { return w.tx(w.texts.WindowSub) },
		func() {
			w.page = pageForm
			w.invalidate()
		},
		func() {
			ui.Dynamic(func() {
				w.rev.Get()
				if w.refreshing {
					ui.Spinner().Style(style.Width(14), style.Height(14))
				} else {
					f.link("fb-refresh", w.tx(w.texts.Refresh), f.fs-1).OnClick(func() {
						w.Refresh()
					})
				}
			})
		},
	)
	ui.ScrollView().Key("fb-hist").Style(style.Grow(1), style.MinHeight(0)).Children(func() {
		ui.Column().Style(style.Padding(8, padX, 16, padX), style.Gap(0)).Children(func() {
			ui.Dynamic(func() {
				w.rev.Get()
				if w.histErr != "" {
					ui.Text(w.tx(w.texts.Unreachable, "error", w.histErr)).Key("fb-hist-err").Style(
						style.FontSize(f.fs-1.5),
						style.TextColor(func() style.Color { return f.pal().Danger }),
						style.Margin(4, 0, 8, 0),
					).Selectable()
				}
				w.pendingList(f)
				if len(w.history) == 0 {
					f.muted(w.tx(w.texts.NoHistory)).Style(style.Margin(12, 0))
					return
				}
				for i, e := range w.history {
					if i > 0 {
						ui.Box().Style(
							style.Height(1),
							style.Background(func() style.Color { return f.pal().Separator }),
							style.NoShrink(true),
						)
					}
					w.historyRow(f, e)
				}
			})
		})
	})
}

// pendingList is the outbox: the submissions not sent.
func (w *Window) pendingList(f *frame) {
	var list []feedback.Submission
	for _, s := range w.st.Pending {
		if w.st.Current != nil && s.LocalID == w.st.Current.LocalID && (w.st.Phase == feedback.Preparing || w.st.Phase == feedback.Sending) {
			continue
		}
		list = append(list, s)
	}
	if len(list) == 0 {
		return
	}
	f.label(w.tx(w.texts.Pending)).Style(style.Margin(4, 0, 6, 0))
	for _, s := range list {
		id := s.LocalID
		ui.Row().Key("pend:"+id).Style(style.Align(style.Center), style.Gap(8), style.Padding(8, 0)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Text(w.tx(w.kindText(s.Kind))+": "+feedback.Summary(s.Body, 60)).Style(
					style.FontSize(f.fs),
					style.TextColor(func() style.Color { return f.pal().Text }),
					style.MaxLines(1),
				)
				note := s.CreatedAt.Local().Format("2006-01-02 15:04")
				if s.LastError != "" {
					note += " · " + s.LastError
				}
				f.muted(note).Style(style.MaxLines(2))
			})
			f.button("retry", w.tx(w.texts.Retry)).Disabled(w.busy()).OnClick(func() {
				w.retryPending(id)
			})
			f.button("discard", w.tx(w.texts.Discard)).Disabled(w.busy()).OnClick(func() {
				w.discardPending(id)
			})
		})
	}
	ui.Box().Style(
		style.Height(1),
		style.Background(func() style.Color { return f.pal().Separator }),
		style.Margin(4, 0, 8, 0),
		style.NoShrink(true),
	)
}

// historyRow is one feedback: a dot when a reply is not read.
func (w *Window) historyRow(f *frame, e feedback.HistoryEntry) {
	entry := e
	b := ui.ButtonBase().Key("hist:"+entry.ID).Style(
		style.Justify(style.Start), style.Align(style.Center), style.Gap(10), style.Padding(10, 0),
	).Label(entry.Number + " " + entry.Summary)
	b.Children(func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
			ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				if entry.Unread() {
					dot(7, func() style.Color { return f.pal().Accent }).Tooltip(w.tx(w.texts.NewReply))
				}
				ui.Text(entry.Summary).Style(
					style.FontSize(f.fs),
					style.TextColor(func() style.Color { return f.pal().Text }),
					style.MaxLines(1), style.Grow(1), style.MinWidth(0),
				)
			})
			parts := []string{entry.Number, w.tx(w.statusText(entry.Status)), w.tx(w.kindText(entry.Kind)), entry.CreatedAt.Local().Format("2006-01-02")}
			if entry.Unread() {
				parts = append([]string{w.tx(w.texts.NewReply)}, parts...)
			}
			f.muted(strings.Join(nonEmpty(parts...), " · "))
		})
		chevron(14, 1.5, 1, f.paintColor(func(p *Palette) style.Color { return p.TextMuted }))
	})
	b.OnClick(func() {
		w.openThread(entry.ID)
	})
}

func nonEmpty(xs ...string) []string {
	var out []string
	for _, x := range xs {
		if x != "" {
			out = append(out, x)
		}
	}
	return out
}

func (w *Window) threadMeta() (title, sub, web string) {
	title = w.tx(w.texts.History)
	for _, e := range w.history {
		if e.ID == w.threadID {
			title, sub, web = e.Summary, strings.Join(nonEmpty(e.Number, w.tx(w.statusText(e.Status))), " · "), e.WebURL
		}
	}
	if w.thread != nil && w.thread.Item.WebURL != "" {
		web = w.thread.Item.WebURL
	}
	return title, sub, web
}

// threadPage is a feedback with its messages and the reply field.
func (w *Window) threadPage(f *frame) {
	w.pageHead(f,
		func() string {
			w.rev.Get()
			title, _, _ := w.threadMeta()
			return title
		},
		func() string {
			w.rev.Get()
			_, sub, _ := w.threadMeta()
			return sub
		},
		func() {
			w.page, w.threadID = pageHistory, ""
			w.invalidate()
		},
		nil,
	)
	ui.ScrollView().Key("fb-thread").Style(style.Grow(1), style.MinHeight(0)).Children(func() {
		ui.Column().Style(style.Padding(12, padX, 12, padX), style.Gap(10)).Children(func() {
			ui.Dynamic(func() {
				w.rev.Get()
				switch {
				case w.loading:
					ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
						ui.Spinner().Style(style.Width(14), style.Height(14))
						f.muted(w.tx(w.texts.Loading))
					})
				case w.thread != nil:
					th := w.thread
					w.message(f, "msg-body", w.tx(w.texts.You), th.Item.CreatedAt, th.Body, false)
					for _, m := range th.Messages {
						who := w.tx(w.texts.You)
						if m.Author == "support" {
							who = w.tx(w.texts.Support)
						}
						w.message(f, "msg-"+m.ID, who, m.CreatedAt, m.Body, m.Author == "support")
					}
					if len(th.Attachments) > 0 {
						names := make([]string, len(th.Attachments))
						for i, a := range th.Attachments {
							names[i] = a.Name
						}
						f.muted(w.tx(w.texts.Attachments) + ": " + strings.Join(names, ", "))
					}
				}
				if w.threadErr != "" {
					ui.Text(w.tx(w.texts.Unreachable, "error", w.threadErr)).Key("fb-thread-err").Style(
						style.FontSize(f.fs-1.5),
						style.TextColor(func() style.Color { return f.pal().Danger }),
					).Selectable()
				}
			})
		})
	})
	ui.Box().Style(
		style.Height(1),
		style.Background(func() style.Color { return f.pal().Separator }),
		style.NoShrink(true),
	)
	ui.Column().Key("fb-reply").Style(
		style.Padding(12, padX), style.Gap(8),
		style.Background(func() style.Color { return f.pal().Raised }),
		style.NoShrink(true),
	).Children(func() {
		ui.Show(func() bool {
			w.rev.Get()
			return w.thread != nil
		}, func() {
			ui.TextArea(w.replySig).Placeholder(w.tx(w.texts.YourReply)).Key("fb-reply-in").Style(
				style.Height(64),
				style.Background(func() style.Color { return f.pal().Background }),
				style.BorderWidth(1),
				style.BorderColor(func() style.Color { return f.pal().Border }),
				style.Radius(f.r+1), style.Padding(8, 10), style.FontSize(f.fs),
			).Label(w.tx(w.texts.YourReply)).Disabled(func() bool {
				w.rev.Get()
				return w.replying
			})
		})
		ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.Dynamic(func() {
				w.rev.Get()
				_, _, web := w.threadMeta()
				if web != "" {
					u := web
					f.link("fb-thread-web", w.tx(w.texts.ViewOnWeb), f.fs-1).OnClick(func() {
						w.openURL(u)
					})
				}
			})
			ui.Box().Style(style.Grow(1))
			ui.Show(func() bool {
				w.rev.Get()
				return w.thread != nil
			}, func() {
				f.primary("fb-reply-send", w.tx(w.texts.Reply), func() bool {
					w.rev.Get()
					return w.replying || strings.TrimSpace(w.replySig.Get()) == ""
				}).OnClick(func() {
					w.sendReply()
				})
			})
		})
	})
}

func (w *Window) message(f *frame, key, who string, at time.Time, body string, support bool) {
	ui.Column().Key(key).Style(
		style.Gap(4), style.Padding(10, 12), style.Radius(f.r+3),
		style.Background(func() style.Color {
			p := f.pal()
			if support {
				return style.RGBA(p.Accent.R, p.Accent.G, p.Accent.B, 0.1)
			}
			return p.Raised
		}),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color { return f.pal().Separator }),
	).Children(func() {
		ui.Row().Style(style.Gap(8)).Children(func() {
			ui.Text(who).Style(
				style.FontSize(f.fs-1), style.FontWeight(600),
				style.TextColor(func() style.Color { return f.pal().Text }),
			)
			ui.Box().Style(style.Grow(1))
			f.muted(at.Local().Format("2006-01-02 15:04"))
		})
		ui.Text(body).Style(
			style.FontSize(f.fs),
			style.TextColor(func() style.Color { return f.pal().Text }),
		).Selectable()
	})
}

// HistoryPanel is the part of an app's Settings → Feedback: the newest of
// this Mac's feedback (a dot on those with a reply not read; a click
// opens it in the window), Your feedback (n), and the button opening the
// window. It draws in the app's window, in its colors (Theme).
func (w *Window) HistoryPanel() ui.Element {
	f := w.frame()
	if !w.refreshed && w.m != nil {
		w.Refresh()
	}
	col := ui.Column().Key("fb-panel").Style(style.Gap(0))
	col.Children(func() {
		ui.For(func() []feedback.HistoryEntry {
			w.rev.Get()
			return w.history[:min(len(w.history), 5)]
		}, func(entry feedback.HistoryEntry) string { return entry.ID }, func(entry feedback.HistoryEntry) {
			ui.Box().Style(
				style.Height(1),
				style.Background(func() style.Color { return f.pal().Separator }),
				style.NoShrink(true),
			).Hidden(func() bool {
				w.rev.Get()
				return len(w.history) == 0 || w.history[0].ID == entry.ID
			})
			b := ui.ButtonBase().Key("panel:"+entry.ID).Style(
				style.Justify(style.Start), style.Align(style.Center), style.Gap(8), style.Padding(8, 0),
			).Label(entry.Number + " " + entry.Summary)
			b.Children(func() {
				if entry.Unread() {
					dot(7, func() style.Color { return f.pal().Accent }).Tooltip(w.liveText(w.texts.NewReply))
				}
				ui.Text(entry.Summary).Style(
					style.FontSize(f.fs),
					style.TextColor(func() style.Color { return f.pal().Text }),
					style.MaxLines(1), style.Grow(1), style.MinWidth(0),
				)
				ui.Text(func() string {
					w.rev.Get()
					return strings.Join(nonEmpty(entry.Number, w.tx(w.statusText(entry.Status))), " · ")
				}).Style(
					style.FontSize(f.fs-1.5),
					style.TextColor(func() style.Color { return f.pal().TextMuted }),
					style.NoShrink(true),
				)
				chevron(12, 1.4, 1, f.paintColor(func(p *Palette) style.Color { return p.TextMuted }))
			})
			b.OnClick(func() { w.OpenThread(entry.ID) })
		})
		hasHistory := ui.NewMemo(func() bool {
			w.rev.Get()
			return len(w.history) > 0
		})
		ui.Show(func() bool { return !hasHistory.Get() }, func() {
			ui.Text(w.liveText(w.texts.NoHistory)).Style(
				style.FontSize(f.fs-1.5),
				style.TextColor(func() style.Color { return f.pal().TextMuted }),
				style.Margin(4, 0),
			)
		})
		ui.Row().Style(style.Align(style.Center), style.Gap(10), style.Margin(10, 0, 0, 0)).Children(func() {
			// A custom secondary button factory accepts a plain label, so only
			// this button is remade if the translation changes.
			ui.DynamicOn(w.liveText(w.texts.OpenWindow), func(label string) {
				f.button("fb-panel-open", label).OnClick(func() { w.Open(feedback.Prefill{}) })
			})
			ui.Show(hasHistory, func() { w.historyCountLink(f, "fb-panel-history") })
		})
	})
	return col
}

// historyCountLink keeps its focus and updates its text and accessible label
// in place when the history count or translation changes.
func (w *Window) historyCountLink(f *frame, key string) {
	label := ui.NewMemo(func() string {
		w.rev.Get()
		return w.tx(w.texts.HistoryCount, "count", strconv.Itoa(len(w.history)))
	})
	f.boundLink(key, label.Get, f.fs-1).OnClick(func() { w.OpenHistory() })
}

func (f *frame) boundLink(key string, label func() string, size float32) ui.Element {
	return ui.ButtonBase().Key(key).Style(style.Padding(0), style.NoShrink(true)).Role(ui.RoleLink).Label(label).Children(func() {
		ui.Text(label).Style(
			style.FontSize(size),
			style.TextColor(func() style.Color { return f.pal().Accent }),
			style.NoWrap(true),
		)
	})
}

// ReportLink is the "Report this problem…" link an app puts beside an
// error it shows: a click opens the window with the report (a problem,
// its context card, the report included). rep is from Manager.Capture;
// nil opens the window as Send Feedback does.
func ReportLink(w *Window, rep *feedback.Report) ui.Element {
	return reportLink(w, func() { w.Open(feedback.Prefill{Kind: feedback.KindBug, Report: rep}) })
}

// ReportLinkFunc is ReportLink that captures the report only when the link
// is clicked (off the UI thread, through Options.Async): a list showing
// many failures draws its links without reading the log or writing a
// report for each. capture runs once per click; a nil report opens the
// window without one.
func ReportLinkFunc(w *Window, capture func() *feedback.Report) ui.Element {
	return reportLink(w, func() {
		w.async(func() {
			rep := capture()
			w.post(func() { w.Open(feedback.Prefill{Kind: feedback.KindBug, Report: rep}) })
		})
	})
}

func reportLink(w *Window, open func()) ui.Element {
	f := w.frame()
	label := w.tx(w.texts.ReportLink)
	b := ui.ButtonBase().Style(style.Padding(0), style.NoShrink(true)).Role(ui.RoleLink).Label(label)
	b.Children(func() {
		ui.Text(label).Style(
			style.FontSize(f.fs-1),
			style.TextColor(func() style.Color { return f.pal().Accent }),
			style.NoWrap(true),
		)
	})
	b.OnClick(open)
	return b
}
