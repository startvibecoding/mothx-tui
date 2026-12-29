//go:build !windows

package agentui

import "os"

func prepareOutput(*os.File) func() { return func() {} }
