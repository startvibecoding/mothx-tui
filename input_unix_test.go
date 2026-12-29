//go:build linux || darwin || freebsd || netbsd || openbsd

package agentui

import (
	"io"
	"os"
	"testing"
)

func TestQuitReleasesBorrowedPipe(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	p := NewProgram(quitOnKey{}, WithInput(r), WithOutput(io.Discard))
	if _, err := w.WriteString("x"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Run(); err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString("next"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(r)
	if err != nil || string(data) != "next" {
		t.Fatalf("borrowed pipe after Run = %q, %v", data, err)
	}
}

type quitOnKey struct{ recordModel }

func (m quitOnKey) Update(Msg) (Model, Cmd) { return m, Quit }
