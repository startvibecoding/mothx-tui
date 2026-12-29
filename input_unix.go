//go:build linux || darwin || freebsd || netbsd || openbsd

package agentui

import (
	"io"
	"os"

	"golang.org/x/sys/unix"
)

type pollInput struct {
	file *os.File
	fds  [2]unix.PollFd
}

// Closing the write end wakes Poll without closing the caller's terminal.
func prepareInput(input io.Reader) (io.Reader, func(), func()) {
	file, ok := input.(*os.File)
	if !ok {
		return input, nil, nil
	}
	wake, stop, err := os.Pipe()
	if err != nil {
		return input, nil, nil
	}
	reader := &pollInput{file: file, fds: [2]unix.PollFd{
		{Fd: int32(file.Fd()), Events: unix.POLLIN},
		{Fd: int32(wake.Fd()), Events: unix.POLLIN},
	}}
	return reader, func() { stop.Close() }, func() { wake.Close() }
}

func (r *pollInput) Read(buf []byte) (int, error) {
	for {
		_, err := unix.Poll(r.fds[:], -1)
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			return 0, err
		}
		if r.fds[1].Revents != 0 {
			return 0, io.EOF
		}
		return r.file.Read(buf)
	}
}
