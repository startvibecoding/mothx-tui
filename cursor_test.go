package mothxui

import (
	"strings"
	"testing"
)

func TestCursorSourceTracksLiveFrame(t *testing.T) {
	var out frameWriter
	m := &transcriptModel{recordModel: recordModel{view: "中文\nstatus"}}
	p := NewProgram(m, WithOutput(&out))
	p.setTerminalSize(10, 2)
	col := 4
	p.SetCursorSource(func() (int, int, bool) { return 1, col, true })
	p.render()
	if !strings.HasSuffix(out.String(), "\x1b[1A\x1b[5G") {
		t.Fatalf("first frame %q", out.String())
	}
	out.Reset()
	p.render()
	if out.Len() != 0 {
		t.Fatalf("redundant repaint %q", out.String())
	}
	col = 2
	p.render()
	if out.String() != "\x1b[1B\x1b[1A\x1b[3G" {
		t.Fatalf("cursor-only update %q", out.String())
	}
	for _, step := range []func(){
		func() { m.view = "中文\nnew"; p.render() },
		func() { m.completed = "answer"; p.render() },
		func() { p.Println("message") },
	} {
		out.Reset()
		writes := out.writes
		step()
		if out.writes != writes+1 || !strings.HasPrefix(out.String(), "\x1b[1B") || !strings.HasSuffix(out.String(), "\x1b[1A\x1b[3G") {
			t.Fatalf("repaint %q", out.String())
		}
	}
	out.Reset()
	p.close()
	p.exitTerminalModes()
	p.Println("late")
	if !strings.HasPrefix(out.String(), "\x1b[1B") || strings.Contains(out.String(), "\x1b[3G") {
		t.Fatalf("exit %q", out.String())
	}
}

func TestCursorSourceClipsToLiveArea(t *testing.T) {
	var out frameWriter
	p := NewProgram(recordModel{view: "one\ntwo\nfooter"}, WithOutput(&out))
	p.setTerminalSize(8, 2)
	var c cursorPosition
	p.SetCursorSource(func() (int, int, bool) { return c.below, c.col, c.active })
	for _, c = range []cursorPosition{{2, 1, true}, {0, 8, true}, {-1, 0, true}, {0, -1, true}, {1, 2, false}} {
		out.Reset()
		p.render()
		if strings.Contains(out.String(), "G") {
			t.Fatalf("unexpected position %+v: %q", c, out.String())
		}
	}
}
