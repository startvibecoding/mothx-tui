package timer

import (
	"testing"
	"time"
)

func TestTimerStartStopReset(t *testing.T) {
	m := NewWithInterval(time.Millisecond)
	var cmd any
	m, cmd = m.Update(StartStopMsg{Running: true})
	if cmd == nil || !m.Running() {
		t.Fatalf("timer should start")
	}
	time.Sleep(2 * time.Millisecond)
	if m.Elapsed() <= 0 {
		t.Fatal("elapsed should advance while running")
	}
	m, _ = m.Update(StartStopMsg{Running: false})
	stopped := m.Elapsed()
	time.Sleep(2 * time.Millisecond)
	if m.Elapsed() != stopped {
		t.Fatal("elapsed should not advance after stop")
	}
	m, _ = m.Update(ResetMsg{})
	if m.Elapsed() != 0 {
		t.Fatalf("elapsed after reset = %s", m.Elapsed())
	}
}

func TestRestartRejectsStaleAndDuplicateTicks(t *testing.T) {
	m := NewWithInterval(time.Millisecond)
	m, old := m.Update(m.Start()())
	stale := old()
	m, _ = m.Update(m.Stop()())
	m, current := m.Update(m.Start()())
	m, extra := m.Update(stale)
	if extra != nil {
		t.Fatal("stale tick scheduled another tick")
	}
	msg := current()
	m, next := m.Update(msg)
	if next == nil {
		t.Fatal("current tick did not reschedule")
	}
	if _, duplicate := m.Update(msg); duplicate != nil {
		t.Fatal("duplicate tick rescheduled")
	}
}
