package cmd

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"cx/internal/picker"
	"cx/utils"
)

// useTempHome points the home directory at an isolated temp dir so tests
// never touch the real user's ~/.config/cx/config.yml.
func useTempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", home)
	}
	return home
}

func writeDirs(t *testing.T, dirs []utils.DirEntry) {
	t.Helper()
	path, err := utils.ConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := utils.SaveDirsTo(path, dirs); err != nil {
		t.Fatalf("SaveDirsTo: %v", err)
	}
}

// withStubPicker replaces the interactive selector for the duration of a test.
func withStubPicker(t *testing.T, pick func([]string) (int, error)) func() []string {
	t.Helper()
	orig := selectDir
	t.Cleanup(func() { selectDir = orig })

	var offered []string
	selectDir = func(names []string) (int, error) {
		offered = append([]string(nil), names...)
		return pick(names)
	}
	return func() []string { return offered }
}

func pickIndex(t *testing.T, want string) func([]string) (int, error) {
	t.Helper()
	return func(names []string) (int, error) {
		for i, name := range names {
			if name == want {
				return i, nil
			}
		}
		t.Fatalf("option %q not offered; got %v", want, names)
		return -1, nil
	}
}

func boolString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// runRootForTest runs the root command's jump flow with captured output.
func runRootForTest(t *testing.T, dryRun, exists bool) (stdout, stderr string, err error) {
	t.Helper()
	return runRootArgsForTest(t, dryRun, exists, true, nil)
}

func runRootArgsForTest(t *testing.T, dryRun, exists, tty bool, args []string) (stdout, stderr string, err error) {
	t.Helper()
	var cdBuf, errBuf bytes.Buffer
	origOut, origTTY := cdOut, stdinIsTTY
	cdOut = &cdBuf
	stdinIsTTY = func() bool { return tty }
	rootCmd.SetErr(&errBuf)
	t.Cleanup(func() {
		cdOut = origOut
		stdinIsTTY = origTTY
		rootCmd.SetErr(nil)
		_ = rootCmd.Flags().Set("dry-run", "false")
		_ = rootCmd.Flags().Set("exists", "false")
	})
	if err := rootCmd.Flags().Set("dry-run", boolString(dryRun)); err != nil {
		t.Fatal(err)
	}
	if err := rootCmd.Flags().Set("exists", boolString(exists)); err != nil {
		t.Fatal(err)
	}
	err = runJump(rootCmd, args)
	return cdBuf.String(), errBuf.String(), err
}

func TestRunJumpPrintsCdLine(t *testing.T) {
	home := useTempHome(t)
	dir := filepath.Join(home, "picked dir")
	writeDirs(t, []utils.DirEntry{{Name: "work", Path: dir}, {Name: "blog", Path: "/tmp/blog"}})
	offered := withStubPicker(t, pickIndex(t, "work"))

	stdout, stderr, err := runRootForTest(t, false, false)
	if err != nil {
		t.Fatalf("runJump: %v", err)
	}
	if got := offered(); !reflect.DeepEqual(got, []string{"blog", "work"}) {
		t.Fatalf("picker offered %v, want the sorted option list", got)
	}
	if want := "cd \"" + dir + "\"\n"; stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	if stderr != "" {
		t.Fatalf("unexpected stderr: %q", stderr)
	}
}

func TestRunJumpDryRunWritesStderrOnly(t *testing.T) {
	home := useTempHome(t)
	dir := filepath.Join(home, "work")
	writeDirs(t, []utils.DirEntry{{Name: "work", Path: dir}})
	withStubPicker(t, pickIndex(t, "work"))

	stdout, stderr, err := runRootForTest(t, true, false)
	if err != nil {
		t.Fatalf("runJump: %v", err)
	}
	if stdout != "" {
		t.Fatalf("dry-run must keep stdout empty (eval would run the path), got %q", stdout)
	}
	if stderr != dir+"\n" {
		t.Fatalf("stderr = %q, want %q", stderr, dir+"\n")
	}
}

func TestRunJumpExistsFailsOnMissingDir(t *testing.T) {
	home := useTempHome(t)
	missing := filepath.Join(home, "does-not-exist")
	writeDirs(t, []utils.DirEntry{{Name: "gone", Path: missing}})
	withStubPicker(t, pickIndex(t, "gone"))

	if _, _, err := runRootForTest(t, false, true); err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("expected exists error, got %v", err)
	}
}

func TestRunJumpAbortedIsSilentSuccess(t *testing.T) {
	useTempHome(t)
	writeDirs(t, []utils.DirEntry{{Name: "work", Path: "/w"}})
	withStubPicker(t, func([]string) (int, error) { return -1, picker.ErrAborted })

	stdout, stderr, err := runRootForTest(t, false, false)
	if err != nil {
		t.Fatalf("aborted selection should exit quietly, got %v", err)
	}
	if stdout != "" || stderr != "" {
		t.Fatalf("aborted selection must print nothing, got stdout=%q stderr=%q", stdout, stderr)
	}
}

func TestRunJumpExplicitAliasSkipsPicker(t *testing.T) {
	home := useTempHome(t)
	dir := filepath.Join(home, "work dir")
	writeDirs(t, []utils.DirEntry{{Name: "work", Path: dir}, {Name: "blog", Path: "/tmp/blog"}})

	called := false
	withStubPicker(t, func([]string) (int, error) {
		called = true
		return 0, nil
	})

	stdout, stderr, err := runRootArgsForTest(t, false, false, false, []string{"work"})
	if err != nil {
		t.Fatalf("runJump: %v", err)
	}
	if called {
		t.Fatal("picker must not run when an alias is given")
	}
	if want := "cd \"" + dir + "\"\n"; stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	if stderr != "" {
		t.Fatalf("unexpected stderr: %q", stderr)
	}
}

func TestRunJumpExplicitAliasDryRunAndExists(t *testing.T) {
	home := useTempHome(t)
	dir := filepath.Join(home, "work")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(home, "gone")
	writeDirs(t, []utils.DirEntry{{Name: "work", Path: dir}, {Name: "gone", Path: missing}})

	stdout, stderr, err := runRootArgsForTest(t, true, true, false, []string{"work"})
	if err != nil {
		t.Fatalf("runJump: %v", err)
	}
	if stdout != "" || stderr != dir+"\n" {
		t.Fatalf("dry-run alias jump: stdout=%q stderr=%q", stdout, stderr)
	}

	if _, _, err := runRootArgsForTest(t, false, true, false, []string{"gone"}); err == nil ||
		!strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("expected exists error for alias, got %v", err)
	}
}

// TestWarnUnwrappedCd pins the Windows hint: when stdout is a console (no
// PowerShell wrapper capturing it), the cd line is followed by a stderr hint.
// POSIX and captured stdout stay silent.
func TestWarnUnwrappedCd(t *testing.T) {
	writeDirs(t, []utils.DirEntry{{Name: "work", Path: "/w"}})

	run := func(goos string, outConsole bool) (string, string) {
		stdout, stderr, err := runWithGOOS(t, goos, outConsole, []string{"work"})
		if err != nil {
			t.Fatalf("runJump: %v", err)
		}
		return stdout, stderr
	}

	stdout, stderr := run("windows", true)
	if !strings.Contains(stdout, `cd "/w"`) {
		t.Fatalf("cd line missing on stdout: %q", stdout)
	}
	if !strings.Contains(stderr, "$PROFILE") {
		t.Fatalf("stderr hint missing PowerShell profile guidance:\n%s", stderr)
	}

	_, stderr = run("windows", false)
	if stderr != "" {
		t.Fatalf("captured stdout must stay silent, got %q", stderr)
	}

	_, stderr = run("darwin", true)
	if stderr != "" {
		t.Fatalf("POSIX must not hint, got %q", stderr)
	}
}

func runWithGOOS(t *testing.T, goos string, outConsole bool, args []string) (string, string, error) {
	t.Helper()
	var cdBuf, errBuf bytes.Buffer
	origOut, origGOOS, origOutConsole := cdOut, runtimeGOOS, stdoutIsConsole
	cdOut = &cdBuf
	runtimeGOOS = goos
	stdoutIsConsole = func() bool { return outConsole }
	rootCmd.SetErr(&errBuf)
	t.Cleanup(func() {
		cdOut = origOut
		runtimeGOOS = origGOOS
		stdoutIsConsole = origOutConsole
		rootCmd.SetErr(nil)
	})
	err := runJump(rootCmd, args)
	return cdBuf.String(), errBuf.String(), err
}

func TestRunJumpUnknownAliasFails(t *testing.T) {
	writeDirs(t, []utils.DirEntry{{Name: "work", Path: "/w"}})

	stdout, _, err := runRootArgsForTest(t, false, false, false, []string{"nope"})
	if err == nil || !strings.Contains(err.Error(), `no directory alias named "nope"`) {
		t.Fatalf("expected unknown alias error, got %v", err)
	}
	if stdout != "" {
		t.Fatalf("failed lookup must print nothing on stdout, got %q", stdout)
	}
}

func TestRunJumpNoAliasNonTTYErrors(t *testing.T) {
	writeDirs(t, []utils.DirEntry{{Name: "work", Path: "/w"}})
	withStubPicker(t, func([]string) (int, error) {
		t.Fatal("picker must not run without a terminal")
		return 0, nil
	})

	stdout, _, err := runRootArgsForTest(t, false, false, false, nil)
	if err == nil || !strings.Contains(err.Error(), "stdin is not a terminal") {
		t.Fatalf("expected non-TTY error, got %v", err)
	}
	if stdout != "" {
		t.Fatalf("stdout must stay empty, got %q", stdout)
	}
}

func TestLookupEntryDuplicateNamesFirstSorted(t *testing.T) {
	dirs := []utils.DirEntry{
		{Name: "dup", Path: "/second"},
		{Name: "dup", Path: "/first"},
	}
	entry, err := lookupEntry(dirs, "dup")
	if err != nil {
		t.Fatal(err)
	}
	if entry.Path != "/second" {
		t.Fatalf("got %#v, want the first config-order duplicate", entry)
	}
}

func TestRunJumpDuplicateNamesResolveByIndex(t *testing.T) {
	home := useTempHome(t)
	first := filepath.Join(home, "first")
	second := filepath.Join(home, "second")
	writeDirs(t, []utils.DirEntry{
		{Name: "dup", Path: first},
		{Name: "dup", Path: second},
	})

	offered := withStubPicker(t, func(names []string) (int, error) {
		if len(names) != 2 {
			t.Fatalf("expected 2 options, got %v", names)
		}
		return 1, nil
	})

	stdout, _, err := runRootForTest(t, false, false)
	if err != nil {
		t.Fatalf("runJump: %v", err)
	}
	if want := "cd \"" + second + "\"\n"; stdout != want {
		t.Fatalf("stdout = %q, want the second entry %q", stdout, want)
	}
	if !strings.Contains(strings.Join(offered(), "|"), second) {
		t.Fatalf("duplicate labels should include the path: %v", offered())
	}
}

func TestOptionLabelsDisambiguateDuplicates(t *testing.T) {
	labels := optionLabels([]utils.DirEntry{
		{Name: "a", Path: "/one"},
		{Name: "a", Path: "/two"},
		{Name: "b", Path: "/three"},
	})
	want := []string{"a  (/one)", "a  (/two)", "b"}
	if !reflect.DeepEqual(labels, want) {
		t.Fatalf("got %v want %v", labels, want)
	}
}

func TestSelectDirWithNoDirsFails(t *testing.T) {
	if _, err := picker.SelectDir(nil); err == nil || !strings.Contains(err.Error(), "no directories configured") {
		t.Fatalf("expected no-directories error, got %v", err)
	}
}

func TestRunListSorted(t *testing.T) {
	useTempHome(t)
	dirs := []utils.DirEntry{{Name: "zeta", Path: "/z"}, {Name: "alpha", Path: "/a"}, {Name: "mid", Path: "/m"}}
	writeDirs(t, dirs)

	var out bytes.Buffer
	listCmd.SetOut(&bytes.Buffer{})
	listCmd.SetErr(&out)
	t.Cleanup(func() {
		listCmd.SetOut(nil)
		listCmd.SetErr(nil)
	})
	if err := runList(listCmd, nil); err != nil {
		t.Fatalf("runList: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected header + 3 rows, got %q", out.String())
	}
	if !strings.HasPrefix(lines[0], "NAME") {
		t.Fatalf("missing header: %q", lines[0])
	}
	order := []string{"alpha", "mid", "zeta"}
	for i, name := range order {
		if !strings.HasPrefix(strings.TrimSpace(lines[i+1]), name) {
			t.Fatalf("row %d = %q, want name %q", i, lines[i+1], name)
		}
	}
}

func TestRunListShowsResolvedPaths(t *testing.T) {
	home := useTempHome(t)
	writeDirs(t, []utils.DirEntry{{Name: "github", Path: "$HOME/github"}})

	var out bytes.Buffer
	listCmd.SetOut(&bytes.Buffer{})
	listCmd.SetErr(&out)
	t.Cleanup(func() {
		listCmd.SetOut(nil)
		listCmd.SetErr(nil)
	})
	if err := runList(listCmd, nil); err != nil {
		t.Fatalf("runList: %v", err)
	}
	if want := filepath.Join(home, "github"); !strings.Contains(out.String(), want) {
		t.Fatalf("expected resolved path %q in list output:\n%s", want, out.String())
	}
	if strings.Contains(out.String(), "$HOME") {
		t.Fatalf("list output should show the expanded path:\n%s", out.String())
	}
}

func TestRunInitReportsCreatedAndExisting(t *testing.T) {
	home := useTempHome(t)

	runInitForOutput := func() string {
		var errBuf bytes.Buffer
		initCmd.SetOut(&bytes.Buffer{})
		initCmd.SetErr(&errBuf)
		t.Cleanup(func() {
			initCmd.SetOut(nil)
			initCmd.SetErr(nil)
		})
		if err := runInit(initCmd, nil); err != nil {
			t.Fatalf("runInit: %v", err)
		}
		return errBuf.String()
	}

	first := runInitForOutput()
	if !strings.Contains(first, "created") || !strings.Contains(first, "$HOME/github") {
		t.Fatalf("first run should report creation, got %q", first)
	}
	if !strings.Contains(first, "cx() {") {
		t.Fatalf("first run should print the cx snippet, got %q", first)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "cx", "config.yml")); err != nil {
		t.Fatalf("config not created: %v", err)
	}

	second := runInitForOutput()
	if !strings.Contains(second, "already exists") {
		t.Fatalf("second run should report the existing file, got %q", second)
	}
	if !strings.Contains(second, "cx() {") {
		t.Fatalf("second run should also print the cx snippet, got %q", second)
	}
}

func restoreSnippetHook() {
	printShellSnippetForTest = func(errOut io.Writer, goos, bin string) {
		snippet, hint := utils.ShellSnippetFor(goos, bin)
		fmt.Fprintf(errOut, "\n%s\n", hint)
		fmt.Fprint(errOut, snippet)
		switch goos {
		case "windows":
			fmt.Fprintf(errOut, "\nthen restart PowerShell (or re-open the profile).\n")
		default:
			fmt.Fprintf(errOut, "\nthen \"source ~/.zshrc\" or open a new shell.\n")
		}
	}
}

func TestInitSnippetPrintedOnStderr(t *testing.T) {
	useTempHome(t)

	const fakeBin = "/opt/cx/bin/cx"
	printShellSnippetForTest = func(errOut io.Writer, _, _ string) {
		snippet, hint := utils.ShellSnippetFor(runtime.GOOS, fakeBin)
		fmt.Fprintf(errOut, "\n%s\n", hint)
		fmt.Fprint(errOut, snippet)
	}
	t.Cleanup(restoreSnippetHook)

	runInitCapture := func() (string, string) {
		var outBuf, errBuf bytes.Buffer
		initCmd.SetOut(&outBuf)
		initCmd.SetErr(&errBuf)
		t.Cleanup(func() {
			initCmd.SetOut(nil)
			initCmd.SetErr(nil)
		})
		if err := runInit(initCmd, nil); err != nil {
			t.Fatalf("runInit: %v", err)
		}
		return outBuf.String(), errBuf.String()
	}

	stdout, stderr := runInitCapture()
	if stdout != "" {
		t.Fatalf("stdout must stay empty, got %q", stdout)
	}
	for _, want := range []string{"cx() {", `gopath_bin="` + fakeBin + `"`, "eval"} {
		if !strings.Contains(stderr, want) {
			t.Fatalf("stderr missing %q:\n%s", want, stderr)
		}
	}
	if strings.Contains(stderr, ":cx()") {
		t.Fatalf("snippet must use the bare cx() form:\n%s", stderr)
	}

	_, stderr = runInitCapture()
	if !strings.Contains(stderr, "cx() {") {
		t.Fatalf("exists run must still print the snippet:\n%s", stderr)
	}

	if err := initCmd.Flags().Set("force", "true"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := initCmd.Flags().Set("force", "false"); err != nil {
			t.Fatal(err)
		}
	})
	_, stderr = runInitCapture()
	if !strings.Contains(stderr, "cx() {") {
		t.Fatalf("force run must still print the snippet:\n%s", stderr)
	}
}
