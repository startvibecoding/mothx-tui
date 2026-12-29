//go:build linux || darwin || freebsd || netbsd || openbsd

package agentui

import (
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"
)

type terminalState struct {
	fd  int
	old *term.State
}

func makeRaw(f *os.File) (*terminalState, error) {
	fd := int(f.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		return nil, err
	}
	return &terminalState{fd: fd, old: old}, nil
}

func (t *terminalState) restore() {
	_ = term.Restore(t.fd, t.old)
}

func terminalSize(f *os.File) (int, int, bool) {
	w, h, err := term.GetSize(int(f.Fd()))
	return w, h, err == nil && w > 0 && h > 0
}

func (p *Program) watchResize(f *os.File) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGWINCH)
	defer signal.Stop(ch)
	for {
		select {
		case <-p.done:
			return
		case <-ch:
			if w, h, ok := terminalSize(f); ok {
				p.Send(WindowSizeMsg{Width: w, Height: h})
			}
		}
	}
}
