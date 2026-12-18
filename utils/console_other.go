//go:build !windows

package utils

// StdinIsConsole reports whether os.Stdin is attached to the console device.
// On non-Windows platforms the ModeCharDevice check in StdinIsTerminal is
// sufficient: a pipe or redirected file never reports a character device.
func StdinIsConsole() bool {
	return true
}

// StdoutIsConsole is only consulted on Windows (guarded by GOOS in the caller),
// so on other platforms it stays false and never fires.
func StdoutIsConsole() bool {
	return false
}
