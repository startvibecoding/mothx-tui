package agentui

import (
	"os"
	"time"

	"golang.org/x/sys/windows"
)

type terminalState struct {
	handle windows.Handle
	mode   uint32
}

func makeRaw(f *os.File) (*terminalState, error) {
	h := windows.Handle(f.Fd())
	var old uint32
	if err := windows.GetConsoleMode(h, &old); err != nil {
		return nil, err
	}
	mode := old &^ (windows.ENABLE_ECHO_INPUT | windows.ENABLE_LINE_INPUT | windows.ENABLE_PROCESSED_INPUT | windows.ENABLE_QUICK_EDIT_MODE)
	mode |= windows.ENABLE_EXTENDED_FLAGS | windows.ENABLE_VIRTUAL_TERMINAL_INPUT
	if err := windows.SetConsoleMode(h, mode); err != nil {
		return nil, err
	}
	return &terminalState{h, old}, nil
}

func (t *terminalState) restore() {
	_ = windows.SetConsoleMode(t.handle, t.mode)
}

func prepareOutput(f *os.File) func() {
	h := windows.Handle(f.Fd())
	var old uint32
	if windows.GetConsoleMode(h, &old) == nil {
		mode := old | windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
		if mode != old && windows.SetConsoleMode(h, mode) == nil {
			return func() { _ = windows.SetConsoleMode(h, old) }
		}
	}
	return func() {}
}

func terminalSize(f *os.File) (int, int, bool) {
	var info windows.ConsoleScreenBufferInfo
	if windows.GetConsoleScreenBufferInfo(windows.Handle(f.Fd()), &info) != nil {
		return 0, 0, false
	}
	// The buffer may include many rows of scrollback. Report the visible rectangle.
	r := info.Window
	w, h := int(r.Right)-int(r.Left)+1, int(r.Bottom)-int(r.Top)+1
	return w, h, w > 0 && h > 0
}

func (p *Program) watchResize(f *os.File) {
	p.mu.Lock()
	last := WindowSizeMsg{Width: p.termW, Height: p.termH}
	p.mu.Unlock()
	if last.Width == 0 {
		return
	}
	// VT input is a byte stream, so polling avoids consuming keyboard events.
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-p.done:
			return
		case <-ticker.C:
			w, h, ok := terminalSize(f)
			if ok && (w != last.Width || h != last.Height) {
				last = WindowSizeMsg{Width: w, Height: h}
				p.Send(last)
			}
		}
	}
}
