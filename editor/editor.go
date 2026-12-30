package editor

import (
	"strings"
	"unicode/utf8"

	"github.com/rivo/uniseg"

	"github.com/startvibecoding/mothx-tui"
	"github.com/startvibecoding/mothx-tui/ansi"
	"github.com/startvibecoding/mothx-tui/style"
)

// SubmitMsg is returned when Enter submits the current input.
type SubmitMsg struct{}

// Model is a multi-line text editor. Enter submits; Alt+Enter and Ctrl+J
// insert newlines.
type Model struct {
	buf         *buffer
	focus       bool
	cursorOn    bool
	width       int
	maxLines    int
	placeholder string
	prompt      string
	style       style.Style
	cursorStyle style.Style
}

func New(width int) Model {
	return Model{
		buf:         newBuffer(),
		focus:       true,
		cursorOn:    true,
		width:       width,
		maxLines:    5,
		placeholder: "Type a message...",
		style:       style.New().Background(style.Color("236")).Padding(0, 1),
		cursorStyle: style.New().Background(style.Color("236")).Reverse(true),
	}
}

func (m Model) Init() mothxui.Cmd { return nil }
func (m Model) Focus() Model      { m.focus = true; m.cursorOn = true; return m }
func (m Model) Blur() Model       { m.focus = false; return m }
func (m Model) Focused() bool     { return m.focus }
func (m Model) Value() string     { return m.readBuffer().Value() }

func (m Model) SetValue(text string) Model {
	m = m.withBufferCopy()
	m.buf.SetValue(text)
	return m
}

func (m Model) Reset() Model {
	m = m.withBufferCopy()
	m.buf.Reset()
	return m
}

func (m Model) SetWidth(w int) Model               { m.width = w; return m }
func (m Model) SetMaxLines(n int) Model            { m.maxLines = n; return m }
func (m Model) SetPlaceholder(s string) Model      { m.placeholder = s; return m }
func (m Model) Placeholder() string                { return m.placeholder }
func (m Model) SetPrompt(s string) Model           { m.prompt = s; return m }
func (m Model) SetStyle(s style.Style) Model       { m.style = s; return m }
func (m Model) SetCursorStyle(s style.Style) Model { m.cursorStyle = s; return m }
func (m Model) LineCount() int                     { return m.readBuffer().LineCount() }
func (m Model) CursorPos() (int, int)              { return m.readBuffer().CursorPos() }

func (m Model) CursorEnd() Model {
	m = m.withBufferCopy()
	m.buf.MoveEndAll()
	return m
}

func (m Model) InsertString(s string) Model {
	m = m.withBufferCopy()
	m.buf.InsertString(s)
	return m
}

func (m Model) AtFirstLine() bool {
	line, _ := m.readBuffer().CursorPos()
	return line == 0
}

func (m Model) AtLastLine() bool {
	buf := m.readBuffer()
	line, _ := buf.CursorPos()
	return line >= buf.LineCount()-1
}

func (m Model) Update(msg mothxui.Msg) (Model, mothxui.Cmd) {
	if !m.focus {
		return m, nil
	}
	key, ok := msg.(mothxui.KeyMsg)
	if !ok {
		return m, nil
	}
	return m.handleKey(key)
}

func (m Model) handleKey(msg mothxui.KeyMsg) (Model, mothxui.Cmd) {
	if msg.Type == mothxui.KeyEnter && msg.Alt {
		m = m.withBufferCopy()
		m.buf.InsertNewline()
		return m, nil
	}
	switch msg.Type {
	case mothxui.KeyEnter:
		return m, func() mothxui.Msg { return SubmitMsg{} }
	case mothxui.KeyCtrlJ:
		m = m.withBufferCopy()
		m.buf.InsertNewline()
	case mothxui.KeyBackspace, mothxui.KeyCtrlH:
		m = m.withBufferCopy()
		m.buf.DeleteBack()
	case mothxui.KeyDelete:
		m = m.withBufferCopy()
		m.buf.DeleteForward()
	case mothxui.KeyLeft:
		m = m.withBufferCopy()
		if msg.Alt {
			m.buf.MoveWordLeft()
		} else {
			m.buf.MoveLeft()
		}
	case mothxui.KeyRight:
		m = m.withBufferCopy()
		if msg.Alt {
			m.buf.MoveWordRight()
		} else {
			m.buf.MoveRight()
		}
	case mothxui.KeyCtrlLeft:
		m = m.withBufferCopy()
		m.buf.MoveWordLeft()
	case mothxui.KeyCtrlRight:
		m = m.withBufferCopy()
		m.buf.MoveWordRight()
	case mothxui.KeyUp:
		m = m.withBufferCopy()
		m.buf.MoveUp()
	case mothxui.KeyDown:
		m = m.withBufferCopy()
		m.buf.MoveDown()
	case mothxui.KeyHome, mothxui.KeyCtrlA:
		m = m.withBufferCopy()
		m.buf.MoveHome()
	case mothxui.KeyEnd, mothxui.KeyCtrlE:
		m = m.withBufferCopy()
		m.buf.MoveEnd()
	case mothxui.KeyCtrlK:
		m = m.withBufferCopy()
		m.buf.DeleteToLineEnd()
	case mothxui.KeyCtrlU:
		m = m.withBufferCopy()
		m.buf.DeleteToLineStart()
	case mothxui.KeyCtrlW:
		m = m.withBufferCopy()
		m.buf.DeleteWordBack()
	case mothxui.KeyRunes:
		m = m.withBufferCopy()
		for _, r := range msg.Runes {
			if r == '\n' {
				m.buf.InsertNewline()
			} else {
				m.buf.InsertRune(r)
			}
		}
	case mothxui.KeySpace:
		m = m.withBufferCopy()
		m.buf.InsertRune(' ')
	case mothxui.KeyTab:
		m = m.withBufferCopy()
		m.buf.InsertString("  ")
	}
	return m, nil
}

func (m Model) View() string {
	promptW := ansi.StringWidth(m.prompt)
	contentW := m.width - m.style.GetHorizontalFrameSize()
	if contentW < 1 {
		contentW = 1
	}
	availW := contentW - promptW
	if availW < 1 {
		availW = 1
	}

	buf := m.readBuffer()
	text := buf.Value()
	isEmpty := text == ""
	var displayLines []displayLine
	switch {
	case isEmpty && !m.focus:
		displayLines = []displayLine{{text: ""}}
	case isEmpty:
		displayLines = []displayLine{{text: m.renderEmptyLine(availW)}}
	default:
		displayLines = m.buildDisplayLines(availW)
	}

	maxVis := m.maxLines
	if maxVis < 1 {
		maxVis = 1
	}
	cursorDisplayLine := m.cursorDisplayLine(availW)
	start := 0
	if len(displayLines) > maxVis {
		start = cursorDisplayLine - maxVis/2
		if start < 0 {
			start = 0
		}
		if start+maxVis > len(displayLines) {
			start = len(displayLines) - maxVis
		}
	}
	end := min(start+maxVis, len(displayLines))

	cursorLine, cursorCol := buf.CursorPos()
	rendered := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		line := displayLines[i].text
		if !isEmpty && m.focus && m.cursorOn && i == cursorDisplayLine {
			line = m.insertCursor(displayLines[i], cursorLine, cursorCol, availW)
		}
		rendered = append(rendered, m.prompt+line)
	}
	return m.style.Width(m.width).Render(strings.Join(rendered, "\n"))
}

func (m Model) renderEmptyLine(maxWidth int) string {
	if maxWidth < 1 {
		maxWidth = 1
	}
	if m.placeholder == "" {
		return m.cursorStyle.Render(" ")
	}
	dim := style.New().Foreground(style.Color("240")).Background(style.Color("236"))
	placeholder := ansi.Truncate(m.placeholder, maxWidth, "")
	first, rest, _, _ := uniseg.FirstGraphemeClusterInString(placeholder, -1)
	if first == "" {
		return m.cursorStyle.Render(" ")
	}
	return m.cursorStyle.Render(first) + dim.Render(rest)
}

func (m Model) cursorDisplayLine(availW int) int {
	cursorLine, cursorCol := m.readBuffer().CursorPos()
	lines := m.buildDisplayLines(availW)
	for i, line := range lines {
		if line.bufLine == cursorLine && cursorCol >= line.startCol && cursorCol <= line.endCol {
			if cursorCol == line.endCol && i+1 < len(lines) && lines[i+1].bufLine == cursorLine {
				continue
			}
			return i
		}
	}
	if len(lines) == 0 {
		return 0
	}
	return len(lines) - 1
}

func (m Model) insertCursor(line displayLine, bufLine, bufCol int, maxWidth int) string {
	if line.bufLine != bufLine {
		return line.text
	}
	runes := []rune(line.text)
	pos := bufCol - line.startCol
	pos = min(max(0, pos), len(runes))
	if pos < len(runes) {
		first, rest, _, _ := uniseg.FirstGraphemeClusterInString(string(runes[pos:]), -1)
		return string(runes[:pos]) + m.cursorStyle.Render(first) + rest
	}
	if ansi.StringWidth(line.text)+1 > maxWidth {
		return string(runes)
	}
	return string(runes) + m.cursorStyle.Render(" ")
}

type displayLine struct {
	text     string
	bufLine  int
	startCol int
	endCol   int
}

func (m Model) buildDisplayLines(availW int) []displayLine {
	rawLines := strings.Split(m.readBuffer().Value(), "\n")
	lines := make([]displayLine, 0, len(rawLines))
	for i, line := range rawLines {
		lines = append(lines, wrapLineSegments(line, availW, i, 0)...)
	}
	if len(lines) == 0 {
		return []displayLine{{text: ""}}
	}
	return lines
}

func (m Model) readBuffer() *buffer {
	if m.buf == nil {
		return newBuffer()
	}
	return m.buf
}

func (m Model) withBufferCopy() Model {
	m.buf = m.readBuffer().Clone()
	return m
}

func wrapLineSegments(line string, width int, bufLine, startCol int) []displayLine {
	if width <= 0 || ansi.StringWidth(line) <= width {
		return []displayLine{{text: line, bufLine: bufLine, startCol: startCol, endCol: startCol + len([]rune(line))}}
	}
	var out []displayLine
	segmentStart, segmentCol := 0, startCol
	col, cells := startCol, 0
	clusters := uniseg.NewGraphemes(line)
	for clusters.Next() {
		start, _ := clusters.Positions()
		cluster := clusters.Str()
		w := ansi.StringWidth(cluster)
		if cells > 0 && cells+w > width {
			out = append(out, displayLine{text: line[segmentStart:start], bufLine: bufLine, startCol: segmentCol, endCol: col})
			segmentStart, segmentCol = start, col
			cells = 0
		}
		cells += w
		col += utf8.RuneCountInString(cluster)
	}
	return append(out, displayLine{text: line[segmentStart:], bufLine: bufLine, startCol: segmentCol, endCol: col})
}
