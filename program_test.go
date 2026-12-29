package agentui

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"
)

type recordModel struct {
	init    Cmd
	view    string
	updates *[]Msg
}

func (m recordModel) Init() Cmd { return m.init }

func (m recordModel) Update(msg Msg) (Model, Cmd) {
	if m.updates != nil {
		*m.updates = append(*m.updates, msg)
	}
	return m, nil
}

func (m recordModel) View() string { return m.view }

type transcriptModel struct {
	recordModel
	completed string
}

func (m *transcriptModel) DrainScrollback() string {
	text := m.completed
	m.completed = ""
	return text
}

type frameWriter struct {
	bytes.Buffer
	writes int
}

func (w *frameWriter) Write(b []byte) (int, error) {
	w.writes++
	return w.Buffer.Write(b)
}

func TestScrollbackAndUpdatedPromptShareOneFrame(t *testing.T) {
	m := &transcriptModel{recordModel: recordModel{view: "first\nsecond\ntail\nprompt"}}
	var out frameWriter
	p := NewProgram(m, WithOutput(&out))
	p.setTerminalSize(40, 4)
	p.render()
	out.Reset()
	out.writes = 0
	m.completed = "start\nfirst\nsecond\ntail"
	m.view = "prompt"
	p.render()
	p.render()
	got := out.String()
	if out.writes != 1 || !strings.Contains(got, "start\r\nfirst\r\nsecond\r\ntail\r\n") || strings.Count(got, "tail") != 1 || strings.Count(got, "prompt") != 1 || strings.Index(got, "tail") > strings.Index(got, "prompt") {
		t.Fatalf("committed frame (%d writes): %q", out.writes, got)
	}
	// A later explicit print must also use the new prompt, even when the
	// previous prompt had the same height as the whole terminal.
	out.Reset()
	p.Println("notice")
	if strings.Contains(out.String(), "tail") || !strings.Contains(out.String(), "prompt") {
		t.Fatalf("replayed the retired stream: %q", out.String())
	}
}

type printBeforeRenderModel struct {
	view string
}

func (m printBeforeRenderModel) Init() Cmd {
	return Sequence(
		func() Msg { return "submit" },
		Tick(10*time.Millisecond, func(time.Time) Msg { return QuitMsg{} }),
	)
}

func (m printBeforeRenderModel) Update(msg Msg) (Model, Cmd) {
	if msg == "submit" {
		m.view = "new live"
		return m, Println("completed before render")
	}
	return m, nil
}

func (m printBeforeRenderModel) View() string {
	if m.view == "" {
		return "old live"
	}
	return m.view
}

func TestProgramStopsWhenInputCloses(t *testing.T) {
	p := NewProgram(
		recordModel{},
		WithInput(strings.NewReader("")),
		WithOutput(io.Discard),
		WithoutRenderer(),
	)

	done := make(chan error, 1)
	go func() {
		_, err := p.Run()
		done <- err
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run error = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Run did not stop after input closed")
	}
}

func TestProgramRunsSequenceInOrder(t *testing.T) {
	var calls []string
	var updates []Msg
	init := Sequence(
		func() Msg {
			calls = append(calls, "one")
			return "one"
		},
		nil,
		func() Msg {
			calls = append(calls, "two")
			return "two"
		},
		Quit,
	)
	p := NewProgram(
		recordModel{init: init, updates: &updates},
		WithInput(nil),
		WithOutput(io.Discard),
		WithoutRenderer(),
	)

	if _, err := p.Run(); err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if got, want := strings.Join(calls, ","), "one,two"; got != want {
		t.Fatalf("command calls = %q, want %q", got, want)
	}
	if len(updates) != 2 || updates[0] != "one" || updates[1] != "two" {
		t.Fatalf("updates = %#v, want one/two", updates)
	}
}

func TestProgramPrintCommandBypassesUpdate(t *testing.T) {
	var out bytes.Buffer
	var updates []Msg
	init := Sequence(
		Println("completed block"),
		Quit,
	)
	p := NewProgram(
		recordModel{init: init, view: "live view", updates: &updates},
		WithInput(nil),
		WithOutput(&out),
	)

	if _, err := p.Run(); err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if len(updates) != 0 {
		t.Fatalf("updates = %#v, want no model updates for print command", updates)
	}
	got := out.String()
	if !strings.Contains(got, "completed block\r\n") {
		t.Fatalf("output missing printed block with CRLF: %q", got)
	}
	if !strings.Contains(got, "live view") {
		t.Fatalf("output missing managed live view after print: %q", got)
	}
	if strings.Contains(got, "\x1b[2J") {
		t.Fatalf("normal-screen print should not clear the full screen: %q", got)
	}
	if strings.Contains(got, "\x1b[J") {
		t.Fatalf("normal-screen print should not use erase-to-end-of-screen: %q", got)
	}
}

func TestProgramSequencePrintsAdjacentLinesBeforeRepaint(t *testing.T) {
	var out bytes.Buffer
	init := Sequence(
		Println("completed one"),
		Println("completed two"),
		Quit,
	)
	p := NewProgram(
		recordModel{init: init, view: "live view"},
		WithInput(nil),
		WithOutput(&out),
	)

	if _, err := p.Run(); err != nil {
		t.Fatalf("Run error = %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "completed one\r\ncompleted two\r\n\x1b[?25l\x1b[?7llive view") {
		t.Fatalf("completed lines should print as one block before repaint: %q", got)
	}
	if strings.Contains(got, "completed one\r\n\x1b[?25l\x1b[?7llive view") {
		t.Fatalf("live view was repainted between adjacent print commands: %q", got)
	}
}

func TestProgramPrintClearsOnlyManagedLiveRegion(t *testing.T) {
	var out bytes.Buffer
	p := NewProgram(recordModel{view: "live one\nlive two"}, WithInput(nil), WithOutput(&out))

	p.render()
	p.Print("completed block", true)

	got := out.String()
	if !strings.Contains(got, "completed block\r\n") {
		t.Fatalf("output missing printed block: %q", got)
	}
	if !strings.Contains(got, "\x1b[1A\r\x1b[2K\x1b[1B\r\x1b[2K\x1b[1A\rcompleted block\r\n") {
		t.Fatalf("print should clear only the previous two-line live region before writing: %q", got)
	}
	if !strings.Contains(got, "completed block\r\n\x1b[?25l\x1b[?7llive one\r\nlive two") {
		t.Fatalf("live view was not redrawn after printed block: %q", got)
	}
	if strings.Contains(got, "\x1b[2J") {
		t.Fatalf("normal-screen print should not clear the full screen: %q", got)
	}
}

func TestUpdateReturnedPrintRunsBeforeNextRender(t *testing.T) {
	var out bytes.Buffer
	p := NewProgram(printBeforeRenderModel{}, WithInput(nil), WithOutput(&out))

	if _, err := p.Run(); err != nil {
		t.Fatalf("Run error = %v", err)
	}
	got := out.String()
	completed := strings.Index(got, "completed before render\r\n")
	newLive := strings.LastIndex(got, "new live")
	if completed < 0 || newLive < 0 {
		t.Fatalf("output missing completed print or new live view: %q", got)
	}
	if completed > newLive {
		t.Fatalf("new live view should be rendered after completed print: %q", got)
	}
	if strings.Contains(got[:completed], "new live") {
		t.Fatalf("new live view was rendered before completed print: %q", got)
	}
}

func TestNormalRendererDisablesAutowrapAroundLiveView(t *testing.T) {
	var out bytes.Buffer
	p := NewProgram(recordModel{view: "full width live view"}, WithInput(nil), WithOutput(&out))

	p.render()

	got := out.String()
	if !strings.Contains(got, "\x1b[?25l\x1b[?7lfull width live view\x1b[0m\x1b[?7h") {
		t.Fatalf("normal renderer should disable autowrap only around live view: %q", got)
	}
}

func TestNormalRendererRepaintsLiveViewInPlace(t *testing.T) {
	var out bytes.Buffer
	p := NewProgram(recordModel{view: "static\ninput: a"}, WithInput(nil), WithOutput(&out))
	p.setTerminalSize(80, 24)

	p.render()
	out.Reset()
	p.model = recordModel{view: "static\ninput: ab"}
	p.render()

	got := out.String()
	if strings.Contains(got, "\x1b[2K") {
		t.Fatalf("stable live repaint should not blank whole lines before redraw: %q", got)
	}
	if strings.Contains(got, "static") || !strings.Contains(got, "\rinput: ab\x1b[K") {
		t.Fatalf("stable live repaint should overwrite in place: %q", got)
	}
	out.Reset()
	p.render()
	if out.Len() != 0 {
		t.Fatalf("identical frame emitted %q", out.String())
	}
}

func TestFrameWrites(t *testing.T) {
	var out renderCounter
	p := NewProgram(recordModel{view: "title\ninput\nfooter"}, WithOutput(&out))
	p.setTerminalSize(80, 24)
	p.render()
	if out.writes != 1 {
		t.Fatalf("initial render used %d writes", out.writes)
	}
	out = renderCounter{}
	p.render()
	if out.writes != 0 {
		t.Fatalf("identical frame used %d writes", out.writes)
	}
	p.model = recordModel{view: "title\ninput text\nfooter"}
	p.render()
	if out.writes != 1 {
		t.Fatalf("changed row used %d writes", out.writes)
	}
	out = renderCounter{}
	p.Println("completed")
	if out.writes != 1 {
		t.Fatalf("scrollback and repaint used %d writes", out.writes)
	}
}

func TestPaddedStylesAllowPartialRepaint(t *testing.T) {
	var out bytes.Buffer
	const footer = "\n\x1b[32mready\x1b[0m   "
	p := NewProgram(recordModel{view: "input" + footer}, WithOutput(&out))
	p.setTerminalSize(80, 24)
	p.render()
	out.Reset()
	p.model = recordModel{view: "updated" + footer}
	p.render()
	if !strings.Contains(out.String(), "updated") || strings.Contains(out.String(), "ready") {
		t.Fatalf("redrew unchanged padded footer: %q", out.String())
	}
}

func TestChangedRowsRestoreCursorAndRespectStyle(t *testing.T) {
	var out bytes.Buffer
	p := NewProgram(recordModel{view: "a\nb\nc"}, WithOutput(&out))
	p.setTerminalSize(80, 24)
	p.render()
	out.Reset()
	p.model = recordModel{view: "a\nB\nc"}
	p.render()
	if !strings.Contains(out.String(), "\x1b[1A\rB\x1b[K\x1b[1B") {
		t.Fatalf("middle row did not restore cursor: %q", out.String())
	}
	p.model = recordModel{view: "\x1b[31ma\nb\nc"}
	p.render()
	out.Reset()
	p.model = recordModel{view: "\x1b[31ma\nb\nd"}
	p.render()
	if !strings.Contains(out.String(), "\x1b[31ma") {
		t.Fatalf("lost inherited style: %q", out.String())
	}
}

type burstModel struct{ updates, views int }

func (m *burstModel) Init() Cmd { return nil }
func (m *burstModel) Update(Msg) (Model, Cmd) {
	m.updates++
	return m, nil
}
func (m *burstModel) View() string {
	m.views++
	return strings.Repeat("x", m.updates)
}

func TestFrameIntervalFlushesBurstOnQuit(t *testing.T) {
	var out bytes.Buffer
	m := &burstModel{}
	p := NewProgram(m, WithInput(nil), WithOutput(&out), WithFrameInterval(time.Hour))
	for i := range 50 {
		p.Send(i)
	}
	p.Send(QuitMsg{})
	if _, err := p.Run(); err != nil {
		t.Fatal(err)
	}
	if m.updates != 50 || m.views != 2 || !strings.Contains(out.String(), strings.Repeat("x", 50)) {
		t.Fatalf("updates=%d views=%d output=%q", m.updates, m.views, out.String())
	}
}

func TestNormalRendererRepaintLineErasure(t *testing.T) {
	for _, tt := range []struct {
		name  string
		width int
		line  string
		want  string
	}{
		{"full", 10, "1234567890", "1234567890"},
		{"wide", 10, "中文测试行", "中文测试行"},
		{"styled full", 10, "\x1b[31m1234567890\x1b[0m", "\x1b[31m1234567890\x1b[0m"},
		{"styled short", 10, "\x1b[31m中文\x1b[0m", "\x1b[31m中文\x1b[0m\x1b[K"},
		{"tab", 10, "A\tB", "\x1b[2KA\tB"},
		{"unknown width", 0, "1234567890", "\x1b[2K1234567890"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			p := NewProgram(recordModel{view: "abcdefghij"}, WithInput(nil), WithOutput(&out))
			p.setTerminalSize(tt.width, 24)
			p.render()
			out.Reset()
			p.model = recordModel{view: tt.line}
			p.render()
			if !strings.Contains(out.String(), "\r"+tt.want+"\x1b[0m") {
				t.Fatalf("repaint = %q, want line %q", out.String(), tt.want)
			}
		})
	}
}

func TestNormalRendererClearsStaleLinesAfterShrink(t *testing.T) {
	var out bytes.Buffer
	p := NewProgram(recordModel{view: "one\ntwo\nthree"}, WithInput(nil), WithOutput(&out))
	p.setTerminalSize(80, 24)

	p.render()
	out.Reset()
	p.model = recordModel{view: "one\ntwo"}
	p.render()

	got := out.String()
	if !strings.Contains(got, "one\x1b[K\x1b[1B\rtwo\x1b[K\x1b[s\x1b[1B\r\x1b[2K\x1b[u") {
		t.Fatalf("shrinking live repaint should clear stale bottom rows and restore cursor: %q", got)
	}
	if p.liveH != 2 {
		t.Fatalf("liveH = %d, want 2", p.liveH)
	}
}

func TestNormalRendererCommitsBlankRow(t *testing.T) {
	var out bytes.Buffer
	p := NewProgram(recordModel{view: "\nnext\nlast"}, WithOutput(&out), WithLiveHeight(2))
	p.render()
	if !strings.Contains(out.String(), "\r\nnext\r\nlast") {
		t.Fatalf("missing blank row before live view: %q", out.String())
	}
}

func TestNormalRendererResizeKeepsScrolledRowsInHistory(t *testing.T) {
	var out bytes.Buffer
	p := NewProgram(recordModel{view: "one\ntwo\nthree\nfour\nfive"}, WithOutput(&out), WithLiveHeight(4))
	p.setTerminalSize(40, 4)
	p.render()
	for _, height := range []int{2, 6} {
		out.Reset()
		p.setTerminalSize(40, height)
		p.render()
		if p.liveH != 2 || p.autoTop != 3 || strings.Contains(out.String(), "three") {
			t.Fatalf("height %d: live=%d committed=%d output=%q", height, p.liveH, p.autoTop, out.String())
		}
	}
}

func TestNormalRendererAutoCommitsOverflowToScrollback(t *testing.T) {
	var out bytes.Buffer
	p := NewProgram(
		recordModel{view: "one\ntwo\nthree"},
		WithInput(nil),
		WithOutput(&out),
		WithLiveHeight(2),
	)

	p.render()

	got := out.String()
	if !strings.Contains(got, "one\r\ntwo\r\nthree") {
		t.Fatalf("overflow top row should be printed before managed live rows: %q", got)
	}
	if p.liveH != 2 {
		t.Fatalf("liveH = %d, want 2", p.liveH)
	}
	if p.autoTop != 1 {
		t.Fatalf("autoTop = %d, want 1 committed row", p.autoTop)
	}
}

func TestNormalRendererAutoCommitsOnlyNewOverflowRows(t *testing.T) {
	var out bytes.Buffer
	p := NewProgram(
		recordModel{view: "one\ntwo\nthree"},
		WithInput(nil),
		WithOutput(&out),
		WithLiveHeight(2),
	)
	p.render()
	out.Reset()
	p.model = recordModel{view: "one\ntwo\nthree\nfour"}

	p.render()

	got := out.String()
	if strings.Contains(got, "one\r\n") {
		t.Fatalf("previously committed row was printed again: %q", got)
	}
	if !strings.Contains(got, "two\r\nthree\r\nfour") {
		t.Fatalf("new overflow row should stitch before remaining live rows: %q", got)
	}
	if p.liveH != 2 {
		t.Fatalf("liveH = %d, want 2", p.liveH)
	}
	if p.autoTop != 2 {
		t.Fatalf("autoTop = %d, want 2 committed rows", p.autoTop)
	}
}

func TestNormalRendererResetsAutoCommitWhenPrefixChanges(t *testing.T) {
	var out bytes.Buffer
	p := NewProgram(
		recordModel{view: "one\ntwo\nthree"},
		WithInput(nil),
		WithOutput(&out),
		WithLiveHeight(2),
	)
	p.render()
	out.Reset()
	p.model = recordModel{view: "new-one\nnew-two\nnew-three"}

	p.render()

	got := out.String()
	if !strings.Contains(got, "new-one\r\nnew-two\r\nnew-three") {
		t.Fatalf("changed prefix should reset auto scrollback state: %q", got)
	}
	if p.autoTop != 1 {
		t.Fatalf("autoTop = %d, want 1 after recommitting changed prefix", p.autoTop)
	}
}

func TestTerminalModesEnableBracketedPasteByDefault(t *testing.T) {
	var out bytes.Buffer
	p := NewProgram(recordModel{}, WithInput(nil), WithOutput(&out), WithoutRenderer())

	p.enterTerminalModes()
	p.exitTerminalModes()

	got := out.String()
	if !strings.Contains(got, "\x1b[?2004h") {
		t.Fatalf("enter modes did not enable bracketed paste: %q", got)
	}
	if !strings.Contains(got, "\x1b[?2004l") {
		t.Fatalf("exit modes did not disable bracketed paste: %q", got)
	}
}

func TestProgramRenderUsesCRLFLineEndings(t *testing.T) {
	var out bytes.Buffer
	p := NewProgram(recordModel{view: "one\ntwo\nthree"}, WithInput(nil), WithOutput(&out))

	p.render()

	got := out.String()
	if !strings.Contains(got, "one\r\ntwo\r\nthree") {
		t.Fatalf("render output did not normalize line endings: %q", got)
	}
	if strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
		t.Fatalf("render output contains bare LF: %q", got)
	}
}

func TestTerminalLineEndingsPreservesExistingCRLF(t *testing.T) {
	got := terminalLineEndings("one\r\ntwo\nthree")
	want := "one\r\ntwo\r\nthree"
	if got != want {
		t.Fatalf("terminalLineEndings = %q, want %q", got, want)
	}
}
