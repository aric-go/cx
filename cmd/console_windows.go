//go:build windows

package cmd

import (
	"os"

	"golang.org/x/sys/windows"
)

// stdinIsConsole reports whether os.Stdin is attached to the console device.
// GetConsoleMode succeeds only for real console handles; it fails for pipes,
// redirected files and NUL, even when conhost reports them as character
// devices. That is exactly the cmd.exe for /f case, where the picker would
// otherwise start and produce uncaptured output.
func stdinIsConsole() bool {
	var mode uint32
	if err := windows.GetConsoleMode(windows.Handle(os.Stdin.Fd()), &mode); err != nil {
		return false
	}
	return true
}
