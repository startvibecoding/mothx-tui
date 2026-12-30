package style

import (
	"strings"
	"testing"

	"github.com/startvibecoding/mothx-tui/ansi"
)

func TestStyleBorderWidth(t *testing.T) {
	out := New().Border(RoundedBorder()).Padding(0, 1).Width(10).Render("你好")
	lines := strings.Split(ansi.Strip(out), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %d, want 3:\n%s", len(lines), out)
	}
	for _, line := range lines {
		if w := ansi.StringWidth(line); w != 10 {
			t.Fatalf("line width = %d, want 10: %q\n%s", w, line, out)
		}
	}
}

func TestStyleRenderExpandsTabs(t *testing.T) {
	got := ansi.Strip(New().Render("a\tb"))
	if got != "a    b" {
		t.Fatalf("Render() = %q, want %q", got, "a    b")
	}
}

func TestWidthUsesWidestLine(t *testing.T) {
	got := Width("aa\nbbbb\n中")
	if got != 4 {
		t.Fatalf("Width() = %d, want 4", got)
	}
}

func TestJoinHorizontalPadsBlocks(t *testing.T) {
	got := JoinHorizontal(Top, "a\nbb", "中")
	lines := strings.Split(got, "\n")
	if len(lines) != 2 {
		t.Fatalf("lines = %d, want 2", len(lines))
	}
	if ansi.StringWidth(lines[0]) != ansi.StringWidth(lines[1]) {
		t.Fatalf("widths differ: %q", got)
	}
}

func TestJoinHorizontalKeepsColumnStylesIndependent(t *testing.T) {
	const green, blue, reset = "\x1b[38;5;86m", "\x1b[34m", "\x1b[0m"
	got := JoinHorizontal(Top, green+"A\n中"+reset, blue+"X"+reset+"\nY\nZ")
	want := green + "A" + reset + " " + blue + "X" + reset + "\n" + green + "中" + reset + "Y\n  Z"
	if got != want {
		t.Fatalf("JoinHorizontal() = %q, want %q", got, want)
	}
}

func TestJoinVerticalAcceptsExpandedBlocks(t *testing.T) {
	blocks := []string{"a", "", "b"}
	got := JoinVertical(Left, blocks...)
	if got != "a\nb" {
		t.Fatalf("JoinVertical() = %q, want %q", got, "a\nb")
	}
}

func TestNewStyleFrameLayout(t *testing.T) {
	footer := NewStyle().Width(24).BorderTop(true).Render("title\nstatus")
	if Height(footer) != 2 {
		t.Fatalf("extra footer line: %q", footer)
	}
	modal := NewStyle().Border(RoundedBorder()).Padding(0, 1).Width(10).Height(4)
	out := modal.Render("log")
	if modal.GetHorizontalPadding() != 2 || Width(out) != 12 || Height(out) != 6 || !strings.HasSuffix(out, "╯") {
		t.Fatalf("modal frame: %q", out)
	}
}
