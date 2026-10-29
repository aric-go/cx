package cmd

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"cx/internal/picker"
)

// writeDirs writes entries to the temp HOME's config file.
func writeDirs(t *testing.T, dirs []DirEntry) {
	t.Helper()
	path, err := ConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := saveDirsTo(path, dirs); err != nil {
		t.Fatalf("saveDirsTo: %v", err)
	}
}

// useTempHome points the home directory at an isolated temp dir so tests
// never touch the real user's ~/.config/cx/config.yml or shell rc files.
// os.UserHomeDir reads $HOME on darwin/Linux but USERPROFILE on Windows, so
// the right variable must be cleared/overridden per platform; otherwise a
// real Windows run would write to the user's actual profile.
func useTempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", home)
	}
	return home
}

func TestConfigPath(t *testing.T) {
	home := useTempHome(t)
	got, err := ConfigPath()
	if err != nil {
		t.Fatalf("ConfigPath: %v", err)
	}
	want := filepath.Join(home, ".config", "cx", "config.yml")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSaveLoadDirsRoundTrip(t *testing.T) {
	home := useTempHome(t)
	in := []DirEntry{
		{Name: "backup", Path: "/Users/me/github/macos-backup"},
		{Name: "katana-web", Path: "/Users/me/work-pearus/katana-web"},
	}
	writeDirs(t, in)

	// File lives at $HOME/.config/cx/config.yml and contains only the paths list.
	configPath := filepath.Join(home, ".config", "cx", "config.yml")
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("config file not created: %v", err)
	}
	if !strings.Contains(string(raw), "paths:") {
		t.Fatalf("expected paths key, got:\n%s", raw)
	}
	if strings.Contains(string(raw), "name: cx") {
		t.Fatalf("unexpected top-level name key:\n%s", raw)
	}

	out, err := LoadDirs()
	if err != nil {
		t.Fatalf("LoadDirs: %v", err)
	}
	if !reflect.DeepEqual(in, out) {
		t.Fatalf("round trip mismatch:\n got %#v\nwant %#v", out, in)
	}
}

func TestLoadDirsFromExistingConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	content := `name: cx
paths:
  - name: backup
    path: ~/github/macos-backup
  - name: katana-web
    path: ~/work-pearus/katana-web
  - name: katana-server
    path: ~/work-pearus/katana-server
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	dirs, err := loadDirsFrom(path)
	if err != nil {
		t.Fatalf("loadDirsFrom: %v", err)
	}
	want := []DirEntry{
		{Name: "backup", Path: "~/github/macos-backup"},
		{Name: "katana-web", Path: "~/work-pearus/katana-web"},
		{Name: "katana-server", Path: "~/work-pearus/katana-server"},
	}
	if !reflect.DeepEqual(dirs, want) {
		t.Fatalf("got %#v want %#v", dirs, want)
	}
}

func TestSaveDirsToReplacesWholeFile(t *testing.T) {
	home := useTempHome(t)
	configPath := filepath.Join(home, ".config", "cx", "config.yml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatal(err)
	}
	old := "name: cx\npaths:\n  - name: old\n    path: /old\n"
	if err := os.WriteFile(configPath, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}

	writeDirs(t, []DirEntry{{Name: "new", Path: "/new"}})
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "name: cx") || strings.Contains(string(raw), "/old") {
		t.Fatalf("expected only new paths content, got:\n%s", raw)
	}
	dirs, err := LoadDirs()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(dirs, []DirEntry{{Name: "new", Path: "/new"}}) {
		t.Fatalf("got %#v", dirs)
	}
}

func TestLoadDirsMissingFileIsEmpty(t *testing.T) {
	useTempHome(t)
	dirs, err := LoadDirs()
	if err != nil {
		t.Fatalf("LoadDirs: %v", err)
	}
	if len(dirs) != 0 {
		t.Fatalf("expected no entries, got %#v", dirs)
	}
}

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
		if got := formatCdLine(tc.dir); got != tc.want {
			t.Errorf("formatCdLine(%q) = %q, want %q", tc.dir, got, tc.want)
		}
	}
}

func TestSortedDirs(t *testing.T) {
	in := []DirEntry{{Name: "zeta"}, {Name: "alpha"}, {Name: "mid"}}
	got := sortedDirs(in)
	names := []string{got[0].Name, got[1].Name, got[2].Name}
	if !reflect.DeepEqual(names, []string{"alpha", "mid", "zeta"}) {
		t.Fatalf("got %v", names)
	}
	// Original slice must stay untouched.
	if in[0].Name != "zeta" {
		t.Fatalf("sortedDirs mutated its input: %#v", in)
	}
}

func TestNormalizeDirExpandsTilde(t *testing.T) {
	home := useTempHome(t)
	got, err := normalizeDir("~/proj")
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(home, "proj") {
		t.Fatalf("got %q", got)
	}
}

func TestNormalizeDirMakesRelativeAbsolute(t *testing.T) {
	useTempHome(t)
	got, err := normalizeDir("relative/dir")
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(got) || !strings.HasSuffix(got, filepath.Join("relative", "dir")) {
		t.Fatalf("got %q", got)
	}
}

// withStubPicker replaces the interactive selector for the duration of a test.
// The returned func reports the option list the picker was given.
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

// pickIndex returns a stub that selects the named option, failing the test when
// the option is absent. Duplicates resolve to the first occurrence.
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

// runRootForTest runs the root command's jump flow with captured output.
// cd lines land in cdOut; help/errors/prompts use the command's writers.
// stdinIsTTY is stubbed true so the interactive path is exercised.
func runRootForTest(t *testing.T, dryRun, exists bool) (stdout, stderr string, err error) {
	t.Helper()
	return runRootArgsForTest(t, dryRun, exists, true, nil)
}

// runRootArgsForTest is runRootForTest with explicit alias args and TTY state.
func runRootArgsForTest(t *testing.T, dryRun, exists, tty bool, args []string) (stdout, stderr string, err error) {
	t.Helper()
	var cdBuf, errBuf bytes.Buffer
	origOut := cdOut
	origTTY := stdinIsTTY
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

func boolString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func TestRunJumpPrintsCdLine(t *testing.T) {
	home := useTempHome(t)
	dir := filepath.Join(home, "picked dir")
	writeDirs(t, []DirEntry{{Name: "work", Path: dir}, {Name: "blog", Path: "/tmp/blog"}})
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
	writeDirs(t, []DirEntry{{Name: "work", Path: dir}})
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
	writeDirs(t, []DirEntry{{Name: "gone", Path: missing}})
	withStubPicker(t, pickIndex(t, "gone"))

	if _, _, err := runRootForTest(t, false, true); err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("expected exists error, got %v", err)
	}
}

func TestRunJumpAbortedIsSilentSuccess(t *testing.T) {
	useTempHome(t)
	writeDirs(t, []DirEntry{{Name: "work", Path: "/w"}})
	withStubPicker(t, func([]string) (int, error) { return -1, picker.ErrAborted })

	stdout, stderr, err := runRootForTest(t, false, false)
	if err != nil {
		t.Fatalf("aborted selection should exit quietly, got %v", err)
	}
	if stdout != "" || stderr != "" {
		t.Fatalf("aborted selection must print nothing, got stdout=%q stderr=%q", stdout, stderr)
	}
}

// TestRunJumpExplicitAliasSkipsPicker covers the non-interactive path used by
// the cmd.exe wrapper, where stdin is a pipe and the picker cannot run.
func TestRunJumpExplicitAliasSkipsPicker(t *testing.T) {
	home := useTempHome(t)
	dir := filepath.Join(home, "work dir")
	writeDirs(t, []DirEntry{{Name: "work", Path: dir}, {Name: "blog", Path: "/tmp/blog"}})

	called := false
	withStubPicker(t, func([]string) (int, error) {
		called = true
		return 0, nil
	})

	// tty=false plus an alias arg: the picker must not be consulted.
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
	miss := filepath.Join(home, "gone")
	writeDirs(t, []DirEntry{{Name: "work", Path: dir}, {Name: "gone", Path: miss}})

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
// wrapper is capturing stdout, e.g. plain `cx <alias>` resolving to cx.exe
// via PATHEXT), the cd line is followed by a stderr hint. POSIX and captured
// stdout stay silent.
func TestWarnUnwrappedCd(t *testing.T) {
	writeDirs(t, []DirEntry{{Name: "work", Path: "/w"}})

	run := func(goos string, outConsole bool) (string, string) {
		stdout, stderr, err := runWithGOOS(t, goos, outConsole, []string{"work"})
		if err != nil {
			t.Fatalf("runJump: %v", err)
		}
		return stdout, stderr
	}

	// Windows + console stdout: hint fires.
	stdout, stderr := run("windows", true)
	if !strings.Contains(stdout, `cd "/w"`) {
		t.Fatalf("cd line missing on stdout: %q", stdout)
	}
	if !strings.Contains(stderr, "cx <alias>") {
		t.Fatalf("stderr hint missing:\n%s", stderr)
	}

	// Windows + captured stdout (PowerShell $() / for /f): silent.
	_, stderr = run("windows", false)
	if stderr != "" {
		t.Fatalf("captured stdout must stay silent, got %q", stderr)
	}

	// POSIX: never a hint.
	_, stderr = run("darwin", true)
	if stderr != "" {
		t.Fatalf("POSIX must not hint, got %q", stderr)
	}
}

// runWithGOOS runs runJump with runtime.GOOS and stdoutIsConsole stubbed so
// the warnUnwrappedCd branch is exercised on any platform.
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
	writeDirs(t, []DirEntry{{Name: "work", Path: "/w"}})

	stdout, _, err := runRootArgsForTest(t, false, false, false, []string{"nope"})
	if err == nil || !strings.Contains(err.Error(), `no directory alias named "nope"`) {
		t.Fatalf("expected unknown alias error, got %v", err)
	}
	if stdout != "" {
		t.Fatalf("failed lookup must print nothing on stdout, got %q", stdout)
	}
}

// TestRunJumpNoAliasNonTTYErrors pins the guard that used to hang under the
// cmd.exe for /f pipe: without an alias and without a console, fail fast
// with an actionable message instead of starting the picker.
func TestRunJumpNoAliasNonTTYErrors(t *testing.T) {
	writeDirs(t, []DirEntry{{Name: "work", Path: "/w"}})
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
	dirs := []DirEntry{
		{Name: "dup", Path: "/second"},
		{Name: "dup", Path: "/first"},
	}
	// Sorted order is stable, so the first duplicate in config order wins.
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
	// Same name, different paths: the index must pick the exact entry.
	writeDirs(t, []DirEntry{
		{Name: "dup", Path: first},
		{Name: "dup", Path: second},
	})

	// Sorted order is stable, so both options are "dup"; select the second one.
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
	labels := optionLabels([]DirEntry{
		{Name: "a", Path: "/one"},
		{Name: "a", Path: "/two"},
		{Name: "b", Path: "/three"},
	})
	want := []string{"a  (/one)", "a  (/two)", "b"}
	if !reflect.DeepEqual(labels, want) {
		t.Fatalf("got %v want %v", labels, want)
	}
}

func TestNormalizeDirRejectsNewlines(t *testing.T) {
	useTempHome(t)
	for _, in := range []string{"/tmp/a\nb", "/tmp/a\rb"} {
		if _, err := normalizeDir(in); err == nil {
			t.Fatalf("expected newline rejection for %q", in)
		}
	}
}

func TestNormalizeDirRejectsNewlineFromEnvExpansion(t *testing.T) {
	useTempHome(t)
	// The literal value passes the first check; expansion introduces the
	// newline, which must still be rejected rather than silently replaced.
	t.Setenv("NL", "/tmp/one\ntwo")
	if _, err := normalizeDir("$NL/dir"); err == nil {
		t.Fatal("expected newline rejection after environment expansion")
	}
}

func TestSelectDirWithNoDirsFails(t *testing.T) {
	if _, err := picker.SelectDir(nil); err == nil || !strings.Contains(err.Error(), "no directories configured") {
		t.Fatalf("expected no-directories error, got %v", err)
	}
}

func TestRunListSorted(t *testing.T) {
	useTempHome(t)
	dirs := []DirEntry{{Name: "zeta", Path: "/z"}, {Name: "alpha", Path: "/a"}, {Name: "mid", Path: "/m"}}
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

func TestNormalizeDirExpandsEnvVars(t *testing.T) {
	home := useTempHome(t)
	t.Setenv("MY_ROOT", "/tmp/root")

	cases := []struct{ in, want string }{
		{"$HOME/github", filepath.Join(home, "github")},
		{"${HOME}/github", filepath.Join(home, "github")},
		{"$MY_ROOT/project", "/tmp/root/project"},
		{"~/mixed/$MY_ROOT", filepath.Join(home, "mixed", "/tmp/root")},
	}
	for _, tc := range cases {
		got, err := normalizeDir(tc.in)
		if err != nil {
			t.Fatalf("normalizeDir(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("normalizeDir(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestNormalizeDirHomeFallback covers Windows, where $HOME is often unset and
// the home directory comes from USERPROFILE (os.UserHomeDir). With HOME unset
// (or empty), $HOME in a config entry must still resolve to the home dir
// instead of being swallowed by os.ExpandEnv. On darwin/Linux,
// os.UserHomeDir reads $HOME too, so with HOME empty there is no fallback
// source and expansion legitimately fails with an error.
func TestNormalizeDirHomeFallback(t *testing.T) {
	home := useTempHome(t)
	t.Setenv("HOME", "")

	got, err := normalizeDir("$HOME/github")
	if runtime.GOOS == "windows" {
		// os.UserHomeDir resolves USERPROFILE on Windows even without HOME.
		if err != nil {
			t.Fatalf("normalizeDir: %v", err)
		}
		if got != filepath.Join(home, "github") {
			t.Fatalf("got %q want %q", got, filepath.Join(home, "github"))
		}
		return
	}
	// Unix: no fallback source once HOME is empty, so $HOME expands to an
	// empty string (same as os.ExpandEnv) and the path resolves under "/".
	if err != nil {
		t.Fatalf("normalizeDir: %v", err)
	}
	if strings.Contains(got, "$HOME") {
		t.Fatalf("literal $HOME must not leak into the path, got %q", got)
	}
}

// TestExpandHome is a direct unit test: $HOME resolves via HOME when set, via
// os.UserHomeDir when HOME is empty, and nearby names like $HOMEDRIVE stay
// untouched.
func TestExpandHome(t *testing.T) {
	home := useTempHome(t)
	t.Setenv("XDG", "/xdg")
	t.Setenv("HOMEDRIVE", "C:")

	if got := expandHome("$HOME/x"); got != home+"/x" {
		t.Errorf("HOME set: got %q want %q", got, home+"/x")
	}
	if got := expandHome("${HOME}/x"); got != home+"/x" {
		t.Errorf("HOME set braces: got %q want %q", got, home+"/x")
	}
	if got := expandHome("$HOMEDRIVE"); got != "$HOMEDRIVE" {
		t.Errorf("$HOMEDRIVE must stay literal, got %q", got)
	}
	// Non-HOME variables must pass through verbatim, including brace forms
	// with a suffix that would otherwise lose its separator.
	if got := expandHome("${XDG}cache"); got != "${XDG}cache" {
		t.Errorf("${XDG}cache must stay literal, got %q", got)
	}
	if got := expandHome("pre${XDG}post"); got != "pre${XDG}post" {
		t.Errorf("pre${XDG}post must stay literal, got %q", got)
	}
	if got := expandHome("${HOME_X}/y"); got != "${HOME_X}/y" {
		t.Errorf("${HOME_X} must stay literal, got %q", got)
	}

	t.Setenv("HOME", "")
	if runtime.GOOS == "windows" {
		// os.UserHomeDir resolves USERPROFILE on Windows even with HOME empty.
		if got := expandHome("$HOME/x"); got != home+"/x" {
			t.Errorf("HOME empty fallback: got %q want %q", got, home+"/x")
		}
	} else {
		// On unix, UserHomeDir needs $HOME; empty means unresolvable, so
		// expandHome leaves the literal for os.ExpandEnv to empty out.
		if got := expandHome("$HOME/x"); got != "$HOME/x" {
			t.Errorf("HOME empty on unix: got %q want %q", got, "$HOME/x")
		}
	}
}

func TestInitConfigFileCreatesExample(t *testing.T) {
	home := useTempHome(t)

	created, path, err := InitConfigFile(false)
	if err != nil {
		t.Fatalf("InitConfigFile: %v", err)
	}
	if !created {
		t.Fatal("expected the file to be created")
	}
	wantPath := filepath.Join(home, ".config", "cx", "config.yml")
	if path != wantPath {
		t.Fatalf("path = %q, want %q", path, wantPath)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read created config: %v", err)
	}
	if !strings.Contains(string(raw), "name: github") {
		t.Fatalf("example entry missing:\n%s", raw)
	}
	// Stored literally, not pre-expanded.
	if !strings.Contains(string(raw), "$HOME/github") {
		t.Fatalf("example path must be stored literally as $HOME/github:\n%s", raw)
	}

	dirs, err := LoadDirs()
	if err != nil {
		t.Fatalf("LoadDirs: %v", err)
	}
	if len(dirs) != 1 || dirs[0].Name != "github" || dirs[0].Path != "$HOME/github" {
		t.Fatalf("unexpected entries: %#v", dirs)
	}

	// The example resolves to $HOME/github at use time.
	resolved, err := normalizeDir(dirs[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	if resolved != filepath.Join(home, "github") {
		t.Fatalf("resolved = %q", resolved)
	}
}

func TestInitConfigFileIsNonDestructive(t *testing.T) {
	home := useTempHome(t)
	configPath := filepath.Join(home, ".config", "cx", "config.yml")
	writeDirs(t, []DirEntry{{Name: "mine", Path: "/mine"}})

	created, path, err := InitConfigFile(false)
	if err != nil {
		t.Fatalf("InitConfigFile: %v", err)
	}
	if created {
		t.Fatal("existing config must not be recreated")
	}
	if path != configPath {
		t.Fatalf("path = %q", path)
	}

	dirs, err := LoadDirs()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(dirs, []DirEntry{{Name: "mine", Path: "/mine"}}) {
		t.Fatalf("existing config was modified: %#v", dirs)
	}
}

// TestWriteCmdWrapper pins the cx.cmd write behavior: CRLF content calling
// the sibling cx.core.exe via %~dp0, non-destructive without force,
// overwritten with force. Platform-independent: it writes to a temp
// executable location via the injectable hook, so it runs on darwin too.
func TestWriteCmdWrapper(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "cx.core.exe")
	if err := os.WriteFile(exe, []byte("stub"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmdPath := filepath.Join(dir, "cx.cmd")

	executableForTest = func() (string, error) { return exe, nil }
	t.Cleanup(func() { executableForTest = os.Executable })

	// First write creates the file with CRLF line endings.
	wrote, got, err := writeCmdWrapper(false)
	if err != nil || !wrote || got != cmdPath {
		t.Fatalf("first write: wrote=%v path=%q err=%v", wrote, got, err)
	}
	raw, err := os.ReadFile(cmdPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `for /f "delims=" %%a in ('"%~dp0cx.core.exe" %*')`) {
		t.Fatalf("cmd wrapper missing the sibling cx.core.exe for /f body:\n%s", raw)
	}
	if !strings.Contains(string(raw), "\r\n") {
		t.Fatalf("cmd wrapper must use CRLF line endings")
	}
	if !strings.Contains(string(raw), `no "setlocal"`) {
		t.Fatalf("cmd wrapper must document (and use) the no-setlocal rule:\n%s", raw)
	}
	// Without /d, cmd's cd only sets the target drive's remembered directory
	// and never switches drives (C:\> cd d:\xx stays on C:), so cross-drive
	// jumps silently do nothing.
	if !strings.Contains(string(raw), `cd /d %%c`) {
		t.Fatalf("cmd wrapper must execute the captured line as cd /d so cross-drive jumps work:\n%s", raw)
	}
	if regexp.MustCompile(`(?m)^setlocal`).Match(raw) {
		t.Fatalf("cmd wrapper must not use setlocal:\n%s", raw)
	}

	// Existing file is untouched without force, overwritten with force.
	if err := os.WriteFile(cmdPath, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	wrote, _, err = writeCmdWrapper(false)
	if err != nil || wrote {
		t.Fatalf("existing wrapper must be left alone: wrote=%v err=%v", wrote, err)
	}
	if raw, _ := os.ReadFile(cmdPath); string(raw) != "mine" {
		t.Fatalf("existing wrapper content changed: %q", raw)
	}
	wrote, _, err = writeCmdWrapper(true)
	if err != nil || !wrote {
		t.Fatalf("force must overwrite: wrote=%v err=%v", wrote, err)
	}
	if raw, _ := os.ReadFile(cmdPath); !strings.Contains(string(raw), "cx.cmd") {
		t.Fatalf("force did not write the wrapper content:\n%s", raw)
	}
}

func TestInitConfigFileForceOverwrites(t *testing.T) {
	home := useTempHome(t)
	configPath := filepath.Join(home, ".config", "cx", "config.yml")
	writeDirs(t, []DirEntry{
		{Name: "mine", Path: "/mine"},
		{Name: "other", Path: "/other"},
	})

	created, path, err := InitConfigFile(true)
	if err != nil {
		t.Fatalf("InitConfigFile(force): %v", err)
	}
	if !created {
		t.Fatal("force must recreate the file")
	}
	if path != configPath {
		t.Fatalf("path = %q", path)
	}

	dirs, err := LoadDirs()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(dirs, []DirEntry{{Name: "github", Path: "$HOME/github"}}) {
		t.Fatalf("force should leave only the example entry, got %#v", dirs)
	}
}

// TestSaveDirsToTwoSpaceIndent pins the config file format: the paths key and
// 2-space indented entries (yaml.v3 default list style: "- name:" at 2-space
// indent under the key).
func TestSaveDirsToTwoSpaceIndent(t *testing.T) {
	useTempHome(t)
	writeDirs(t, []DirEntry{{Name: "github", Path: "$HOME/github"}})

	path, err := ConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "paths:\n  - name: github\n    path: $HOME/github\n"
	if string(raw) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", raw, want)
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

// restoreSnippetHook restores the default printShellSnippetForTest hook.
func restoreSnippetHook() {
	printShellSnippetForTest = func(errOut io.Writer, goos, bin string) {
		snippet, hint := shellSnippetFor(goos, bin)
		fmt.Fprintf(errOut, "\n%s\n", hint)
		fmt.Fprint(errOut, snippet)
		switch goos {
		case "windows":
			fmt.Fprintf(errOut, "\nthen restart the shell (or re-open the profile).\n")
		default:
			fmt.Fprintf(errOut, "\nthen \"source ~/.zshrc\" or open a new shell.\n")
		}
	}
}

// TestInitSnippetPrintedOnStderr asserts the snippet goes to stderr (stdout
// must stay cd-line-only), contains the cx() function (no `function` keyword,
// no :cx name) and a resolved gopath_bin path, in create/exists/force runs
// alike.
func TestInitSnippetPrintedOnStderr(t *testing.T) {
	home := useTempHome(t)

	const fakeBin = "/opt/cx/bin/cx"
	printShellSnippetForTest = func(errOut io.Writer, _, _ string) {
		// Simulate a resolved path by checking the hook receives the real
		// resolution separately; here we write with a known path.
		snippet, hint := shellSnippetFor(runtime.GOOS, fakeBin)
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

	// First run (create).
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
	if runtime.GOOS != "windows" && strings.Contains(stderr, "function cx") {
		t.Fatalf("POSIX snippet must use the bare cx() form without the function keyword:\n%s", stderr)
	}

	// Second run (exists) still prints the snippet.
	_, stderr = runInitCapture()
	if !strings.Contains(stderr, "cx() {") {
		t.Fatalf("exists run must still print the snippet:\n%s", stderr)
	}

	// Force run also prints the snippet.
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
	if _, err := os.Stat(filepath.Join(home, ".config", "cx", "config.yml")); err != nil {
		t.Fatalf("config missing: %v", err)
	}
}

// TestShellSnippetForPlatform pins both platform snippet forms: the bare
// POSIX cx() function, and on Windows the PowerShell function calling the
// real binary (cx.core.exe).
func TestShellSnippetForPlatform(t *testing.T) {
	const posixBin = "/usr/local/bin/cx"
	const winBin = `C:\bin\cx.core.exe`

	posix, posixHint := shellSnippetFor("darwin", posixBin)
	if !strings.Contains(posix, "cx() {") || !strings.Contains(posix, `gopath_bin="`+posixBin+`"`) {
		t.Fatalf("POSIX snippet wrong:\n%s", posix)
	}
	if strings.Contains(posix, "function ") {
		t.Fatalf("POSIX snippet must not use the function keyword:\n%s", posix)
	}
	if !strings.Contains(posixHint, "~/.bashrc") {
		t.Fatalf("POSIX hint must mention bashrc/zshrc: %q", posixHint)
	}

	win, winHint := shellSnippetFor("windows", winBin)
	// %q doubles backslashes in the quoted PowerShell path.
	psQuoted := strings.ReplaceAll(winBin, `\`, `\\`)
	if !strings.Contains(win, "function global:cx {") ||
		!strings.Contains(win, `Invoke-Expression "$( & "`+psQuoted+`" @args )"`) {
		t.Fatalf("PowerShell snippet wrong:\n%s", win)
	}
	// The cmd.exe wrapper is written to disk, not printed; the printed output
	// is PowerShell-only and must not contain batch syntax.
	if strings.Contains(win, "for /f") || strings.Contains(win, "@echo off") {
		t.Fatalf("PowerShell snippet must not contain batch syntax:\n%s", win)
	}
	if !strings.Contains(winHint, "$PROFILE") {
		t.Fatalf("Windows hint must mention $PROFILE: %q", winHint)
	}

	// Empty bin degrades to the documented layout path.
	fallback, _ := shellSnippetFor("windows", "")
	if !strings.Contains(fallback, "cx.core.exe") {
		t.Fatalf("empty bin should fall back to cx.core.exe:\n%s", fallback)
	}
	posixFallback, _ := shellSnippetFor("linux", "")
	if !strings.Contains(posixFallback, `gopath_bin="cx"`) {
		t.Fatalf("empty bin on POSIX should fall back to cx:\n%s", posixFallback)
	}
}

func TestRunListShowsResolvedPaths(t *testing.T) {
	home := useTempHome(t)
	writeDirs(t, []DirEntry{{Name: "github", Path: "$HOME/github"}})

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
