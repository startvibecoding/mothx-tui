//go:build !linux && !darwin

package agentui

import "io"

func prepareInput(input io.Reader) (io.Reader, func(), func()) {
	return input, nil, nil
}
