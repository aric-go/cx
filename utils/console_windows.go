//go:build windows

package utils

import (
	"os"

	"golang.org/x/sys/windows"
)

// IsConsole reports whether the given file is attached to the console device.
// GetConsoleMode succeeds only for real console handles; it fails for pipes,
// redirected files and NUL, even when conhost reports them as character
// devices.
func IsConsole(f *os.File) bool {
	var mode uint32
	if err := windows.GetConsoleMode(windows.Handle(f.Fd()), &mode); err != nil {
		return false
	}
	return true
}

// StdinIsConsole reports whether os.Stdin is a real console. A redirected or
// piped stdin must not start the picker: survey would try to read keypresses
// from a stream that has none.
func StdinIsConsole() bool {
	return IsConsole(os.Stdin)
}

// StdoutIsConsole reports whether os.Stdout is a real console. When it is, no
// wrapper (PowerShell $()) is capturing stdout, so a printed cd line will not
// be eval-ed and the user gets a hint instead of a silent no-op jump.
func StdoutIsConsole() bool {
	return IsConsole(os.Stdout)
}
