package renderutil

import (
	"strings"

	"github.com/startvibecoding/mothx-tui/ansi"
)

const pathBreakpoints = "/"

// VisibleWidth returns the terminal cell width of s after normalizing tabs.
// ANSI escape sequences are zero-width.
func VisibleWidth(s string) int {
	if s == "" {
		return 0
	}
	return ansi.StringWidth(normalizeTabs(s))
}

// StripANSI removes ANSI escape sequences from s.
func StripANSI(s string) string {
	return ansi.Strip(s)
}

// WrapANSI wraps styled text to width cells. It preserves ANSI escape
// sequences, accounts for grapheme/CJK widths, and prefers slash boundaries so
// paths remain readable in narrow terminal viewports.
func WrapANSI(text string, width int) string {
	return wrapWith(text, width, func(line string) string {
		return ansi.Wrap(line, width, pathBreakpoints)
	})
}

// WrapPlainText wraps raw model text to width cells without Markdown or
// path-specific token handling.
func WrapPlainText(text string, width int) string {
	return wrapWith(text, width, func(line string) string {
		return ansi.Hardwrap(line, width, false)
	})
}

func wrapWith(text string, width int, wrapLine func(string) string) string {
	if width <= 0 || text == "" {
		return text
	}
	var wrapped strings.Builder
	wrapped.Grow(len(text))
	var styles ansi.LineStyles
	first := true
	for line := range strings.SplitSeq(normalizeTabs(text), "\n") {
		if !first {
			wrapped.WriteByte('\n')
		}
		first = false
		line = ansi.TrimRightSpace(line)
		if ansi.StringWidth(line) > width {
			line = wrapLine(line)
		}
		wrote := false
		for part := range strings.SplitSeq(line, "\n") {
			if ansi.IsBlank(part) {
				styles.WriteLine(nil, part)
				continue
			}
			if wrote {
				wrapped.WriteByte('\n')
			}
			styles.WriteLine(&wrapped, part)
			wrote = true
		}
	}
	return wrapped.String()
}

func normalizeTabs(s string) string {
	return strings.ReplaceAll(s, "\t", "   ")
}
