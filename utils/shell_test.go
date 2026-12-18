package utils

import (
	"strings"
	"testing"
)

func TestFormatCdLine(t *testing.T) {
	cases := []struct{ dir, want string }{
		{"/tmp/work", `cd "/tmp/work"`},
		{"/tmp/work dir", `cd "/tmp/work dir"`},
		{`/tmp/quo"te`, `cd "/tmp/quo\"te"`},
		{`/tmp/dol$lar`, `cd "/tmp/dol\$lar"`},
		{`/tmp/back\slash`, `cd "/tmp/back\\slash"`},
		{"/tmp/back`tick", "cd \"/tmp/back\\`tick\""},
		{"/tmp/two\nlines", `cd "/tmp/two lines"`},
		{"/tmp/cr\rhere", `cd "/tmp/cr here"`},
	}
	for _, tc := range cases {
		if got := FormatCdLine(tc.dir); got != tc.want {
			t.Errorf("FormatCdLine(%q) = %q, want %q", tc.dir, got, tc.want)
		}
	}
}

// TestShellSnippetForPlatform pins both platform snippet forms: the bare
// POSIX cx() function and the PowerShell function calling cx.exe directly.
func TestShellSnippetForPlatform(t *testing.T) {
	const posixBin = "/usr/local/bin/cx"
	const winBin = `C:\bin\cx.exe`

	posix, posixHint := ShellSnippetFor("darwin", posixBin)
	if !strings.Contains(posix, "cx() {") || !strings.Contains(posix, `gopath_bin="`+posixBin+`"`) {
		t.Fatalf("POSIX snippet wrong:\n%s", posix)
	}
	if strings.Contains(posix, "function ") {
		t.Fatalf("POSIX snippet must not use the function keyword:\n%s", posix)
	}
	if !strings.Contains(posixHint, "~/.bashrc") {
		t.Fatalf("POSIX hint must mention bashrc/zshrc: %q", posixHint)
	}

	win, winHint := ShellSnippetFor("windows", winBin)
	// QuoteIfNeeded doubles backslashes (Go %q) for the PowerShell path.
	psQuoted := strings.ReplaceAll(winBin, `\`, `\\`)
	if !strings.Contains(win, "function global:cx {") ||
		!strings.Contains(win, `Invoke-Expression "$( & "`+psQuoted+`" @args )"`) {
		t.Fatalf("PowerShell snippet wrong:\n%s", win)
	}
	// Windows setup is PowerShell-only: no batch syntax anywhere.
	if strings.Contains(win, "for /f") || strings.Contains(win, "@echo off") {
		t.Fatalf("PowerShell snippet must not contain batch syntax:\n%s", win)
	}
	if !strings.Contains(winHint, "$PROFILE") {
		t.Fatalf("Windows hint must mention $PROFILE: %q", winHint)
	}

	// Empty bin degrades to the documented layout path (cx.exe on Windows).
	fallback, _ := ShellSnippetFor("windows", "")
	if !strings.Contains(fallback, "cx.exe") {
		t.Fatalf("empty bin should fall back to cx.exe:\n%s", fallback)
	}
	posixFallback, _ := ShellSnippetFor("linux", "")
	if !strings.Contains(posixFallback, `gopath_bin="cx"`) {
		t.Fatalf("empty bin on POSIX should fall back to cx:\n%s", posixFallback)
	}
}
