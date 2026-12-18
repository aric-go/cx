package utils

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"cx/internal/assets"
)

// shellQuoteReplacer escapes characters that are special inside double quotes.
var shellQuoteReplacer = strings.NewReplacer(
	`\`, `\\`,
	`"`, `\"`,
	`$`, `\$`,
	"`", "\\`",
	"\n", " ",
	"\r", " ",
)

// FormatCdLine renders a cd command with double quotes so paths containing
// spaces work. Shell-special characters are escaped for eval. Newlines cannot
// survive a single command line, so they are replaced with spaces here as a
// defensive measure; NormalizeDir already rejects them.
func FormatCdLine(dir string) string {
	return `cd "` + shellQuoteReplacer.Replace(dir) + `"`
}

// QuoteIfNeeded double-quotes a binary path for the embedded snippets unless
// it is already quoted.
func QuoteIfNeeded(bin string) string {
	if strings.HasPrefix(bin, `"`) && strings.HasSuffix(bin, `"`) {
		return bin
	}
	return fmt.Sprintf("%q", bin)
}

// ShellSnippetPOSIX renders the bash/zsh cx() function with bin substituted.
// An empty bin falls back to the bare "cx" command name.
func ShellSnippetPOSIX(bin string) string {
	if bin == "" {
		bin = "cx"
	}
	return assets.SnippetPOSIX(QuoteIfNeeded(bin))
}

// ShellSnippetPowerShell renders the PowerShell cx function with bin
// substituted. bin is the full path to the real binary (cx.exe on Windows);
// an empty bin falls back to the documented C:\bin\cx.exe layout.
func ShellSnippetPowerShell(bin string) string {
	if bin == "" {
		bin = `C:\bin\cx.exe`
	}
	return assets.SnippetPowerShell(QuoteIfNeeded(bin))
}

// ShellSnippetFor returns the platform-appropriate wrapper snippet and paste
// hint: PowerShell on Windows, POSIX elsewhere.
func ShellSnippetFor(goos, bin string) (snippet, hint string) {
	if goos == "windows" {
		return ShellSnippetPowerShell(bin),
			"add the jump function to your PowerShell profile ($PROFILE):\n"
	}
	return ShellSnippetPOSIX(bin),
		"add the jump function to your ~/.bashrc or ~/.zshrc:\n"
}

// BinaryPath resolves the cx binary path for the shell snippet: `which cx`
// first, falling back to the running executable's path.
func BinaryPath() string {
	if out, err := exec.Command("which", "cx").Output(); err == nil {
		p := strings.TrimSpace(string(out))
		if p != "" {
			return p
		}
	}
	if self, err := os.Executable(); err == nil {
		return self
	}
	return "cx"
}

// WindowsBinaryPath resolves cx.exe's full path for the PowerShell snippet:
// exec.LookPath finds it on PATH; os.Executable is the fallback for a direct
// invocation.
func WindowsBinaryPath() string {
	if p, err := exec.LookPath("cx.exe"); err == nil && p != "" {
		return p
	}
	if self, err := os.Executable(); err == nil {
		return self
	}
	return ""
}
