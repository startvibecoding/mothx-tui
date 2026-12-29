package ansi

import (
	"strconv"
	"strings"
)

// LineStyles tracks SGR sequences and OSC 8 links across wrapped rows.
// Its zero value starts in the terminal's default style.
type LineStyles struct {
	sgr    [12]string
	active bool
	link   string
}

// WriteLine makes one row independently printable. A nil output consumes
// style changes on a visually blank row without writing padding.
func (s *LineStyles) WriteLine(out *strings.Builder, line string) {
	if out != nil {
		if s.active {
			for _, seq := range s.sgr {
				out.WriteString(seq)
			}
		}
		out.WriteString(s.link)
		out.WriteString(line)
	}
	for {
		i := strings.IndexByte(line, '\x1b')
		if i < 0 {
			break
		}
		line = line[i:]
		n := escapeLen(line)
		if n == 0 {
			break
		}
		seq := line[:n]
		line = line[n:]
		switch {
		case strings.HasPrefix(seq, "\x1b[") && strings.HasSuffix(seq, "m"):
			s.updateSGR(seq)
		case strings.HasPrefix(seq, "\x1b]8;"):
			body := strings.TrimSuffix(strings.TrimSuffix(seq[4:], "\x07"), "\x1b\\")
			_, url, ok := strings.Cut(body, ";")
			if ok && url != "" {
				s.link = seq
			} else {
				s.link = ""
			}
		}
	}
	if out != nil {
		if s.link != "" {
			out.WriteString("\x1b]8;;\x1b\\")
		}
		if s.active {
			out.WriteString("\x1b[0m")
		}
	}
}

// Keep only the current value of each attribute. Replaying every color
// change since the last reset would make long logs grow quadratically.
func (s *LineStyles) updateSGR(seq string) {
	body := seq[2 : len(seq)-1]
	for {
		param, rest, more := strings.Cut(body, ";")
		code, _, _ := strings.Cut(param, ":")
		n, err := strconv.Atoi(code)
		if code == "" {
			n = 0
		} else if err != nil {
			return
		}
		if (n == 38 || n == 48 || n == 58) && param == code && more {
			mode, _, _ := strings.Cut(rest, ";")
			fields := 2 // indexed color: 5;index
			if mode == "2" {
				fields = 4
			} // RGB: 2;r;g;b
			for range fields {
				if !more {
					return
				}
				_, rest, more = strings.Cut(rest, ";")
			}
			param = body[:len(body)-len(rest)]
			param = strings.TrimSuffix(param, ";")
		}
		value := seq
		if len(param)+3 != len(seq) {
			value = "\x1b[" + param + "m"
		}
		switch {
		case n == 0:
			clear(s.sgr[:])
		case n >= 1 && n <= 9:
			s.sgr[n-1] = value
		case n == 22:
			s.sgr[0], s.sgr[1] = "", ""
		case n == 25:
			s.sgr[4], s.sgr[5] = "", ""
		case n >= 23 && n <= 29:
			s.sgr[n-21] = ""
		case n >= 30 && n <= 38 || n >= 90 && n <= 97:
			s.sgr[9] = value
		case n >= 40 && n <= 48 || n >= 100 && n <= 107:
			s.sgr[10] = value
		case n == 58:
			s.sgr[11] = value
		case n == 39 || n == 49 || n == 59:
			s.sgr[9+(n-39)/10] = ""
		}
		if !more {
			break
		}
		body = rest
	}
	s.active = s.sgr != [12]string{}
}
