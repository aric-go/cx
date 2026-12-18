package utils

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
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

// writeDirs writes entries to the temp HOME's config file.
func writeDirs(t *testing.T, dirs []DirEntry) {
	t.Helper()
	path, err := ConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveDirsTo(path, dirs); err != nil {
		t.Fatalf("SaveDirsTo: %v", err)
	}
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
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	dirs, err := LoadDirsFrom(path)
	if err != nil {
		t.Fatalf("LoadDirsFrom: %v", err)
	}
	want := []DirEntry{
		{Name: "backup", Path: "~/github/macos-backup"},
		{Name: "katana-web", Path: "~/work-pearus/katana-web"},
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

func TestSortedDirs(t *testing.T) {
	in := []DirEntry{{Name: "zeta"}, {Name: "alpha"}, {Name: "mid"}}
	got := SortedDirs(in)
	names := []string{got[0].Name, got[1].Name, got[2].Name}
	if !reflect.DeepEqual(names, []string{"alpha", "mid", "zeta"}) {
		t.Fatalf("got %v", names)
	}
	if in[0].Name != "zeta" {
		t.Fatalf("SortedDirs mutated its input: %#v", in)
	}
}

func TestNormalizeDirExpandsTilde(t *testing.T) {
	home := useTempHome(t)
	got, err := NormalizeDir("~/proj")
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(home, "proj") {
		t.Fatalf("got %q", got)
	}
}

func TestNormalizeDirMakesRelativeAbsolute(t *testing.T) {
	useTempHome(t)
	got, err := NormalizeDir("relative/dir")
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(got) || !strings.HasSuffix(got, filepath.Join("relative", "dir")) {
		t.Fatalf("got %q", got)
	}
}

func TestNormalizeDirRejectsNewlines(t *testing.T) {
	useTempHome(t)
	for _, in := range []string{"/tmp/a\nb", "/tmp/a\rb"} {
		if _, err := NormalizeDir(in); err == nil {
			t.Fatalf("expected newline rejection for %q", in)
		}
	}
}

func TestNormalizeDirRejectsNewlineFromEnvExpansion(t *testing.T) {
	useTempHome(t)
	t.Setenv("NL", "/tmp/one\ntwo")
	if _, err := NormalizeDir("$NL/dir"); err == nil {
		t.Fatal("expected newline rejection after environment expansion")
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
		got, err := NormalizeDir(tc.in)
		if err != nil {
			t.Fatalf("NormalizeDir(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("NormalizeDir(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestNormalizeDirHomeFallback covers Windows, where $HOME is often unset and
// the home directory comes from USERPROFILE (os.UserHomeDir).
func TestNormalizeDirHomeFallback(t *testing.T) {
	home := useTempHome(t)
	t.Setenv("HOME", "")

	got, err := NormalizeDir("$HOME/github")
	if runtime.GOOS == "windows" {
		if err != nil {
			t.Fatalf("NormalizeDir: %v", err)
		}
		if got != filepath.Join(home, "github") {
			t.Fatalf("got %q want %q", got, filepath.Join(home, "github"))
		}
		return
	}
	if err != nil {
		t.Fatalf("NormalizeDir: %v", err)
	}
	if strings.Contains(got, "$HOME") {
		t.Fatalf("literal $HOME must not leak into the path, got %q", got)
	}
}

func TestExpandHome(t *testing.T) {
	home := useTempHome(t)
	t.Setenv("XDG", "/xdg")
	t.Setenv("HOMEDRIVE", "C:")

	if got := ExpandHome("$HOME/x"); got != home+"/x" {
		t.Errorf("HOME set: got %q want %q", got, home+"/x")
	}
	if got := ExpandHome("${HOME}/x"); got != home+"/x" {
		t.Errorf("HOME set braces: got %q want %q", got, home+"/x")
	}
	if got := ExpandHome("$HOMEDRIVE"); got != "$HOMEDRIVE" {
		t.Errorf("$HOMEDRIVE must stay literal, got %q", got)
	}
	if got := ExpandHome("${XDG}cache"); got != "${XDG}cache" {
		t.Errorf("${XDG}cache must stay literal, got %q", got)
	}
	if got := ExpandHome("pre${XDG}post"); got != "pre${XDG}post" {
		t.Errorf("pre${XDG}post must stay literal, got %q", got)
	}
	if got := ExpandHome("${HOME_X}/y"); got != "${HOME_X}/y" {
		t.Errorf("${HOME_X} must stay literal, got %q", got)
	}

	t.Setenv("HOME", "")
	if runtime.GOOS == "windows" {
		if got := ExpandHome("$HOME/x"); got != home+"/x" {
			t.Errorf("HOME empty fallback: got %q want %q", got, home+"/x")
		}
	} else {
		if got := ExpandHome("$HOME/x"); got != "$HOME/x" {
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

	resolved, err := NormalizeDir(dirs[0].Path)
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
