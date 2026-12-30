package timer

import (
	"time"

	"github.com/startvibecoding/mothx-tui"
)

// TickMsg is emitted while a timer is running.
type TickMsg time.Time

// StartStopMsg changes running state.
type StartStopMsg struct{ Running bool }

// ResetMsg clears elapsed time.
type ResetMsg struct{}

// Model is a tiny stopwatch-style timer.
type Model struct {
	interval time.Duration
	running  bool
	start    time.Time
	elapsed  time.Duration
	nextTick time.Time
}

func NewWithInterval(interval time.Duration) Model {
	if interval <= 0 {
		interval = time.Second
	}
	return Model{interval: interval}
}

func New() Model { return NewWithInterval(time.Second) }

func (m Model) Elapsed() time.Duration {
	if m.running && !m.start.IsZero() {
		return m.elapsed + time.Since(m.start)
	}
	return m.elapsed
}

func (m Model) Running() bool { return m.running }

func (m Model) Start() mothxui.Cmd {
	return func() mothxui.Msg { return StartStopMsg{Running: true} }
}

func (m Model) Stop() mothxui.Cmd {
	return func() mothxui.Msg { return StartStopMsg{Running: false} }
}

func (m Model) Reset() mothxui.Cmd {
	return func() mothxui.Msg { return ResetMsg{} }
}

func (m Model) Update(msg mothxui.Msg) (Model, mothxui.Cmd) {
	switch v := msg.(type) {
	case TickMsg:
		if m.running && time.Time(v) == m.nextTick {
			return m.scheduleTick()
		}
	case StartStopMsg:
		if v.Running && !m.running {
			m.running = true
			m.start = time.Now()
			return m.scheduleTick()
		}
		if !v.Running && m.running {
			m.elapsed += time.Since(m.start)
			m.start = time.Time{}
			m.running = false
			m.nextTick = time.Time{}
		}
	case ResetMsg:
		m.elapsed = 0
		if m.running {
			m.start = time.Now()
		} else {
			m.start = time.Time{}
		}
	}
	return m, nil
}

// Use the scheduled time as the tick identity so a delayed message from a
// previous run cannot start a second chain after Stop followed by Start.
func (m Model) scheduleTick() (Model, mothxui.Cmd) {
	deadline := time.Now().Add(m.interval)
	m.nextTick = deadline
	return m, func() mothxui.Msg {
		time.Sleep(time.Until(deadline))
		return TickMsg(deadline)
	}
}
