package mothxui

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

type blockingInput struct {
	started  chan struct{}
	closed   chan struct{}
	finished chan struct{}
}

func (r *blockingInput) Read([]byte) (int, error) {
	close(r.started)
	<-r.closed
	close(r.finished)
	return 0, io.EOF
}

func (r *blockingInput) Close() error {
	close(r.closed)
	return nil
}

func TestOwnedInputStopsBeforeRunReturns(t *testing.T) {
	r := &blockingInput{make(chan struct{}), make(chan struct{}), make(chan struct{})}
	p := NewProgram(recordModel{init: func() Msg {
		<-r.started
		return QuitMsg{}
	}}, WithOwnedInput(r), WithOutput(io.Discard))
	if _, err := p.Run(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-r.finished:
	default:
		t.Fatal("input still blocked after Run")
	}
}

func TestInputSendStopsWhenQueueIsFull(t *testing.T) {
	done := make(chan struct{})
	finished := make(chan struct{})
	reads := make(chan inputRead)
	go func() {
		defer close(finished)
		readInputChunks(strings.NewReader("event"), reads, done)
	}()
	<-reads
	close(done)
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("input reader blocked sending EOF")
	}
}

func TestProgramCancelsLongTick(t *testing.T) {
	p := NewProgram(recordModel{}, WithInput(nil), WithOutput(io.Discard))
	result := make(chan Msg, 1)
	tick := TickContext(p.Context(), time.Hour, func(time.Time) Msg { return "late" })
	go func() { result <- tick() }()
	p.Send(QuitMsg{})
	if _, err := p.Run(); err != nil {
		t.Fatal(err)
	}
	if p.Context().Err() != context.Canceled {
		t.Fatal("program context still active")
	}
	select {
	case msg := <-result:
		if msg != nil {
			t.Fatalf("canceled timer returned %v", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("timer still blocked after quit")
	}
}

func TestSlowCommandForwardsResultOnce(t *testing.T) {
	p := NewProgram(recordModel{}, WithInput(nil))
	defer p.close()
	resume := make(chan struct{})
	if _, ready := p.startCmdAndWait(func() Msg {
		<-resume
		return "completed"
	}, time.Millisecond); ready {
		t.Fatal("blocked command completed synchronously")
	}
	close(resume)
	select {
	case msg := <-p.msgs:
		if msg != "completed" {
			t.Fatalf("unexpected message %v", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("lost delayed command result")
	}
}

type fullQueueModel struct {
	recordModel
	program *Program
	drained int
	cmd     Cmd
}

func (m *fullQueueModel) Update(msg Msg) (Model, Cmd) {
	if msg == "start" {
		for range cap(m.program.msgs) {
			m.program.Send("key")
		}
		return m, m.cmd
	}
	m.drained++
	return m, nil
}

func TestUpdateCommandWithFullInputQueue(t *testing.T) {
	for name, cmd := range map[string]Cmd{"quit": Quit, "sequence": Sequence(Println("done"), Quit)} {
		t.Run(name, func(t *testing.T) {
			m := &fullQueueModel{cmd: cmd}
			p := NewProgram(m, WithInput(nil), WithOutput(io.Discard), WithoutRenderer())
			m.program = p
			p.Send("start")
			done := make(chan error, 1)
			go func() {
				_, err := p.Run()
				done <- err
			}()
			select {
			case err := <-done:
				if err != nil || m.drained != cap(p.msgs) {
					t.Fatalf("processed %d inputs, err = %v", m.drained, err)
				}
			case <-time.After(time.Second):
				p.close()
				t.Fatal("command blocked the only reader of the input queue")
			}
		})
	}
}
