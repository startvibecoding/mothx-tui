//go:build !windows

package mothxui

import "os"

func prepareOutput(*os.File) func() { return func() {} }
