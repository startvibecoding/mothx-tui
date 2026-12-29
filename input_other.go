//go:build !linux && !darwin && !freebsd && !netbsd && !openbsd

package mothxui

import "io"

func prepareInput(input io.Reader) (io.Reader, func(), func()) {
	return input, nil, nil
}
