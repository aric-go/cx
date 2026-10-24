// Package assets holds the embedded wrapper-snippet templates printed or
// written by cx init. Placeholders use a {{BIN}} marker that callers replace
// with the resolved binary path.
package assets

import (
	_ "embed"
	"strings"
)

//go:embed snippet_posix.sh.txt
var snippetPOSIX string

//go:embed snippet_powershell.ps1.txt
var snippetPowerShell string

//go:embed cx.cmd.tpl
var cmdWrapper string

// binMarker is the placeholder the template files use for the binary path.
const binMarker = "{{BIN}}"

func fill(tpl, bin string) string {
	return strings.ReplaceAll(tpl, binMarker, bin)
}

// SnippetPOSIX returns the bash/zsh cx() function with bin substituted.
func SnippetPOSIX(bin string) string { return fill(snippetPOSIX, bin) }

// SnippetPowerShell returns the PowerShell function with bin substituted.
func SnippetPowerShell(bin string) string { return fill(snippetPowerShell, bin) }

// CmdWrapper returns the cx.cmd batch content (no placeholders; the wrapper
// resolves its sibling cx.core.exe via %~dp0 at runtime).
func CmdWrapper() string { return cmdWrapper }
