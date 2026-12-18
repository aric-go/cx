// Package assets holds the embedded shell-wrapper snippets printed by
// cx init. Placeholders use a {{BIN}} marker replaced with the binary path.
package assets

import (
	_ "embed"
	"strings"
)

//go:embed snippet_posix.sh.txt
var snippetPOSIX string

//go:embed snippet_powershell.ps1.txt
var snippetPowerShell string

// binMarker is the placeholder the template files use for the binary path.
const binMarker = "{{BIN}}"

func fill(tpl, bin string) string {
	return strings.ReplaceAll(tpl, binMarker, bin)
}

// SnippetPOSIX returns the bash/zsh cx() function with bin substituted.
func SnippetPOSIX(bin string) string { return fill(snippetPOSIX, bin) }

// SnippetPowerShell returns the PowerShell cx function with bin substituted.
func SnippetPowerShell(bin string) string { return fill(snippetPowerShell, bin) }
