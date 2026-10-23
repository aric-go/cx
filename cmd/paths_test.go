package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"cx/internal/picker"
)

// useTempHome points HOME at an isolated temp dir so tests never touch the
// real $HOME/.config/cx/config.yml or shell rc files.
func useTempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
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
	if err := SaveDirs(in); err != nil {
		t.Fatalf("SaveDirs: %v", err)
	}

	// File lives at $HOME/.config/cx/config.yml and contains only the dirs list.
	configPath := filepath.Join(home, ".config", "cx", "config.yml")
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("config file not created: %v", err)
	}
	if !strings.Contains(string(raw), "dirs:") {
		t.Fatalf("expected dirs key, got:\n%s", raw)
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
dirs:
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

func TestSaveDirsReplacesWholeFile(t *testing.T) {
	home := useTempHome(t)
	configPath := filepath.Join(home, ".config", "cx", "config.yml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatal(err)
	}
	old := "name: cx\ndirs:\n  - name: old\n    path: /old\n"
	if err := os.WriteFile(configPath, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := SaveDirs([]DirEntry{{Name: "new", Path: "/new"}}); err != nil {
		t.Fatalf("SaveDirs: %v", err)
	}
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "name: cx") || strings.Contains(string(raw), "/old") {
		t.Fatalf("expected only new dirs content, got:\n%s", raw)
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
	}
	for _, tc := range cases {
		if got := formatCdLine(tc.dir); got != tc.want {
			t.Errorf("formatCdLine(%q) = %q, want %q", tc.dir, got, tc.want)
		}
	}
}

func TestFindDirExactNameMatching(t *testing.T) {
	dirs := []DirEntry{{Name: "work", Path: "/a"}}
	if _, ok := findDir(dirs, "work"); !ok {
		t.Fatal("expected exact match")
	}
	if _, ok := findDir(dirs, "WORK"); ok {
		t.Fatal("expected case-sensitive lookup to reject WORK")
	}
	if _, ok := findDir(dirs, "nope"); ok {
		t.Fatal("expected miss for unknown name")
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
func withStubPicker(t *testing.T, pick func([]string) (string, error)) func() []string {
	t.Helper()
	orig := selectDir
	t.Cleanup(func() { selectDir = orig })

	var offered []string
	selectDir = func(names []string) (string, error) {
		offered = append([]string(nil), names...)
		return pick(names)
	}
	return func() []string { return offered }
}

// runRootForTest runs the root command's jump flow with captured output.
func runRootForTest(t *testing.T, dryRun, exists bool) (stdout, stderr string, err error) {
	t.Helper()
	var out, errBuf bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&errBuf)
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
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
	err = runJump(rootCmd)
	return out.String(), errBuf.String(), err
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
	if err := SaveDirs([]DirEntry{{Name: "work", Path: dir}, {Name: "blog", Path: "/tmp/blog"}}); err != nil {
		t.Fatal(err)
	}
	offered := withStubPicker(t, func(names []string) (string, error) { return "work", nil })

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
	if err := SaveDirs([]DirEntry{{Name: "work", Path: dir}}); err != nil {
		t.Fatal(err)
	}
	withStubPicker(t, func([]string) (string, error) { return "work", nil })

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
	if err := SaveDirs([]DirEntry{{Name: "gone", Path: missing}}); err != nil {
		t.Fatal(err)
	}
	withStubPicker(t, func([]string) (string, error) { return "gone", nil })

	if _, _, err := runRootForTest(t, false, true); err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("expected exists error, got %v", err)
	}
}

func TestRunJumpAbortedIsSilentSuccess(t *testing.T) {
	useTempHome(t)
	if err := SaveDirs([]DirEntry{{Name: "work", Path: "/w"}}); err != nil {
		t.Fatal(err)
	}
	withStubPicker(t, func([]string) (string, error) { return "", picker.ErrAborted })

	stdout, stderr, err := runRootForTest(t, false, false)
	if err != nil {
		t.Fatalf("aborted selection should exit quietly, got %v", err)
	}
	if stdout != "" || stderr != "" {
		t.Fatalf("aborted selection must print nothing, got stdout=%q stderr=%q", stdout, stderr)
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
	if err := SaveDirs(dirs); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	listCmd.SetOut(&out)
	listCmd.SetErr(&bytes.Buffer{})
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

func TestInitConfigFileCreatesExample(t *testing.T) {
	home := useTempHome(t)

	created, path, err := InitConfigFile()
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
	if err := SaveDirs([]DirEntry{{Name: "mine", Path: "/mine"}}); err != nil {
		t.Fatal(err)
	}

	created, path, err := InitConfigFile()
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
	if _, err := os.Stat(filepath.Join(home, ".config", "cx", "config.yml")); err != nil {
		t.Fatalf("config not created: %v", err)
	}

	second := runInitForOutput()
	if !strings.Contains(second, "already exists") {
		t.Fatalf("second run should report the existing file, got %q", second)
	}
}

func TestRunListShowsResolvedPaths(t *testing.T) {
	home := useTempHome(t)
	if err := SaveDirs([]DirEntry{{Name: "github", Path: "$HOME/github"}}); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	listCmd.SetOut(&out)
	listCmd.SetErr(&bytes.Buffer{})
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
