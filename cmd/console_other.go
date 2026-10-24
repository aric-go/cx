//go:build !windows

package cmd

// stdinIsConsole reports whether os.Stdin is attached to the console device.
// On non-Windows platforms the ModeCharDevice check in stdinIsTerminal is
// sufficient: a pipe or redirected file never reports a character device.
func stdinIsConsole() bool {
	return true
}

// stdoutIsConsoleDefault is only consulted on Windows (guarded by GOOS in
// warnUnwrappedCd), so on other platforms it stays false and never fires.
func stdoutIsConsoleDefault() bool {
	return false
}
