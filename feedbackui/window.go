package feedbackui

import (
	"context"
	"image"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/family"
	"github.com/hehehai/actnowkit/feedback"
)

// Options of New. Manager and AppName are needed; the rest is optional.
type Options struct {
	Manager *feedback.Manager
	// AppName as people see it ("Dicta"); Site the site's host
	// ("actnow.dev", "refto.one"); PrivacyURL its privacy policy.
	AppName, Site, PrivacyURL string
	// Icon: the app's icon in the window's header (nil: its initial on the
	// accent color).
	Icon  *ui.Bitmap
	Theme Theme
	// Lang is the app's language ("en", "zh-Hans"): Chinese for "zh…",
	// English otherwise (nil: English).
	Lang func() string
	// T translates a text from the app's catalogue (nil: Texts as they
	// are, in Lang).
	T func(family.Text) string
	// Texts replaces the wordings (nil: DefaultTexts()).
	Texts *Texts

	// OpenURL opens a web address (nil: the browser, mygo.Shell);
	// OpenFile a file in its default app ("Open in QuickTime Player"; nil:
	// mygo.Shell.OpenPath).
	OpenURL  func(url string)
	OpenFile func(path string) error
	// PickFiles asks for images and a video (it blocks: it is called off
	// the UI thread; nil: MyGo's open dialog over the window).
	PickFiles func(parent *mygo.Window, title string) ([]string, error)
	// Post runs fn on the UI thread and redraws the app's windows (the
	// history panel in its Settings); the feedback window redraws itself.
	// nil: mygo.RunOnMain.
	Post func(fn func())
	// Async runs fn off the UI thread (nil: a goroutine).
	Async func(fn func())
	// Log gets a line per failure. Optional.
	Log func(string)

	// BeforeCollect runs on the UI thread before the diagnostics are
	// collected (an app reading its settings for CollectConfig.Settings).
	BeforeCollect func()
	// StepName shows a step of an error report ("import_audio" →
	// "Import audio"; nil: its words, the first capitalised).
	StepName func(string) string
	// Converter makes the thumbnails of HEIC images and videos (nil:
	// feedback.SystemConverter()); Thumbnail replaces the whole making.
	Converter feedback.Converter
	Thumbnail func(path string, px int) (image.Image, error)

	// WindowOpened and WindowClosed: a menu-bar app shows itself in the
	// Dock while the window is open (mygo.App.SetActivationPolicy).
	WindowOpened func(*mygo.Window)
	WindowClosed func()

	// Headless: Open makes no native window (an app's tests, which draw
	// View in their own ui.Tester): the window counts as open until Close.
	Headless bool
}

// Window is the feedback window of an app: one, opened and closed as the
// user asks (Open, Close), its state kept between. Its methods are for
// the UI thread.
type Window struct {
	opt   Options
	m     *feedback.Manager
	texts *Texts

	h       host // the window while it is open
	newHost func(*Window) host

	f        form
	page     page
	tried    bool
	problems []feedback.Problem
	fileErr  string // a file picked that cannot be used
	who      feedback.Identity
	whoAsked bool

	st        feedback.State
	mine      string // the LocalID of the submission this window sent
	awaiting  bool   // Submit called, its first state not seen yet
	cancel    context.CancelFunc
	cancelled bool
	prepErr   string // the preparation failed (nothing in the outbox)
	doneNum   string
	doneID    string

	history    []feedback.HistoryEntry
	refreshing bool
	refreshed  bool
	histErr    string

	threadID  string
	thread    *feedback.Thread
	threadErr string
	loading   bool
	replyText string
	replying  bool

	sheet sheet // "What is sent"

	viewer int // the attachment previewed (index in files()), -1 none
	thumbs map[string]*thumb
	full   map[string]*thumb
	video  videoView

	unsub func()

	// Reactive signals driving the MyGo 1.0 retained-mode UI.
	kindSig          *ui.Signal[int]
	bodySig          *ui.Signal[string]
	emailSig         *ui.Signal[string]
	diagSig          *ui.Signal[bool]
	includeReportSig *ui.Signal[bool]
	replySig         *ui.Signal[string]
	pageSig          *ui.Signal[page]
	sheetOpenSig     *ui.Signal[bool]
	viewerOpenSig    *ui.Signal[bool]
	viewerSig        *ui.Signal[int]
	langSig          *ui.Signal[string]
	rev              *ui.Signal[int]
}

type page int

const (
	pageForm page = iota
	pageDone
	pageHistory
	pageThread
)

// form is the new feedback.
type form struct {
	Kind          int // in feedback.Kinds
	Body, Email   string
	Images        []string
	Video         string
	Diagnostics   bool
	Report        *feedback.Report
	IncludeReport bool
}

func newForm() form { return form{Diagnostics: true} }

// dirty: the user wrote or picked something.
func (f *form) dirty() bool {
	return strings.TrimSpace(f.Body) != "" || len(f.Images) > 0 || f.Video != ""
}

func (f *form) draft() feedback.Draft {
	k := feedback.KindBug
	if f.Kind >= 0 && f.Kind < len(feedback.Kinds) {
		k = feedback.Kinds[f.Kind]
	}
	return feedback.Draft{Kind: k, Body: f.Body, Email: strings.TrimSpace(f.Email), Images: append([]string(nil), f.Images...),
		Video: f.Video, Diagnostics: f.Diagnostics, Report: f.Report, IncludeReport: f.Report != nil && f.IncludeReport}
}

func kindIndex(k feedback.Kind) int {
	for i, x := range feedback.Kinds {
		if x == k {
			return i
		}
	}
	return 0
}

// New makes the window of an app (not shown: Open shows it). It follows
// the Manager's state from now on; Stop ends that.
func New(o Options) *Window {
	w := &Window{opt: o, m: o.Manager, texts: o.Texts, f: newForm(), viewer: -1,
		thumbs: map[string]*thumb{}, full: map[string]*thumb{}, newHost: newMyGoHost,
		kindSig: ui.NewSignal(0), bodySig: ui.NewSignal(""), emailSig: ui.NewSignal(""),
		diagSig: ui.NewSignal(true), includeReportSig: ui.NewSignal(false), replySig: ui.NewSignal(""),
		pageSig: ui.NewSignal(pageForm), sheetOpenSig: ui.NewSignal(false),
		viewerOpenSig: ui.NewSignal(false), viewerSig: ui.NewSignal(-1),
		langSig: ui.NewSignal(""), rev: ui.NewSignal(0)}
	w.langSig.Set(w.langCode())
	if w.texts == nil {
		w.texts = DefaultTexts()
	}
	if o.Headless {
		w.newHost = func(*Window) host { return headlessHost{} }
	}
	if w.m != nil {
		w.st = w.m.State()
		w.history = w.m.History()
		w.unsub = w.m.Subscribe(func(st feedback.State) { w.post(func() { w.stateChanged(st) }) })
	}
	return w
}

// Stop ends following the Manager (the app quits) and closes the window.
func (w *Window) Stop() {
	if w.unsub != nil {
		w.unsub()
		w.unsub = nil
	}
	w.Close()
}

// Manager is the window's.
func (w *Window) Manager() *feedback.Manager { return w.m }

// IsOpen reports whether the window shows.
func (w *Window) IsOpen() bool { return w.h != nil }

// NativeWindow is the open window (nil when closed).
func (w *Window) NativeWindow() *mygo.Window {
	if w.h == nil {
		return nil
	}
	return w.h.native()
}

// Open shows the window, or brings it to the front, with p: a new
// feedback filled as p says (Prefill.Draft). When the user has already
// written or picked something, p adds to it (its report, its files where
// there is room, its text when the description is empty) and nothing is
// cleared. A feedback being sent stays as it is.
func (w *Window) Open(p feedback.Prefill) {
	if w.page == pageDone {
		w.page = pageForm
	}
	if !w.busy() && !w.failed() {
		w.prefill(p)
		if w.page != pageForm && (p.Report != nil || p.Body != "" || len(p.Images) > 0 || p.Video != "") {
			w.page = pageForm
		}
	}
	w.show()
}

// OpenHistory shows the window at Your feedback.
func (w *Window) OpenHistory() {
	w.page = pageHistory
	w.Refresh()
	w.show()
}

// OpenThread shows the window at one feedback of the history.
func (w *Window) OpenThread(id string) {
	w.openThread(id)
	w.show()
}

func (w *Window) show() {
	if w.h == nil {
		w.h = w.newHost(w)
		if w.h == nil {
			return
		}
		if w.opt.WindowOpened != nil {
			w.opt.WindowOpened(w.h.native())
		}
	}
	w.askWho()
	w.h.focus()
	w.invalidate()
}

// Invalidate redraws the window (an app's setting it follows changed:
// its language, its appearance).
func (w *Window) Invalidate() { w.invalidate() }

// title is the window's title in the app's language.
func (w *Window) title() string {
	t := w.tx(w.texts.WindowTitle)
	if w.opt.AppName != "" {
		t += " — " + w.opt.AppName
	}
	return t
}

// Close closes the window (its draft stays for the next Open).
func (w *Window) Close() {
	if w.h != nil {
		h := w.h
		h.close()
		w.closed(h)
	}
}

// closed: the window closed (Close, or the user closed it).
func (w *Window) closed(h host) {
	if w.h != h {
		return
	}
	w.h = nil
	w.viewer = -1
	w.video.stop()
	w.sheet = sheet{}
	if w.page == pageDone {
		w.page = pageForm
	}
	if w.failed() {
		// It stays in the outbox (sent on the next Resume, or retried from
		// Your feedback): this window starts a new one.
		w.mine = ""
		w.f, w.tried, w.problems = newForm(), false, nil
		w.m.Reset()
	}
	if w.page == pageThread {
		w.page = pageHistory
	}
	if w.opt.WindowClosed != nil {
		w.opt.WindowClosed()
	}
}

// prefill applies p to the form.
func (w *Window) prefill(p feedback.Prefill) {
	if !w.f.dirty() {
		d := p.Draft()
		w.f = form{Kind: kindIndex(d.Kind), Body: d.Body, Email: w.f.Email, Images: d.Images, Video: d.Video,
			Diagnostics: true, Report: d.Report, IncludeReport: d.IncludeReport}
		w.tried, w.problems, w.fileErr, w.prepErr = false, nil, "", ""
		w.page = pageForm
		return
	}
	if p.Report != nil {
		w.f.Report, w.f.IncludeReport = p.Report, true
	}
	if strings.TrimSpace(w.f.Body) == "" && p.Body != "" {
		w.f.Body = p.Body
	}
	for _, img := range p.Images {
		if len(w.f.Images) < feedback.MaxImages {
			w.f.Images = append(w.f.Images, img)
		}
	}
	if w.f.Video == "" {
		w.f.Video = p.Video
	}
}

// ---- threads ----

func (w *Window) post(fn func()) {
	run := func() {
		fn()
		w.invalidate()
	}
	if w.opt.Post != nil {
		w.opt.Post(run)
		return
	}
	mygo.RunOnMain(run)
}

func (w *Window) async(fn func()) {
	if w.opt.Async != nil {
		w.opt.Async(fn)
		return
	}
	go fn()
}

func (w *Window) langCode() string {
	if w.opt.Lang != nil {
		return w.opt.Lang()
	}
	return ""
}

// syncToSignals pushes the struct fields into their signals and bumps rev
// so reactive bindings update without rebuilding focused input controls.
func (w *Window) syncToSignals() {
	if w.kindSig == nil {
		return
	}
	w.kindSig.Set(w.f.Kind)
	w.bodySig.Set(w.f.Body)
	w.emailSig.Set(w.f.Email)
	w.diagSig.Set(w.f.Diagnostics)
	w.includeReportSig.Set(w.f.IncludeReport)
	w.replySig.Set(w.replyText)
	w.pageSig.Set(w.page)
	w.sheetOpenSig.Set(w.sheet.open)
	w.viewerSig.Set(w.viewer)
	w.viewerOpenSig.Set(w.viewer >= 0)
	w.langSig.Set(w.langCode())
	w.rev.Set(w.rev.Peek() + 1)
}

func (w *Window) invalidate() {
	w.syncToSignals()
	if w.h != nil {
		w.h.invalidate()
	}
}

func (w *Window) logf(s string) {
	if w.opt.Log != nil {
		w.opt.Log("feedbackui: " + s)
	}
}

func (w *Window) openURL(u string) {
	if u == "" {
		return
	}
	if w.opt.OpenURL != nil {
		w.opt.OpenURL(u)
		return
	}
	if err := mygo.Shell.OpenExternal(u); err != nil {
		w.logf("open " + u + ": " + err.Error())
	}
}

func (w *Window) openFile(p string) {
	var err error
	if w.opt.OpenFile != nil {
		err = w.opt.OpenFile(p)
	} else {
		err = mygo.Shell.OpenPath(p)
	}
	if err != nil {
		w.logf("open file: " + err.Error())
	}
}
