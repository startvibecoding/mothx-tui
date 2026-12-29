package renderutil

import (
	"strings"

	"github.com/startvibecoding/GoStreamingMarkdown/gsm"
	"github.com/startvibecoding/agentui/ansi"
)

const (
	minMarkdownStyleWrap = 80
	maxMarkdownStyleWrap = 160
)

// MarkdownStyleWrapWidth keeps the Markdown renderer from wrapping at tiny
// viewport widths while avoiding huge padded intermediate strings. Final
// viewport wrapping should still be handled by WrapANSI.
func MarkdownStyleWrapWidth(contentWidth int) int {
	if contentWidth < minMarkdownStyleWrap {
		return minMarkdownStyleWrap
	}
	if contentWidth > maxMarkdownStyleWrap {
		return maxMarkdownStyleWrap
	}
	return contentWidth
}

// MarkdownRenderer renders Markdown to terminal ANSI output using
// GoStreamingMarkdown, the same streaming renderer used by vibecoding.
type MarkdownRenderer struct {
	contentWidth          int
	stream                *gsm.Stream
	lastRaw, lastOutput   string
	prefixBytes           int
	prefix, wrappedPrefix string
	wrappedBytes          int
}

// NewMarkdownRenderer returns a Markdown renderer configured for the given
// terminal content width.
func NewMarkdownRenderer(contentWidth int) *MarkdownRenderer {
	r := &MarkdownRenderer{}
	r.SetWidth(contentWidth)
	return r
}

// SetWidth updates the terminal content width and recreates the underlying
// stream when the bounded Markdown style width changes.
func (r *MarkdownRenderer) SetWidth(contentWidth int) {
	styleWidth := MarkdownStyleWrapWidth(contentWidth)
	if contentWidth != r.contentWidth {
		r.wrappedPrefix = ""
		r.wrappedBytes = 0
	}
	if r.stream != nil && MarkdownStyleWrapWidth(r.contentWidth) == styleWidth {
		r.contentWidth = contentWidth
		return
	}
	r.contentWidth = contentWidth
	r.lastRaw, r.lastOutput = "", ""
	r.prefixBytes, r.prefix = 0, ""
	theme := gsm.DefaultTheme()
	theme.LineSpacing = 0
	r.stream = gsm.NewStream(styleWidth, theme)
}

// Render converts raw Markdown to ANSI terminal output and trims visually blank
// leading/trailing lines. Call WrapANSI on the result for the final viewport
// width when contentWidth is smaller than MarkdownStyleWrapWidth.
func (r *MarkdownRenderer) Render(raw string) string {
	if r == nil {
		return ""
	}
	if r.stream == nil {
		r.SetWidth(r.contentWidth)
	}
	if raw == r.lastRaw {
		return r.lastOutput
	}
	if !strings.HasPrefix(raw, r.lastRaw) {
		r.prefixBytes, r.prefix, r.wrappedPrefix = 0, "", ""
		r.wrappedBytes = 0
	}
	tail := raw[r.prefixBytes:]
	if end := stableMarkdownEnd(tail); end > 0 {
		// Speculative emphasis and partial-table handling apply only to
		// the last block. Preserve separators until both parts are joined.
		theme := gsm.DefaultTheme()
		theme.LineSpacing = 0
		r.prefix += gsm.Render(tail[:end], MarkdownStyleWrapWidth(r.contentWidth), theme)
		r.prefixBytes += end
		tail = tail[end:]
	}
	r.stream.Update(tail)
	r.lastRaw = raw
	r.lastOutput = TrimANSIBlankLines(r.prefix + r.stream.Output())
	return r.lastOutput
}

// RenderWrapped renders accumulated Markdown and fits it to the current viewport.
func (r *MarkdownRenderer) RenderWrapped(raw string) string {
	if r == nil {
		return ""
	}
	output := r.Render(raw)
	if r.contentWidth <= 0 || r.prefix == "" || !strings.HasPrefix(output, r.prefix) ||
		!strings.HasSuffix(r.prefix, "\n") || strings.ContainsRune(raw[:r.prefixBytes], '\x1b') {
		return WrapANSI(output, r.contentWidth)
	}
	if r.wrappedBytes < len(r.prefix) {
		r.wrappedPrefix += WrapANSI(r.prefix[r.wrappedBytes:], r.contentWidth)
		r.wrappedBytes = len(r.prefix)
	}
	return r.wrappedPrefix + WrapANSI(output[len(r.prefix):], r.contentWidth)
}

// RenderMarkdown renders raw Markdown once using a renderer sized for
// contentWidth.
func RenderMarkdown(raw string, contentWidth int) string {
	theme := gsm.DefaultTheme()
	theme.LineSpacing = 0
	return TrimANSIBlankLines(gsm.RenderWithStreamOption(raw, MarkdownStyleWrapWidth(contentWidth), theme))
}

// TrimANSIBlankLines removes leading and trailing lines that are visually
// blank after ANSI escape sequences are ignored.
func TrimANSIBlankLines(s string) string {
	for len(s) > 0 {
		line, rest, _ := strings.Cut(s, "\n")
		if !ansi.IsBlank(line) {
			break
		}
		s = rest
	}
	for len(s) > 0 {
		idx := strings.LastIndexByte(s, '\n')
		if idx < 0 || !ansi.IsBlank(s[idx+1:]) {
			break
		}
		s = s[:idx]
	}
	return s
}

// LooksLikeMarkdown reports whether s contains Markdown that benefits from a
// terminal renderer. Plain prose stays on the text wrapping path so long URLs
// and ordinary sentences are not reformatted unnecessarily.
func LooksLikeMarkdown(s string) bool {
	if strings.Contains(s, "```") || strings.Contains(s, "~~~") || strings.Contains(s, "`") {
		return true
	}
	for line := range strings.SplitSeq(s, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		switch {
		case isMarkdownHeading(trimmed):
			return true
		case strings.HasPrefix(trimmed, "> "):
			return true
		case strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "+ "):
			return true
		case isOrderedMarkdownList(trimmed):
			return true
		case strings.HasPrefix(trimmed, "|") && strings.Count(trimmed, "|") >= 2:
			return true
		case strings.Contains(trimmed, "**") || strings.Contains(trimmed, "__"):
			return true
		case hasMarkdownEmphasis(trimmed):
			return true
		}
	}
	return false
}

func hasMarkdownEmphasis(s string) bool {
	return hasDelimitedMarkdownSpan(s, '*') || hasDelimitedMarkdownSpan(s, '_')
}

func hasDelimitedMarkdownSpan(s string, delim rune) bool {
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		if runes[i] != delim {
			continue
		}
		if i+1 < len(runes) && runes[i+1] == delim {
			i++
			continue
		}
		for j := i + 1; j < len(runes); j++ {
			if runes[j] == delim {
				return j > i+1
			}
		}
	}
	return false
}

func isMarkdownHeading(s string) bool {
	i := 0
	for i < len(s) && s[i] == '#' {
		i++
	}
	return i > 0 && i <= 6 && i < len(s) && isMarkdownSpace(s[i])
}

func isOrderedMarkdownList(s string) bool {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i > 0 && i+1 < len(s) && s[i] == '.' && isMarkdownSpace(s[i+1])
}

func isMarkdownSpace(b byte) bool {
	return b == ' ' || b == '\t'
}
