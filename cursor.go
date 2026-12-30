package mothxui

import "fmt"

type cursorPosition struct {
	below, col int
	active     bool
}

// SetCursorSource configures the hidden terminal cursor used by IMEs on the
// normal screen. Call before Run. After each View, source reports the number
// of rows below the caret, its zero-based cell column, and whether it is active.
// Println reuses the last frame's position without calling the model again.
func (p *Program) SetCursorSource(source func() (below, col int, ok bool)) {
	p.cursorSource = source
}

// The normal renderer expects to start each repaint on the last live row.
func (p *Program) unparkLocked() {
	if p.parked.active && p.parked.below > 0 {
		fmt.Fprintf(&p.frame, "\x1b[%dB", p.parked.below)
	}
	p.parked = cursorPosition{}
}

func (p *Program) parkLocked() {
	c := p.cursor
	if !c.active || p.closed || c.below < 0 || c.below >= p.liveH || c.col < 0 || (p.termW > 0 && c.col >= p.termW) {
		p.unparkLocked()
		return
	}
	if c == p.parked {
		return
	}
	p.unparkLocked()
	if c.below > 0 {
		fmt.Fprintf(&p.frame, "\x1b[%dA", c.below)
	}
	fmt.Fprintf(&p.frame, "\x1b[%dG", c.col+1)
	p.parked = c
}
