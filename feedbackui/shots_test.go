package feedbackui

// Snapshots of the window, as the design's scenes (threads/84-ui-r0):
//
//	FBUI_SHOTS=<dir> [FBUI_ART=<the design's src>] go test -run TestShots
//
// FBUI_ART holds shot1.png, shot2.png, shot3.png and video.png (the
// design's pictures); without it the attachments are plain colors.

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/feedback"
)

func TestShots(t *testing.T) {
	out := os.Getenv("FBUI_SHOTS")
	if out == "" {
		t.Skip("FBUI_SHOTS not set")
	}
	os.MkdirAll(out, 0o755)
	scenes := []string{"empty", "files", "preview", "video", "entry", "context", "sending", "done", "history", "sheet"}
	for i, scene := range scenes {
		for _, lang := range []string{"en", "zh"} {
			for _, dark := range []bool{false, true} {
				theme := "light"
				if dark {
					theme = "dark"
				}
				name := fmt.Sprintf("%02d-%s-%s-%s.png", i+1, scene, lang, theme)
				img := shot(t, scene, lang, dark)
				f, err := os.Create(filepath.Join(out, name))
				if err != nil {
					t.Fatal(err)
				}
				png.Encode(f, img)
				f.Close()
			}
		}
	}
}

func shot(t *testing.T, scene, lang string, dark bool) image.Image {
	e := newEnv(t, "tok")
	e.site.Tokens["tok"] = "river@gmail.com"
	e.lang = lang
	fs := artFiles(t, e)
	body := map[string]string{
		"en": "Transcribing a 2-hour meeting stops at 63% every time. The engine log says it ran out of memory, though Activity Monitor shows 9 GB free.",
		"zh": "转写一个 2 小时的会议，每次都停在 63%。引擎日志说内存不足，但活动监视器显示还有 9 GB 空闲。",
	}[lang]
	tt := e.tt
	if scene == "entry" {
		tt = ui.NewTester(func() { entryView(e.w, capture(t, e.m), lang) }, 1000, 300)
	}
	tt.SetScale(2)
	tt.SetDark(dark)
	switch scene {
	case "empty":
		e.w.Open(feedback.Prefill{})
	case "files", "preview", "video", "sending":
		e.w.Open(feedback.Prefill{Body: body, Images: fs[:3], Video: fs[3]})
		switch scene {
		case "preview":
			e.w.viewer = 0
		case "video":
			e.w.viewer = 3
		case "sending":
			sub := &feedback.Submission{LocalID: "shot"}
			e.w.mine = "shot"
			e.w.stateChanged(feedback.State{Phase: feedback.Sending, Current: sub, SentBytes: 13002342, TotalBytes: 21076377})
		}
	case "context":
		e.w.Open(feedback.Prefill{Kind: feedback.KindBug, Report: capture(t, e.m)})
	case "done":
		e.w.Open(feedback.Prefill{Body: body})
		e.w.mine = "shot"
		e.w.history = []feedback.HistoryEntry{{ID: "fb_1"}, {ID: "fb_2"}}
		e.w.stateChanged(feedback.State{Phase: feedback.Sent, Current: &feedback.Submission{LocalID: "shot", ID: "fb_1", Number: "FB-1042"}})
	case "history":
		e.w.Open(feedback.Prefill{})
		e.w.refreshed = true
		e.w.history = []feedback.HistoryEntry{
			{Item: feedback.Item{ID: "fb_1", Number: "FB-1042", Kind: feedback.KindBug, Status: feedback.StatusWaitingUser, Summary: body, Messages: 2, CreatedAt: time.Now().Add(-24 * time.Hour)}, SeenMessages: 1},
			{Item: feedback.Item{ID: "fb_2", Number: "FB-1018", Kind: feedback.KindIdea, Status: feedback.StatusResolved, Summary: map[string]string{"en": "Support custom keyboard shortcuts for quick capture", "zh": "希望支持自定义全局快捷键快速记录"}[lang], Messages: 1, CreatedAt: time.Now().Add(-72 * time.Hour)}, SeenMessages: 1},
		}
		e.w.page = pageHistory
	case "sheet":
		e.w.Open(feedback.Prefill{})
		e.w.openDiagnosticsSheet()
	}
	if scene != "done" && scene != "history" {
		e.w.history = []feedback.HistoryEntry{{ID: "fb_1"}, {ID: "fb_2"}}
	}
	tt.Frame()
	tt.Frame()
	tt.Frame()
	return tt.Image()
}

// artFiles are the design's pictures (FBUI_ART), or plain ones.
func artFiles(t *testing.T, e *env) []string {
	art := os.Getenv("FBUI_ART")
	d := filepath.Join(e.dir, "art")
	os.MkdirAll(d, 0o700)
	var out []string
	for i, c := range []color.RGBA{{240, 240, 240, 255}, {30, 30, 30, 255}, {250, 245, 235, 255}} {
		name := fmt.Sprintf("shot%d.png", i+1)
		p := filepath.Join(d, name)
		if data, err := os.ReadFile(filepath.Join(art, name)); art != "" && err == nil {
			os.WriteFile(p, data, 0o600)
		} else {
			writePNG(t, p, solid(800, 500, c))
		}
		out = append(out, p)
	}
	if data, err := os.ReadFile(filepath.Join(art, "video.png")); art != "" && err == nil {
		os.WriteFile(filepath.Join(d, "frame.png"), data, 0o600)
	}
	return append(out, movie(t, filepath.Join(d, "screen-recording.mov")))
}

// entryView is an app showing an error with "Report this problem…".
func entryView(w *Window, rep *feedback.Report, lang string) {
	f := w.frame()
	msg, retry := "Transcription failed: the engine ran out of memory.", "Try again"
	if lang == "zh" {
		msg, retry = "转写失败：引擎内存不足。", "重试"
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(func() s.Color { return f.pal().Track })).Children(func() {
		ui.Column().Style(s.Width(200), s.Height(s.Fill), s.Background(func() s.Color { return f.pal().Raised }), s.Padding(46, 12), s.Gap(4)).Children(func() {
			for range 6 {
				ui.Box().Style(s.Height(26), s.Radius(6), s.Background(func() s.Color { return f.pal().Separator }), s.Opacity(0.6))
			}
		})
		ui.Column().Style(s.Grow(1), s.Padding(60, 30)).Children(func() {
			ui.Row().Style(
				s.Align(s.Start), s.Gap(10), s.Padding(12, 14), s.Radius(12),
				s.Background(func() s.Color { return f.pal().Background }),
				s.BorderWidth(1), s.BorderColor(func() s.Color { return f.pal().Border }),
				s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: s.RGBA(0, 0, 0, 0.12)}),
			).Children(func() {
				ui.Box().Style(s.Width(18), s.Height(18), s.Radius(9), s.Background(func() s.Color { return f.pal().Danger }), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
					ui.Text("!").Style(s.FontSize(12), s.FontWeight(700), s.TextColor(s.Hex("#ffffff")))
				})
				ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
					ui.Text(msg).Style(s.FontSize(13), s.FontWeight(600), s.TextColor(func() s.Color { return f.pal().Text }))
					ui.Text(rep.Code+" · "+rep.At.Local().Format("15:04:05")).Style(s.FontSize(11.5), s.TextColor(func() s.Color { return f.pal().TextMuted }))
				})
				f.button("retry", retry)
				ReportLink(w, rep).Style(s.AlignSelf(s.Center))
			})
		})
	})
}
