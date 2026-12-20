package widgets

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/actnowkit/theme"
	"github.com/hehehai/actnowkit/uikit"
)

// IconOption is one option. IDs must be unique within an IconSelect.
type IconOption struct {
	ID     string
	Label  string
	Short  string // optional shorter label for the closed trigger
	Detail string // optional secondary label in the popup
	// Icon draws inside a reserved square; size is already scaled in DIPs.
	// A nil Icon still reserves the square unless NoIcons is set.
	Icon func(size float32)
}

// IconSelect describes a select whose trigger and options can show icons.
// Mount a new view if its options need to change.
type IconSelect struct {
	Key     string
	Label   string  // accessible label for the trigger
	Width   float32 // unscaled DIPs; zero uses the natural width
	Options []IconOption
	NoIcons bool
	// SearchFrom is the number of options that enables search. Zero uses 9;
	// a negative number disables search.
	SearchFrom int
	// Typing is notified when the search field takes or leaves focus.
	Typing   func(focused bool)
	OnChange func(id string) // a user chooses a different option
	Texts    Texts
}

// View mounts a select bound to the selected option's ID. An unknown ID is
// displayed as the localized placeholder, without changing the signal.
func (s IconSelect) View(selected *ui.Signal[string]) ui.Element {
	if selected == nil {
		selected = ui.NewSignal("")
	}
	c := ui.Current()
	t := uikit.Theme(c)
	size := c.Size()
	sel := ui.SelectBase(selected)
	valueLabel := func() string {
		if o, ok := s.option(selected.Get()); ok {
			return FirstOf(o.Short, o.Label)
		}
		return FirstOf(s.Texts.NoSelection, "Select…")
	}
	b := sel.Trigger.Key(s.Key).Label(s.Label).Value(valueLabel).Style(
		style.Padding(uikit.Px(t, 6), uikit.Px(t, theme.Sp3)), style.Gap(uikit.Px(t, 6)),
		style.Align(style.Center), style.MinWidth(0), style.Shrink(1),
		style.Radius(uikit.Px(t, theme.RadiusControl)), style.Background(style.Palette.Surface),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Hover(style.Background(style.Palette.SurfaceHover)), style.Pressed(style.Background(style.Palette.SurfacePressed)),
	)
	if s.Width > 0 {
		b.Style(style.Width(uikit.Px(t, s.Width)))
	}
	b.Children(func() {
		if !s.NoIcons {
			ui.Dynamic(func() {
				o, _ := s.option(selected.Get())
				iconSquare(o.Icon, uikit.Px(t, 16))
			})
		}
		ui.Text(valueLabel).Style(style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Grow(1))
		drawIcon(arrowIcon, uikit.Px(t, 16), style.Palette.TextMuted)
	})
	if s.OnChange != nil {
		b.OnChange(func() { s.OnChange(selected.Peek()) })
	}
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			style.Padding(uikit.Px(t, theme.Sp1)), style.Gap(uikit.Px(t, theme.Sp1)),
			style.Radius(uikit.Px(t, theme.RadiusPopover)), style.Background(style.Palette.Background),
			style.BorderWidth(1), style.BorderColor(style.Palette.Border),
			style.Shadow(style.BoxShadow{Y: 6, Blur: 24, Color: style.RGBA(0, 0, 0, 0.22)}),
			style.Dynamic(func() style.Attr {
				room := max(size.Get().Width-uikit.Px(t, theme.Sp4), 0)
				return style.Of(style.MinWidth(min(uikit.Px(t, max(s.Width, 200)), room)), style.MaxWidth(room))
			}),
		)
		threshold := s.SearchFrom
		if threshold == 0 {
			threshold = 9
		}
		var query *ui.Signal[string]
		if threshold > 0 && len(s.Options) >= threshold {
			query = ui.NewSignal("")
			label := FirstOf(s.Texts.Search, "Search options")
			field := ui.SearchField(query).Placeholder(label)
			field.Key("search").Label(label).AutoFocus()
			if s.Typing != nil {
				typing := false
				setTyping := func(focused bool) {
					if focused != typing {
						typing = focused
						s.Typing(focused)
					}
				}
				field.OnFocus(setTyping)
				ui.OnCleanup(func() { setTyping(false) })
			}
		}
		matches := func() []int {
			if query == nil {
				return s.matching("")
			}
			return s.matching(query.Get())
		}
		// The scroll container and matching option rows keep their owners while
		// the query narrows or widens the results.
		ui.ScrollView().Key("options").Style(style.Dynamic(func() style.Attr {
			h := size.Get().Height
			return style.MaxHeight(min(h/2, uikit.Px(t, 320)))
		})).Children(func() {
			ui.Column().Children(func() {
				if query != nil {
					filtered := ui.NewMemoFunc(matches, slices.Equal[[]int])
					ui.For(filtered, optionIndex, func(i int) { s.item(sel, t, selected, s.Options[i]) })
					ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() { s.empty(t) })
				} else if len(s.Options) == 0 {
					s.empty(t)
				} else {
					for _, o := range s.Options {
						s.item(sel, t, selected, o)
					}
				}
			})
		})
	})
	return b
}

func optionIndex(i int) int { return i }

func (s IconSelect) item(sel *ui.SelectParts[string], t *ui.Theme, selected *ui.Signal[string], o IconOption) {
	sel.Item(o.ID).Key(o.ID).Label(o.Label).Description(o.Detail).Style(
		style.Padding(uikit.Px(t, 6), uikit.Px(t, theme.Sp2)), style.Gap(uikit.Px(t, theme.Sp2)),
		style.Align(style.Center), style.Radius(uikit.Px(t, theme.RadiusControl)),
		style.Checked(style.Background(style.Palette.Surface)),
		style.Hover(style.Background(style.Palette.SurfaceHover)), style.Focused(style.Background(style.Palette.SurfacePressed)),
	).Children(func() {
		if !s.NoIcons {
			iconSquare(o.Icon, uikit.Px(t, 18))
		}
		ui.Text(o.Label).Style(style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Grow(1))
		if o.Detail != "" {
			ui.Text(o.Detail).Style(style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0),
				style.FontSize(uikit.Px(t, theme.FsCaption)), style.TextColor(style.Palette.TextMuted))
		}
		iconSquare(func(size float32) {
			ui.Show(func() bool { return selected.Get() == o.ID }, func() {
				drawIcon(checkIcon, size, style.Palette.Accent)
			})
		}, uikit.Px(t, 14))
	})
}

func (s IconSelect) empty(t *ui.Theme) {
	ui.Text(FirstOf(s.Texts.NoMatches, "No options match.")).Style(style.Padding(uikit.Px(t, theme.Sp2)),
		style.TextColor(style.Palette.TextMuted), style.FontSize(uikit.Px(t, theme.FsCaption)))
}

func iconSquare(render func(size float32), size float32) {
	ui.Column().Style(style.Width(size), style.Height(size), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() {
		if render != nil {
			render(size)
		}
	})
}

func (s IconSelect) option(id string) (IconOption, bool) {
	for _, o := range s.Options {
		if o.ID == id {
			return o, true
		}
	}
	return IconOption{}, false
}

func (s IconSelect) matching(query string) []int {
	query = strings.ToLower(strings.TrimSpace(query))
	var matches []int
	for i, o := range s.Options {
		if query == "" || matchesOption(o, query) {
			matches = append(matches, i)
		}
	}
	return matches
}

func matchesOption(o IconOption, query string) bool {
	for _, s := range [...]string{o.Label, o.Short, o.Detail, o.ID} {
		if strings.Contains(strings.ToLower(s), query) {
			return true
		}
	}
	return false
}
