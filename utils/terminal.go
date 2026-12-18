package utils

import "os"

// StdinIsTerminal reports whether stdin is a real interactive console. When
// it is not, the survey picker cannot read keypresses and the alias argument
// is required instead.
//
// os.Stdin's ModeCharDevice check alone is not enough on Windows: for a pipe
// conhost can still report the handle as a character device. The reliable
// check there is whether GetConsoleMode succeeds on the handle, which fails
// for pipes and redirected files regardless of the mode bits.
func StdinIsTerminal() bool {
	if !StdinIsConsole() {
		return false
	}
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
