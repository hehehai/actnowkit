package widgets

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// FormatTexts adapts display formats to the caller's translator. Nil fields
// use the built-in English defaults. Format receives a printf-style source
// message, Plural receives both source forms, and DateTime formats old dates.
type FormatTexts struct {
	Format   func(message string, args ...any) string
	Plural   func(n int, one, other string, args ...any) string
	DateTime func(time.Time) string
}

func formatTexts(texts []FormatTexts) FormatTexts {
	if len(texts) != 0 {
		return texts[0]
	}
	return FormatTexts{}
}

func (t FormatTexts) format(message string, args ...any) string {
	if t.Format != nil {
		return t.Format(message, args...)
	}
	return fmt.Sprintf(message, args...)
}

func (t FormatTexts) plural(n int, one, other string) string {
	if t.Plural != nil {
		return t.Plural(n, one, other, n)
	}
	if n == 1 {
		return t.format(one, n)
	}
	return t.format(other, n)
}

// HumanBytes formats a size in decimal units, for example "840 KB".
// Negative sizes display as zero.
func HumanBytes(n int64, texts ...FormatTexts) string {
	t := formatTexts(texts)
	switch {
	case n >= 1e9:
		return t.format("%.1f GB", float64(n)/1e9)
	case n >= 1e6:
		return t.format("%.1f MB", float64(n)/1e6)
	case n >= 1e3:
		return t.format("%.0f KB", float64(n)/1e3)
	default:
		return t.format("%d B", max(n, 0))
	}
}

// ShortPath replaces the user's home path prefix with ~. Relative paths and
// absolute paths outside the home are unchanged.
func ShortPath(path string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return shortPath(path, home)
}

func shortPath(path, home string) string {
	if !filepath.IsAbs(path) || !filepath.IsAbs(home) {
		return path
	}
	rel, err := filepath.Rel(home, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return path
	}
	if rel == "." {
		return "~"
	}
	return "~" + string(filepath.Separator) + rel
}

// FirstOf returns the first nonempty string, or an empty string.
func FirstOf(xs ...string) string {
	for _, s := range xs {
		if s != "" {
			return s
		}
	}
	return ""
}

// OrDash displays an em dash if s is empty.
func OrDash(s string, texts ...FormatTexts) string {
	if s != "" {
		return s
	}
	return formatTexts(texts).format("—")
}

// Itoa converts an int to its decimal string.
func Itoa(n int) string { return strconv.Itoa(n) }

// TruncMiddle shortens s to at most n Unicode code points, keeping its ends
// and inserting an ellipsis. A nonpositive limit gives an empty string.
func TruncMiddle(s string, n int) string {
	if n <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	left, right := n/2, (n-1)/2
	return string(runes[:left]) + "…" + string(runes[len(runes)-right:])
}

// FormatDuration writes a rounded duration, for example "1 h 05 min".
func FormatDuration(seconds float64, texts ...FormatTexts) string {
	t := formatTexts(texts)
	s := wholeSeconds(seconds, true)
	switch {
	case s < 60:
		return t.format("%d s", s)
	case s < 3600:
		if s%60 == 0 {
			return t.format("%d min", s/60)
		}
		return t.format("%d min %d s", s/60, s%60)
	default:
		return t.format("%d h %02d min", s/3600, s/60%60)
	}
}

// TimeAgo reports how long ago at was using the wall clock.
func TimeAgo(at time.Time, texts ...FormatTexts) string {
	return TimeAgoAt(at, time.Now(), texts...)
}

// TimeAgoAt is TimeAgo with an explicit reference time. Times less than a
// minute old (or in the future) show "just now"; after 24 hours, use a date.
func TimeAgoAt(at, now time.Time, texts ...FormatTexts) string {
	t := formatTexts(texts)
	switch d := now.Sub(at); {
	case d < time.Minute:
		return t.format("just now")
	case d < time.Hour:
		return t.plural(int(d/time.Minute), "%d minute ago", "%d minutes ago")
	case d < 24*time.Hour:
		return t.plural(int(d/time.Hour), "%d hour ago", "%d hours ago")
	default:
		if t.DateTime != nil {
			return t.DateTime(at)
		}
		return at.Format("Jan 2, 2006, 3:04 PM")
	}
}

// ClockDuration formats a rounded length as a clock, for example "1:02:03".
func ClockDuration(seconds float64, texts ...FormatTexts) string {
	return clock(wholeSeconds(seconds, true), formatTexts(texts))
}

// ClockAt formats a playback position as a clock, truncating the fraction.
func ClockAt(seconds float64, texts ...FormatTexts) string {
	return clock(wholeSeconds(seconds, false), formatTexts(texts))
}

func clock(s int64, t FormatTexts) string {
	if s >= 3600 {
		return t.format("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return t.format("%d:%02d", s/60, s%60)
}

func wholeSeconds(seconds float64, round bool) int64 {
	if !(seconds > 0) { // includes NaN
		return 0
	}
	if round {
		seconds = math.Round(seconds)
	}
	return int64(min(seconds, math.MaxInt32))
}
