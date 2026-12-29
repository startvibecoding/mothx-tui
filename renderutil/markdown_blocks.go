package renderutil

import "strings"

// stableMarkdownEnd returns a byte offset after a blank line, once the
// next block has enough text to rule out continuation of the previous one.
func stableMarkdownEnd(raw string) int {
	end := 0
	blank := false
	var fence string
	for offset := 0; offset < len(raw); {
		line, rest, complete := strings.Cut(raw[offset:], "\n")
		line = strings.TrimSuffix(line, "\r")
		trimmed := strings.TrimSpace(line)
		if strings.ContainsAny(line, "\r\ufeff") {
			return end
		}
		if fence != "" {
			if strings.HasPrefix(strings.TrimLeft(line, " \t"), fence) && strings.Trim(trimmed, fence[:1]) == "" {
				fence = ""
			}
		} else if trimmed == "" {
			blank = true
		} else {
			// A later math delimiter can reinterpret several paragraphs.
			if strings.HasPrefix(trimmed, "$$") || strings.HasPrefix(trimmed, "\\[") {
				return end
			}
			if blank && startsIndependentBlock(line) {
				end = offset
			}
			blank = false
			if strings.HasPrefix(trimmed, "~~~") || strings.HasPrefix(trimmed, "```") {
				if !strings.HasPrefix(strings.TrimLeft(line, " "), trimmed) || strings.Contains(trimmed, "|") {
					return end
				}
				n := len(trimmed) - len(strings.TrimLeft(trimmed, trimmed[:1]))
				fence = trimmed[:n]
			}
		}
		if !complete {
			break
		}
		offset = len(raw) - len(rest)
	}
	return end
}

// Lists, quotes and indented code may continue after a blank line. A digit
// or a lone bullet in a partial frame could still become a list marker.
func startsIndependentBlock(line string) bool {
	switch line[0] {
	case ' ', '\t', '>', '-', '+', '*':
		return false
	}
	return line[0] < '0' || line[0] > '9'
}
