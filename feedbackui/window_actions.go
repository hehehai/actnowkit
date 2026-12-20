package feedbackui

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/hehehai/actnowkit/feedback"
)

// ---- the Manager's state ----

func (w *Window) ours(st feedback.State) bool {
	return st.Current != nil && w.mine != "" && st.Current.LocalID == w.mine
}

// busy: this window's feedback is being prepared or sent.
func (w *Window) busy() bool {
	if w.awaiting {
		return true
	}
	return w.ours(w.st) && (w.st.Phase == feedback.Preparing || w.st.Phase == feedback.Sending)
}

// failed: this window's feedback could not be sent (it waits in the
// outbox: Retry or Discard).
func (w *Window) failed() bool { return w.ours(w.st) && w.st.Phase == feedback.Failed }

func (w *Window) stateChanged(st feedback.State) {
	if w.awaiting && st.Current != nil && st.Phase == feedback.Preparing {
		w.mine, w.awaiting = st.Current.LocalID, false
	}
	w.st = st
	if !w.ours(st) {
		if st.Phase == feedback.Sent && w.m != nil {
			w.history = w.m.History() // a submission of the outbox went
		}
		return
	}
	switch st.Phase {
	case feedback.Sent:
		w.doneNum, w.doneID = st.Current.Number, st.Current.ID
		w.mine, w.cancel = "", nil
		w.f, w.tried, w.problems, w.fileErr = form{Diagnostics: true, Email: w.f.Email}, false, nil, ""
		w.page = pageDone
		w.history = w.m.History()
		w.dropMedia()
	case feedback.Failed:
		switch {
		case w.cancelled:
			// Cancel while sending: back to the form as it was.
			w.cancelled = false
			if st.Step != "prepare" {
				_ = w.m.Discard(w.mine)
			}
			w.mine = ""
			w.m.Reset()
		case st.Step == "prepare":
			w.prepErr = errText(st.Err)
			w.mine = ""
			w.m.Reset()
		}
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// askWho asks the site whether the email may stay empty (once).
func (w *Window) askWho() {
	if w.m == nil || w.whoAsked {
		return
	}
	w.whoAsked = true
	m := w.m
	w.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		who, err := m.Identity(ctx)
		w.post(func() {
			w.who = who
			if err != nil {
				w.whoAsked = false // asked again next time
			}
		})
	})
}

// LicenceChanged forgets the site's answer on the email (another code,
// another owner).
func (w *Window) LicenceChanged() {
	if w.m != nil {
		w.m.ForgetIdentity()
	}
	w.whoAsked = false
	w.who = feedback.Identity{}
	if w.h != nil {
		w.askWho()
	}
}

// ---- actions ----

// send checks the form and submits it off the UI thread.
func (w *Window) send() {
	if w.m == nil || w.busy() || w.failed() {
		return
	}
	w.tried = true
	w.prepErr = ""
	d := w.f.draft()
	w.problems = feedback.Validate(d, w.who)
	if len(w.problems) > 0 {
		w.invalidate()
		return
	}
	if w.opt.BeforeCollect != nil {
		w.opt.BeforeCollect()
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel, w.cancelled, w.awaiting = cancel, false, true
	w.invalidate()
	m := w.m
	w.async(func() {
		_, err := m.Submit(ctx, d)
		w.post(func() {
			if w.awaiting { // refused before preparing (the form, as the site sees it)
				w.awaiting = false
				if err != nil {
					w.prepErr = err.Error()
				}
			}
		})
	})
}

// cancelSend stops the sending: the form comes back as it was.
func (w *Window) cancelSend() {
	if w.cancel == nil || !w.busy() {
		return
	}
	w.cancelled = true
	w.cancel()
	w.invalidate()
}

func (w *Window) retry() {
	if !w.failed() {
		return
	}
	id, m := w.mine, w.m
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel
	w.async(func() { _ = m.Retry(ctx, id) })
}

func (w *Window) discard() {
	if !w.failed() {
		return
	}
	if err := w.m.Discard(w.mine); err != nil {
		w.logf("discard: " + err.Error())
	}
	w.mine = ""
	w.m.Reset()
	w.invalidate()
}

// retryPending sends a submission of the outbox again (Your feedback).
func (w *Window) retryPending(id string) {
	if w.m == nil || w.busy() {
		return
	}
	m := w.m
	w.async(func() { _ = m.Retry(context.Background(), id) })
}

func (w *Window) discardPending(id string) {
	if w.m == nil {
		return
	}
	if err := w.m.Discard(id); err != nil {
		w.logf("discard: " + err.Error())
	}
	w.st.Pending = w.m.Pending()
	w.invalidate()
}

// Refresh asks the site for the statuses and replies of the history.
func (w *Window) Refresh() {
	if w.m == nil || w.refreshing {
		return
	}
	w.refreshing, w.refreshed = true, true
	w.invalidate()
	m := w.m
	w.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, err := m.Refresh(ctx)
		w.post(func() {
			w.refreshing = false
			w.history = m.History()
			w.histErr = errText(err)
		})
	})
}

// Unread counts the feedback with replies not read (a dot on the app's
// Settings → Feedback).
func (w *Window) Unread() int {
	n := 0
	for _, e := range w.history {
		if e.Unread() {
			n++
		}
	}
	return n
}

func (w *Window) openThread(id string) {
	if w.m == nil {
		return
	}
	w.page, w.threadID, w.thread, w.threadErr, w.loading, w.replyText = pageThread, id, nil, "", true, ""
	w.invalidate()
	m := w.m
	w.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		t, err := m.Thread(ctx, id)
		w.post(func() {
			if w.threadID != id {
				return
			}
			w.loading = false
			w.history = m.History()
			if err != nil {
				w.threadErr = err.Error()
				return
			}
			w.thread = &t
		})
	})
}

func (w *Window) sendReply() {
	body := strings.TrimSpace(w.replyText)
	if w.m == nil || w.thread == nil || body == "" || w.replying {
		return
	}
	w.replying = true
	w.invalidate()
	id, m := w.threadID, w.m
	w.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		msg, err := m.Reply(ctx, id, body)
		w.post(func() {
			w.history = m.History()
			w.replying = false
			if err != nil {
				w.threadErr = err.Error()
				return
			}
			w.replyText, w.threadErr = "", ""
			if w.thread != nil && w.threadID == id {
				w.thread.Messages = append(w.thread.Messages, msg)
			}
		})
	})
}

// ---- files ----

var errNoPicker = errors.New("feedbackui: no file dialog")

// pickFiles asks for images or a video.
func (w *Window) pickFiles() {
	title := w.tx(w.texts.AddFiles)
	parent := w.NativeWindow()
	pick := w.opt.PickFiles
	if pick == nil {
		pick = func(parent *mygo.Window, title string) ([]string, error) {
			return mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: title, Multiple: true,
				Filters: []mygo.FileFilter{{Name: title, Extensions: []string{"png", "jpg", "jpeg", "gif", "heic", "heif", "webp", "tiff", "tif", "bmp", "mov", "mp4", "m4v"}}}})
		}
	}
	w.async(func() {
		paths, err := pick(parent, title)
		if err != nil || len(paths) == 0 {
			return
		}
		w.post(func() { w.addFiles(paths) })
	})
}

// addFiles adds picked or dropped files: movies to the video's place,
// the others as images, while there is room.
func (w *Window) addFiles(paths []string) {
	w.fileErr = ""
	for _, p := range paths {
		if isVideo(p) {
			if pr := feedback.CheckVideo(p); pr != "" {
				w.fileErr = w.problemText(pr)
				continue
			}
			if w.f.Video != "" {
				w.fileErr = w.tx(w.texts.AttachHint) // one video
				continue
			}
			w.f.Video = p
			continue
		}
		if pr := feedback.CheckImage(p); pr != "" {
			w.fileErr = w.problemText(pr)
			continue
		}
		if len(w.f.Images) >= feedback.MaxImages {
			w.fileErr = w.problemText(feedback.ProblemTooManyImages)
			continue
		}
		w.f.Images = append(w.f.Images, p)
	}
	w.invalidate()
}

func isVideo(p string) bool {
	l := strings.ToLower(p)
	for _, ext := range []string{".mov", ".mp4", ".m4v", ".qt"} {
		if strings.HasSuffix(l, ext) {
			return true
		}
	}
	return feedback.CheckVideo(p) == ""
}

// files are the attachments in the grid's order: the images, the video.
func (w *Window) files() []string {
	fs := append([]string(nil), w.f.Images...)
	if w.f.Video != "" {
		fs = append(fs, w.f.Video)
	}
	return fs
}

// removeFile drops the i-th of files().
func (w *Window) removeFile(i int) {
	fs := w.files()
	if i < 0 || i >= len(fs) {
		return
	}
	path := fs[i]
	if i < len(w.f.Images) {
		w.f.Images = append(w.f.Images[:i:i], w.f.Images[i+1:]...)
	} else if i == len(w.f.Images) {
		w.f.Video = ""
		w.video.stop()
	}
	w.fileErr = ""
	remaining := w.files()
	// More than one attachment may use the same path. Retained thumbnails
	// and previews continue using that cache entry until the last one goes.
	if !slices.Contains(remaining, path) {
		delete(w.thumbs, path)
		delete(w.full, path)
	}
	if w.viewer >= len(remaining) {
		w.viewer = len(remaining) - 1
	}
	w.invalidate()
}

// dropMedia forgets the thumbnails of files no longer in the form.
func (w *Window) dropMedia() {
	keep := map[string]bool{}
	for _, p := range w.files() {
		keep[p] = true
	}
	for p := range w.thumbs {
		if !keep[p] {
			delete(w.thumbs, p)
		}
	}
	for p := range w.full {
		if !keep[p] {
			delete(w.full, p)
		}
	}
	w.viewer = -1
	w.video.stop()
}
