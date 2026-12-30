# MothX TUI

[中文文档](readme_zh.md)

MothX TUI is a compact Go TUI toolkit for code-agent style terminal
applications. It gives you a Bubble Tea-like runtime, ANSI-aware layout helpers,
and a focused set of widgets for chat/transcript UIs without requiring Bubble
Tea or Lip Gloss in your application.

Install the module and use `mothxui` as the root package name.

```sh
go get github.com/startvibecoding/mothx-tui
```

`renderutil` and the minimal example use
`github.com/startvibecoding/GoStreamingMarkdown` plus MothX TUI's internal ANSI
helpers for Markdown rendering compatible with the vibecoding TUI path.

## Features

- Bubble Tea-like `Model`, `Msg`, `Cmd`, `Program`, `Batch`, `Sequence`,
  `Tick`, `Print`, `Println`, `Repaint`, and `Quit`.
- Raw keyboard input, including bracketed paste, application cursor keys,
  Alt+Left/Right, Escape timeout handling, focus events and mouse wheel events.
- ANSI-aware width, wrapping, stripping, truncation, and fixed-width rendering.
- Code-agent UI widgets: multi-line editor, transcript viewport, command
  suggestions, selectable menu, fixed-height overlay, paste manager, history,
  spinner, and timer.
- Test-friendly design: drive models with messages, inspect `View()` output,
  and use `ParseInput` to unit-test terminal input parsing.

## Quick Start

```go
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/startvibecoding/mothx-tui"
	"github.com/startvibecoding/mothx-tui/editor"
	"github.com/startvibecoding/mothx-tui/style"
)

type app struct {
	input editor.Model
	lines []string
}

func newApp() *app {
	return &app{
		input: editor.New(80).SetPlaceholder("Type a message..."),
		lines: []string{"MothX TUI demo"},
	}
}

func (a *app) Init() mothxui.Cmd { return nil }

func (a *app) Update(msg mothxui.Msg) (mothxui.Model, mothxui.Cmd) {
	switch msg := msg.(type) {
	case mothxui.KeyMsg:
		if msg.Type == mothxui.KeyCtrlC {
			return a, mothxui.Quit
		}
		var cmd mothxui.Cmd
		a.input, cmd = a.input.Update(msg)
		return a, cmd
	case editor.SubmitMsg:
		text := strings.TrimSpace(a.input.Value())
		if text != "" {
			a.lines = append(a.lines, "You: "+text)
		}
		a.input = a.input.Reset()
		return a, nil
	}
	return a, nil
}

func (a *app) View() string {
	header := style.New().Foreground(style.Color("86")).Bold(true).Render("MothX TUI")
	return style.JoinVertical(header, strings.Join(a.lines, "\n"), a.input.View())
}

func main() {
	if _, err := mothxui.NewProgram(newApp()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

Run the included regression/demo app:

```sh
go run ./examples/minimal
```

The minimal example includes a bordered input box, slash-command suggestions,
Markdown rendering, a scrollable popup overlay, paste handling, and width
regression content for manual testing.

## Runtime Model

An app implements `mothxui.Model`:

```go
type Model interface {
	Init() mothxui.Cmd
	Update(mothxui.Msg) (mothxui.Model, mothxui.Cmd)
	View() string
}
```

`Update` receives messages and returns the next model plus an optional command.
Commands run asynchronously and may return another message.

Useful command helpers:

- `mothxui.Batch(cmds...)`: run commands concurrently.
- `mothxui.Sequence(cmds...)`: run commands one at a time and preserve order.
- `mothxui.Tick(d, fn)`: send a delayed message.
- `mothxui.TickContext(p.Context(), d, fn)` cancels the wait on program exit.
  Custom commands can also select on `p.Context().Done()` to stop early.
- `mothxui.Print(text)` and `mothxui.Println(text)`: write completed content
  outside the managed render tree so it can live in terminal scrollback.
- `mothxui.Repaint`: render again without calling `Update`.
- `mothxui.Quit`: stop the program.

Useful program options:

- `mothxui.WithInput(r)` and `mothxui.WithOutput(w)` for tests or embedded use.
- `mothxui.WithOwnedInput(r)` transfers ownership of an input stream to Run.
  For custom readers, Close must unblock Read. WithInput keeps ownership with
  the caller. Supported Unix systems can interrupt a pending poll on a borrowed file.
  Other borrowed readers may need their owner to unblock Read after exit.
- `mothxui.WithInputTTY()` to request raw input for an `*os.File`.
- `mothxui.WithReportFocus()` to enable focus reports.
- `mothxui.WithMouse()` to enable SGR mouse tracking.
- `mothxui.WithAltScreen()` to use the terminal alternate screen.
- `mothxui.WithLiveHeight(h)` to cap the normal-screen live layer in tests or
  embedded renderers; overflowing top rows are written to terminal scrollback.
- `mothxui.WithoutBracketedPaste()` to disable bracketed paste mode.
- `mothxui.WithEscTimeout(d)` to tune standalone Escape detection.
- `mothxui.WithFrameInterval(16 * time.Millisecond)` to coalesce bursts of
  updates into one view per interval. Every message still reaches Update.
  Rendering defaults to immediate. Repaint and Quit flush pending updates.
- `mothxui.WithoutRenderer()` to drive the runtime without automatic rendering.

## Packages

| Package | Purpose |
| --- | --- |
| `mothxui` | Runtime, commands, program options, key/mouse/window messages. |
| `ansi` | ANSI-aware width, wrapping, stripping, and truncation. |
| `renderutil` | Markdown rendering and vibecoding-compatible ANSI wrapping. |
| `style` | Small terminal styling and layout helpers. |
| `editor` | Multi-line prompt editor for code-agent input. |
| `viewport` | Fixed-size transcript viewport with wrapping and item append APIs. |
| `suggest` | Prefix-filtered command suggestion dropdown. |
| `menu` | Compact selectable modal/list. |
| `overlay` | Fixed-height scrollable details overlay. |
| `paste` | Large-paste marker storage and split-paste coalescing helpers. |
| `history` | Input history with draft restoration. |
| `spinner` | Small spinner state model. |
| `timer` | Stopwatch/timer state model. |

## Common Patterns

### Viewport

```go
vp := viewport.New(width, height)
vp.SetContent("line 1\nline 2")
vp.GotoBottom()

// Transcript-style item blocks:
vp = viewport.New(width, height).SetItems([]string{"User: hello"})
vp = vp.AppendItem("Assistant: hi")
```

### Suggestions

```go
s := suggest.New(width).SetItems([]suggest.Item{
	{Label: "/help", Value: "/help", Description: "show help"},
	{Label: "/mode", Value: "/mode ", Description: "choose a mode"},
})

s = s.Update(inputValue)
if s.Visible() {
	// render s.View(), handle Up/Down with CursorUp/CursorDown,
	// and apply s.Selected() on Tab.
}
```

### Overlay

```go
o := overlay.New("Details", width, height).
	SetLines([]string{"line 1", "line 2", "line 3"})

o, handled := o.Update(msg)
if handled {
	// overlay consumed the key or mouse message
}
```

### Markdown Rendering

```go
raw := "用户查看 *AGENTS* 文件内容，并打开 `internal/tui/renderutil/ansi_wrap.go`。"
rendered := renderutil.RenderMarkdown(raw, width)
wrapped := renderutil.WrapANSI(rendered, width)
```

For streaming responses, keep one renderer per active answer. Pass the full
accumulated Markdown to `RenderWrapped` on each update. Completed blocks and
their wrapped rows are cached. Call `SetWidth` when the viewport changes.

```go
renderer := renderutil.NewMarkdownRenderer(width)
for raw := range snapshots {
    display(renderer.RenderWrapped(raw))
}
```

Use `renderutil.LooksLikeMarkdown` if you want to keep plain prose on a simpler
text-wrapping path.

### Terminal Scrollback

In the normal terminal screen, `Program` renders with two layers:

- The upper layer is the terminal's native scrollback.
- The lower layer is the managed live view returned by `View()`.

When the live view grows beyond the terminal height, the renderer automatically
prints the overflowing top rows to native scrollback and keeps repainting the
remaining bottom rows as the live layer. This keeps mouse scrolling and terminal
selection on the terminal's own scrollback instead of an internal transcript
viewport. Alternate screen applications do not write to native scrollback.

To move a streamed reply into history, implement `ScrollbackModel`. Collect
completed blocks in `Update` and remove them from the live view. Return those
blocks once from `DrainScrollback() string`, joined with newlines. In normal
screen mode the renderer drains the blocks before `View()` and writes them
with the new prompt in one frame. Return `""` when the queue is empty.

For explicit completed blocks, you can still return `Print` or `Println`:

```go
func (a *app) completeTurn(user, assistant string) mothxui.Cmd {
	a.live = "" // remove completed content from the managed view
	return mothxui.Sequence(
		mothxui.Println("You: "+user),
		mothxui.Println("Assistant: "+assistant),
	)
}
```

The minimal example demonstrates both paths: Enter appends live turns to the
managed layer, overflow is automatically stitched into native scrollback, and
`Ctrl+P` or `/commit` can manually flush live turns.

## Testing

Run the normal checks:

```sh
go test ./...
```

This repository also includes a Makefile:

```sh
make check   # fmt, vet, test
make ci      # vet, test, race
make cross   # compile-test Linux, macOS, BSD and Windows targets
make run     # run examples/minimal
```

For TUI logic, prefer model-level tests:

- Send `mothxui.KeyMsg`, `mothxui.MouseMsg`, and `mothxui.WindowSizeMsg` to
  `Update`.
- Assert component state and inspect ANSI-stripped `View()` output.
- Use `mothxui.ParseInput` to test terminal byte sequences.
- Test style scope semantically when Markdown/ANSI styling matters.

The `examples/minimal` tests demonstrate this approach for Markdown order,
inline emphasis, input box width, popup behavior, suggestions, and command
application.

## Platform Support

Call `Program.SetCursorSource` before `Run` to position IME candidates on the normal screen. After each `View`, return the number of rows below the caret, its zero-based terminal cell column and a focus flag. Pass the terminal file directly to `WithOutput` so the program can detect resizes and configure console modes.

- Linux, macOS, FreeBSD, NetBSD and OpenBSD use `x/term` for raw input and
  terminal size, `SIGWINCH` for resize events and an interruptible input poll.
- Windows: modern consoles support raw VT input and ANSI output. MothX TUI polls
  the visible console window every 150 ms for resize events and restores
  console modes on exit. Redirected streams keep their existing modes.

Use `make cross` on a Unix-like host to compile-check the supported targets.

## Versioning Notes

This library is intended to be imported by other Go programs. Keep your
dependency pinned with normal Go module versions once releases are tagged:

```sh
go get github.com/startvibecoding/mothx-tui@latest
```

Until a stable `v1` tag exists, review changelogs or diffs before upgrading.
