package ansi

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// Strip removes ANSI escape sequences from s.
func Strip(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			if n := escapeLen(s[i:]); n > 0 {
				i += n
				continue
			}
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && n == 1 {
			i++
			continue
		}
		b.WriteRune(r)
		i += n
	}
	return b.String()
}

// StringWidth returns the terminal display width of s in cells. ANSI escape
// sequences are zero-width.
func StringWidth(s string) int {
	width := 0
	for len(s) > 0 {
		if n := escapeLen(s); n > 0 {
			s = s[n:]
			continue
		}
		n, cells := clusterSize(s)
		width += cells
		s = s[n:]
	}
	return width
}

// clusterSize returns the byte length and cell width of the first grapheme.
// An ASCII base may be followed by a non-ASCII combining mark.
func clusterSize(s string) (int, int) {
	if s[0] < utf8.RuneSelf && (len(s) == 1 || s[1] < utf8.RuneSelf) {
		return 1, RuneWidth(rune(s[0]))
	}
	// Box drawing runs dominate Markdown tables and code block borders.
	// Keep the final glyph on the grapheme path before a possible modifier.
	if isBoxDrawing(s) {
		rest := s[3:]
		if len(rest) == 0 || rest[0] < utf8.RuneSelf || isBoxDrawing(rest) {
			return 3, 1
		}
	}
	cluster, _, cells, _ := uniseg.FirstGraphemeClusterInString(s, -1)
	if len(cluster) == 1 {
		if s[0] >= utf8.RuneSelf {
			return 1, 0
		}
		return 1, RuneWidth(rune(s[0]))
	}
	if strings.HasSuffix(cluster, "\ufe0f\u20e3") {
		cells = 2
	}
	return len(cluster), cells
}

func isBoxDrawing(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return r >= '─' && r <= '╿'
}

// Height returns the number of terminal rows occupied by s before wrapping.
func Height(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

// RuneWidth returns the display width of one rune in terminal cells.
func RuneWidth(r rune) int {
	switch {
	case r == '\t':
		return 4
	case r < 0x20 || r == 0x7f:
		return 0
	case r < utf8.RuneSelf:
		return 1
	default:
		return uniseg.StringWidth(string(r))
	}
}

// Truncate shortens s to maxWidth cells and appends suffix when truncation
// occurs. ANSI escapes are preserved as zero-width bytes.
func Truncate(s string, maxWidth int, suffix string) string {
	if maxWidth <= 0 {
		return ""
	}
	if StringWidth(s) <= maxWidth {
		return s
	}
	suffixW := StringWidth(suffix)
	if suffixW >= maxWidth {
		return truncateCells(suffix, maxWidth)
	}
	return truncateCells(s, maxWidth-suffixW) + suffix
}

func truncateCells(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	var b strings.Builder
	w := 0
	styled := false
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			if n := escapeLen(s[i:]); n > 0 {
				seq := s[i : i+n]
				if strings.HasPrefix(seq, "\x1b[") && strings.HasSuffix(seq, "m") {
					styled = seq != "\x1b[0m" && seq != "\x1b[m"
				}
				b.WriteString(seq)
				i += n
				continue
			}
		}
		n, rw := clusterSize(s[i:])
		if w+rw > maxWidth {
			if styled {
				b.WriteString("\x1b[0m")
			}
			break
		}
		b.WriteString(s[i : i+n])
		w += rw
		i += n
	}
	return b.String()
}

// Hardwrap wraps each input line to width cells. ANSI escapes are preserved.
func Hardwrap(s string, width int, preserveSpace bool) string {
	return wrap(s, width, "", preserveSpace)
}

// Wrap wraps each input line to width cells, preferring breakpoints when
// possible. The breakpoints string contains runes that are allowed break sites.
func Wrap(s string, width int, breakpoints string) string {
	return wrap(s, width, "-"+breakpoints, false)
}

func wrap(s string, width int, breakpoints string, preserveSpace bool) string {
	if width <= 0 || s == "" {
		return s
	}
	var out []string
	for _, line := range strings.Split(s, "\n") {
		out = append(out, wrapLine(line, width, breakpoints, preserveSpace)...)
	}
	return strings.Join(out, "\n")
}

func wrapLine(s string, width int, breakpoints string, preserveSpace bool) []string {
	if StringWidth(s) <= width {
		if preserveSpace {
			return []string{s}
		}
		return []string{TrimRightSpace(s)}
	}

	var lines []string
	var b strings.Builder
	lineW := 0
	lastBreakByte := -1
	lastBreakOut := -1
	raw := s

	for i := 0; i < len(raw); {
		if raw[i] == 0x1b {
			if n := escapeLen(raw[i:]); n > 0 {
				b.WriteString(raw[i : i+n])
				i += n
				continue
			}
		}
		r, _ := utf8.DecodeRuneInString(raw[i:])
		n, rw := clusterSize(raw[i:])
		if r == utf8.RuneError && n == 1 {
			i++
			continue
		}
		if lineW+rw > width && lineW > 0 {
			if lastBreakByte >= 0 && lastBreakOut > 0 {
				line := b.String()[:lastBreakOut]
				if !preserveSpace {
					line = TrimRightSpace(line)
				}
				lines = append(lines, line)
				i = lastBreakByte
				if !preserveSpace {
					for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t') {
						i++
					}
				}
				b.Reset()
				lineW = 0
				lastBreakByte, lastBreakOut = -1, -1
				continue
			}
			line := b.String()
			if !preserveSpace {
				line = TrimRightSpace(line)
			}
			lines = append(lines, line)
			b.Reset()
			lineW = 0
			lastBreakByte = -1
			lastBreakOut = -1
			if unicode.IsSpace(r) && !preserveSpace {
				i += n
			}
			continue
		}
		if strings.ContainsRune(breakpoints, r) || unicode.IsSpace(r) {
			lastBreakByte = i + n
			lastBreakOut = b.Len() + n
		}
		b.WriteString(raw[i : i+n])
		lineW += rw
		i += n
	}
	if b.Len() > 0 {
		line := b.String()
		if !preserveSpace {
			line = TrimRightSpace(line)
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

// TrimRightSpace removes trailing ASCII spaces and tabs while retaining
// escape sequences in the padding, including style and hyperlink resets.
func TrimRightSpace(s string) string {
	s = strings.TrimRight(s, " \t")
	if !strings.ContainsAny(s, " \t") || !strings.ContainsRune(s, '\x1b') {
		return s
	}
	last := 0
	for i := 0; i < len(s); {
		if n := escapeLen(s[i:]); n > 0 {
			i += n
			continue
		}
		if s[i] != ' ' && s[i] != '\t' {
			last = i + 1
		}
		i++
	}
	tail := s[last:]
	if !strings.ContainsAny(tail, " \t") {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	out.WriteString(s[:last])
	for len(tail) > 0 {
		if n := escapeLen(tail); n > 0 {
			out.WriteString(tail[:n])
			tail = tail[n:]
		} else {
			tail = tail[1:]
		}
	}
	return out.String()
}

// IsBlank reports whether all visible characters are whitespace.
func IsBlank(s string) bool {
	for len(s) > 0 {
		if n := escapeLen(s); n > 0 {
			s = s[n:]
			continue
		}
		r, n := utf8.DecodeRuneInString(s)
		if !unicode.IsSpace(r) {
			return false
		}
		s = s[n:]
	}
	return true
}

func escapeLen(s string) int {
	if len(s) < 2 || s[0] != 0x1b {
		return 0
	}
	switch s[1] {
	case '[':
		for i := 2; i < len(s); i++ {
			if s[i] >= 0x40 && s[i] <= 0x7e {
				return i + 1
			}
		}
	case ']':
		for i := 2; i < len(s); i++ {
			if s[i] == 0x07 {
				return i + 1
			}
			if i+1 < len(s) && s[i] == 0x1b && s[i+1] == '\\' {
				return i + 2
			}
		}
	case '(', ')', '*', '+', '-', '.', '/':
		if len(s) >= 3 {
			return 3
		}
	default:
		return 2
	}
	return 0
}
