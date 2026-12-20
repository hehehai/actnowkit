package feedbackui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/family"
	"github.com/hehehai/actnowkit/feedback"
)

// options are the email and the diagnostics, grouped in a single settings card.
func (w *Window) options(f *frame, isBusy func() bool) {
	ui.Column().Key("fb-options").Style(
		style.Background(func() style.Color { return f.pal().Raised }),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color { return f.pal().Separator }),
		style.Radius(f.r+3),
	).Children(func() {
		ui.Column().Style(style.Padding(11, 14)).Children(func() {
			ui.Row().Key("fb-email").Style(style.Align(style.Center), style.Gap(14)).Children(func() {
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
					f.text(w.tx(w.texts.Email))
					ui.Text(func() string {
						w.rev.Get()
						if w.who.Linked && w.who.EmailHint != "" {
							return w.tx(w.texts.EmailLinked, "email", w.who.EmailHint)
						}
						return w.tx(w.texts.EmailNeeded)
					}).Style(
						style.FontSize(f.fs-1.5),
						style.TextColor(func() style.Color { return f.pal().TextMuted }),
					)
				})
				ui.TextInput(w.emailSig).Placeholder(func() string {
					w.rev.Get()
					if w.who.Linked {
						return w.tx(w.texts.Optional)
					}
					return w.tx(w.texts.EmailPlaceholder)
				}).Key("fb-email-in").Label(w.tx(w.texts.Email)).Style(
					style.Width(210), style.Shrink(1), style.MinWidth(140),
					style.Background(func() style.Color { return f.pal().Background }),
					style.BorderWidth(1),
					style.BorderColor(func() style.Color { return f.pal().Border }),
					style.Radius(f.r), style.Padding(7, 10), style.FontSize(f.fs),
				).Disabled(isBusy)
			})
			w.problemLine(f, "fb-email-problem", feedback.ProblemEmailRequired, feedback.ProblemEmailInvalid)
		})
		ui.Box().Style(
			style.Height(1),
			style.Background(func() style.Color { return f.pal().Separator }),
			style.NoShrink(true),
		)
		ui.Row().Key("fb-diag").Style(style.Align(style.Center), style.Gap(14), style.Padding(11, 14)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				f.text(w.tx(w.texts.Diagnostics))
				f.muted(w.tx(w.texts.DiagnosticsHint))
				f.link("fb-diag-preview", w.tx(w.texts.Preview), f.fs-1).Style(style.Margin(2, 0, 0, 0)).OnClick(func() {
					w.openDiagnosticsSheet()
				})
			})
			f.toggle("fb-diag-switch", w.diagSig, w.tx(w.texts.Diagnostics)).Disabled(isBusy)
		})
	})
}

// footer: the privacy line and Your feedback, or the progress, or the
// failure; Cancel and Send.
func (w *Window) footer(f *frame) {
	ui.Box().Style(
		style.Height(1),
		style.Background(func() style.Color { return f.pal().Separator }),
		style.NoShrink(true),
	)
	ui.Row().Key("fb-foot").Style(
		style.Align(style.Center), style.Gap(10), style.Padding(12, padX),
		style.Background(func() style.Color { return f.pal().Raised }),
		style.NoShrink(true),
	).Children(func() {
		busy := ui.NewMemo(func() bool {
			w.rev.Get()
			return w.busy()
		})
		failed := ui.NewMemo(func() bool {
			w.rev.Get()
			return !busy.Get() && w.failed()
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
			ui.Show(busy, func() { w.progress(f) }, func() {
				ui.Show(failed, func() {
					ui.Text(func() string {
						w.rev.Get()
						return w.failText()
					}).Key("fb-failed").Style(
						style.FontSize(f.fs-1.5),
						style.TextColor(func() style.Color { return f.pal().Danger }),
					).Selectable()
				}, func() { w.footerDraft(f) })
			})
		})
		ui.Show(failed, func() {
			w.footerButton(f, "fb-discard", w.texts.Discard, false, nil, w.discard)
			w.footerButton(f, "fb-retry", w.texts.Retry, true, nil, w.retry)
		}, func() {
			w.footerButton(f, "fb-cancel", w.texts.Cancel, false, nil, func() {
				if w.busy() {
					w.cancelSend()
					return
				}
				w.f, w.tried, w.problems, w.fileErr, w.prepErr = form{Diagnostics: true, Email: w.f.Email}, false, nil, "", ""
				w.dropMedia()
				w.invalidate()
				w.Close()
			})
			w.footerButton(f, "fb-send", w.texts.Send, true, func() bool {
				return busy.Get() || strings.TrimSpace(w.bodySig.Get()) == "" || w.m == nil
			}, w.send)
		})
	})
}

func (w *Window) liveText(text family.Text) func() string {
	return func() string {
		w.rev.Get()
		return w.tx(text)
	}
}

// Default buttons are retained until their label changes. Give a custom
// factory its own small refresh scope so Invalidate still lets it reflect
// changes to app state as it did before the footer became retained.
func (w *Window) footerButton(f *frame, key string, text family.Text, primary bool, disabled func() bool, click func()) {
	draw := func(label string) {
		if primary {
			f.primary(key, label, disabled).OnClick(click)
		} else {
			f.button(key, label).OnClick(click)
		}
	}
	hasFactory := func() bool {
		w.rev.Get()
		if primary {
			return f.th.PrimaryButton != nil
		}
		return f.th.Button != nil
	}
	ui.Show(hasFactory, func() {
		ui.Dynamic(func() {
			w.rev.Get()
			draw(w.tx(text))
		})
	}, func() {
		ui.DynamicOn(w.liveText(text), draw)
	})
}

func (w *Window) footerDraft(f *frame) {
	ui.Text(func() string {
		w.rev.Get()
		return w.tx(w.texts.SendFailed, "error", w.prepErr)
	}).Key("fb-prep-err").Style(
		style.FontSize(f.fs-1.5),
		style.TextColor(func() style.Color { return f.pal().Danger }),
	).Selectable().Hidden(func() bool {
		w.rev.Get()
		return w.prepErr == ""
	})
	ui.Text(w.liveText(w.texts.Privacy)).Key("fb-privacy-line").Style(
		style.FontSize(f.fs-1.5),
		style.TextColor(func() style.Color { return f.pal().TextMuted }),
	)
	ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
		// A link people can tab to (a focusable button), not a span.
		if w.opt.PrivacyURL != "" {
			f.boundLink("fb-privacy", w.liveText(w.texts.PrivacyLink), f.fs-1.5).OnClick(func() {
				w.openURL(w.opt.PrivacyURL)
			})
		}
		if w.m == nil {
			return
		}
		if w.opt.PrivacyURL != "" {
			f.muted("·")
		}
		w.historyCountLink(f, "fb-history")
		dot(7, func() style.Color { return f.pal().Accent }).Tooltip(w.liveText(w.texts.NewReply)).Hidden(func() bool {
			w.rev.Get()
			return w.Unread() == 0
		})
	})
}

// progress is the sending's line and bar. Byte updates only affect the text
// and the bar fill; the controls and progress track stay mounted.
func (w *Window) progress(f *frame) {
	ui.Text(func() string {
		w.rev.Get()
		st := w.st
		switch {
		case st.Phase == feedback.Sending && st.TotalBytes > 0:
			return w.tx(w.texts.Sending, "size", mb(st.SentBytes)+" / "+mb(st.TotalBytes)+" MB")
		case st.Phase == feedback.Sending:
			return strings.TrimSpace(w.tx(w.texts.Sending, "size", ""))
		default:
			return w.tx(w.texts.Preparing)
		}
	}).Style(
		style.FontSize(f.fs-1.5),
		style.TextColor(func() style.Color { return f.pal().TextMuted }),
	)
	ui.Box().Key("fb-progress").Style(
		style.Height(4), style.Radius(2),
		style.Background(func() style.Color { return f.pal().Separator }),
		style.Margin(3, 0, 0, 0), style.Overflow(style.Clip),
	).Role(ui.RoleProgress).Children(func() {
		ui.Show(func() bool {
			w.rev.Get()
			return w.st.Phase == feedback.Sending && w.st.TotalBytes > 0 && w.st.SentBytes >= 0
		}, func() {
			ui.Box().Style(
				style.Height(4),
				style.Width(func() style.Length {
					w.rev.Get()
					return style.Percent(float32(w.st.Fraction() * 100))
				}),
				style.Background(func() style.Color { return f.pal().Accent }),
				style.Radius(2),
			)
		}, func() { ui.ProgressBar(-1.0).Style(style.Height(4)) })
	})
}

func mb(n int64) string { return fmt.Sprintf("%.1f", float64(n)/(1<<20)) }

// failText says why this window's feedback was not sent.
func (w *Window) failText() string {
	st := w.st
	var api *feedback.APIError
	switch {
	case errors.As(st.Err, &api) && api.Code == "rate_limited", st.Current != nil && st.Current.ErrorCode == "rate_limited":
		// Found on the Mac: a rate limit (retryable, so no ErrorCode) showed
		// the raw "feedback: rate_limited (429)".
		return w.tx(w.texts.RateLimited)
	case errors.Is(st.Err, feedback.ErrNetwork),
		st.Err != nil && strings.Contains(st.Err.Error(), feedback.ErrNetwork.Error()):
		return w.tx(w.texts.Failed)
	case api != nil && api.Message != "":
		return w.tx(w.texts.SendFailed, "error", api.Message)
	}
	return w.tx(w.texts.SendFailed, "error", errText(st.Err))
}

// ---- sent ----

func (w *Window) donePage(f *frame) {
	w.header(f, func() string { return w.tx(w.texts.WindowTitle) })
	ui.Column().Key("fb-done").Style(
		style.Grow(1), style.Align(style.Center), style.Justify(style.Center),
		style.Padding(34, 28, 26, 28), style.Gap(6),
	).Children(func() {
		ui.Box().Style(
			style.Width(44), style.Height(44), style.Radius(22),
			style.Background(func() style.Color {
				a := f.pal().Accent
				return style.RGBA(a.R, a.G, a.B, 0.15)
			}),
			style.Align(style.Center), style.Justify(style.Center), style.Margin(0, 0, 6, 0),
		).Children(func() {
			check(22, 2.2, f.paintColor(func(p *Palette) style.Color { return p.Accent }))
		})
		ui.Text(w.tx(w.texts.SentTitle)).Style(
			style.FontSize(16), style.FontWeight(600),
			style.TextColor(func() style.Color { return f.pal().Text }),
		).Role(ui.RoleHeading)
		ui.Spans(func() []ui.Span {
			w.rev.Get()
			p := f.pal()
			body := w.tx(w.texts.SentBody)
			before, after, _ := strings.Cut(body, "{number}")
			return []ui.Span{
				{Text: before},
				{Text: "\u00a0" + w.doneNum + "\u00a0", Style: style.Of(style.Font(f.th.mono()), style.TextColor(p.Text), style.Background(p.Track), style.Radius(5))},
				{Text: after},
			}
		}).Key("fb-done-body").Style(
			style.FontSize(f.fs),
			style.TextColor(func() style.Color { return f.pal().TextMuted }),
			style.TextAlign(style.Center), style.MaxWidth(460),
		).Selectable()
	})
	ui.Box().Style(
		style.Height(1),
		style.Background(func() style.Color { return f.pal().Separator }),
		style.NoShrink(true),
	)
	ui.Row().Key("fb-foot").Style(
		style.Align(style.Center), style.Gap(10), style.Padding(12, padX),
		style.Background(func() style.Color { return f.pal().Raised }),
		style.NoShrink(true),
	).Children(func() {
		ui.Box().Style(style.Grow(1))
		ui.Dynamic(func() {
			w.rev.Get()
			if w.doneID != "" {
				f.button("fb-view", w.tx(w.texts.ViewIt)).OnClick(func() {
					w.openThread(w.doneID)
				})
			}
		})
		f.primary("fb-done-close", w.tx(w.texts.Close), nil).OnClick(func() {
			w.m.Reset()
			w.page = pageForm
			w.invalidate()
			w.Close()
		})
	})
}
