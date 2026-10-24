//go:build windows

package cmd

import (
	"os"

	"golang.org/x/sys/windows"
)

// isConsole reports whether the given file is attached to the console device.
// GetConsoleMode succeeds only for real console handles; it fails for pipes,
// redirected files and NUL, even when conhost reports them as character
// devices.
func isConsole(f *os.File) bool {
	var mode uint32
	if err := windows.GetConsoleMode(windows.Handle(f.Fd()), &mode); err != nil {
		return false
	}
	return true
}

// stdinIsConsole reports whether os.Stdin is a real console. That is exactly
// the cmd.exe for /f case where stdin is redirected but conhost misreports
// it, so the picker must not start.
func stdinIsConsole() bool {
	return isConsole(os.Stdin)
}

// stdoutIsConsoleDefault reports whether os.Stdout is a real console. When it
// is, no wrapper (PowerShell $(), cmd for /f) is capturing stdout, so the
// printed cd line will not be eval-ed and the user gets a hint instead of a
// silent no-op jump.
func stdoutIsConsoleDefault() bool {
	return isConsole(os.Stdout)
}
