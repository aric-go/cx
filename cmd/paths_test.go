package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// useTempHome points HOME at an isolated temp dir so tests never touch the
// real $HOME/gopath.yaml.
func useTempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	return home
}

func TestSaveLoadRoundTrip(t *testing.T) {
	home := useTempHome(t)
	in := map[string]string{
		"work":    "/tmp/work dir",
		"blog":    "/tmp/blog",
		"my-proj": "/tmp/my-proj",
	}
	if err := SavePaths(in); err != nil {
		t.Fatalf("SavePaths: %v", err)
	}

	// File must live at $HOME/gopath.yaml.
	if _, err := os.Stat(filepath.Join(home, "gopath.yaml")); err != nil {
		t.Fatalf("config file not created: %v", err)
	}

	out, err := LoadPaths()
	if err != nil {
		t.Fatalf("LoadPaths: %v", err)
	}
	if !reflect.DeepEqual(in, out) {
		t.Fatalf("round trip mismatch:\n got %#v\nwant %#v", out, in)
	}
}

func TestLoadPathsMissingFileIsEmpty(t *testing.T) {
	useTempHome(t)
	paths, err := LoadPaths()
	if err != nil {
		t.Fatalf("LoadPaths: %v", err)
	}
	if len(paths) != 0 {
		t.Fatalf("expected empty map, got %#v", paths)
	}
}

func TestLoadPathsEmptyFileIsEmpty(t *testing.T) {
	useTempHome(t)
	path, err := ConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	paths, err := LoadPaths()
	if err != nil {
		t.Fatalf("LoadPaths: %v", err)
	}
	if len(paths) != 0 {
		t.Fatalf("expected empty map, got %#v", paths)
	}
}

func TestLoadPathsFromQuotedValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gopath.yaml")
	content := "paths:\n  blog: /tmp/my blog\n  work: \"/tmp/work dir\"\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	paths, err := loadPathsFrom(path)
	if err != nil {
		t.Fatalf("loadPathsFrom: %v", err)
	}
	want := map[string]string{"blog": "/tmp/my blog", "work": "/tmp/work dir"}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("got %#v want %#v", paths, want)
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

func TestResolveDirsPreservesOrder(t *testing.T) {
	paths := map[string]string{"work": "/a", "blog": "/b"}
	dirs, err := resolveDirs(paths, []string{"blog", "work"})
	if err != nil {
		t.Fatalf("resolveDirs: %v", err)
	}
	if !reflect.DeepEqual(dirs, []string{"/b", "/a"}) {
		t.Fatalf("got %#v", dirs)
	}
}

func TestResolveDirsReportsMissing(t *testing.T) {
	paths := map[string]string{"work": "/a"}
	_, err := resolveDirs(paths, []string{"work", "nope", "other"})
	if err == nil || !strings.Contains(err.Error(), "nope, other") {
		t.Fatalf("expected missing aliases in error, got %v", err)
	}
}

func TestNormalizeAlias(t *testing.T) {
	if got := normalizeAlias("  WORK "); got != "work" {
		t.Fatalf("got %q", got)
	}
}

func TestValidAlias(t *testing.T) {
	valid := []string{"work", "my-proj", "a1", "a_b", "工作"}
	invalid := []string{"", "-x", "my.alias", "a b"}
	for _, a := range valid {
		if !validAlias(a) {
			t.Errorf("expected %q valid", a)
		}
	}
	for _, a := range invalid {
		if validAlias(a) {
			t.Errorf("expected %q invalid", a)
		}
	}
}

// runGotoForTest executes the goto command with a fresh flag state.
func runGotoForTest(t *testing.T, args []string, dryRun, exists bool) (string, error) {
	t.Helper()
	var out bytes.Buffer
	gotoCmd.SetOut(&out)
	gotoCmd.SetErr(&bytes.Buffer{})
	t.Cleanup(func() {
		gotoCmd.SetOut(nil)
		gotoCmd.SetErr(nil)
		_ = gotoCmd.Flags().Set("dry-run", "false")
		_ = gotoCmd.Flags().Set("exists", "false")
	})
	if err := gotoCmd.Flags().Set("dry-run", boolString(dryRun)); err != nil {
		t.Fatal(err)
	}
	if err := gotoCmd.Flags().Set("exists", boolString(exists)); err != nil {
		t.Fatal(err)
	}
	err := runGoto(gotoCmd, args)
	return out.String(), err
}

func boolString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func TestRunGotoMultipleKeys(t *testing.T) {
	home := useTempHome(t)
	dirA := filepath.Join(home, "a dir")
	dirB := filepath.Join(home, "b")
	for _, d := range []string{dirA, dirB} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := SavePaths(map[string]string{"a": dirA, "b": dirB}); err != nil {
		t.Fatal(err)
	}

	out, err := runGotoForTest(t, []string{"b", "a"}, false, true)
	if err != nil {
		t.Fatalf("runGoto: %v", err)
	}
	want := "cd \"" + dirB + "\"\ncd \"" + dirA + "\"\n"
	if out != want {
		t.Fatalf("got %q want %q", out, want)
	}
}

func TestRunGotoDryRun(t *testing.T) {
	home := useTempHome(t)
	dir := filepath.Join(home, "work")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := SavePaths(map[string]string{"work": dir}); err != nil {
		t.Fatal(err)
	}

	out, err := runGotoForTest(t, []string{"work"}, true, false)
	if err != nil {
		t.Fatalf("runGoto: %v", err)
	}
	if out != dir+"\n" {
		t.Fatalf("got %q want %q", out, dir+"\n")
	}
}

func TestRunGotoExistsFailsOnMissingDir(t *testing.T) {
	home := useTempHome(t)
	missing := filepath.Join(home, "does-not-exist")
	if err := SavePaths(map[string]string{"gone": missing}); err != nil {
		t.Fatal(err)
	}

	_, err := runGotoForTest(t, []string{"gone"}, false, true)
	if err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("expected exists error, got %v", err)
	}
}

func TestRunGotoUnknownAlias(t *testing.T) {
	useTempHome(t)
	if err := SavePaths(map[string]string{"work": "/tmp"}); err != nil {
		t.Fatal(err)
	}
	_, err := runGotoForTest(t, []string{"nope"}, false, false)
	if err == nil || !strings.Contains(err.Error(), "unknown alias") {
		t.Fatalf("expected unknown alias error, got %v", err)
	}
}

func TestSelectAliasInteractive(t *testing.T) {
	paths := map[string]string{"alpha": "/a", "beta": "/b"}
	var out bytes.Buffer
	gotoCmd.SetIn(strings.NewReader("2\n"))
	gotoCmd.SetErr(&out)
	t.Cleanup(func() {
		gotoCmd.SetIn(nil)
		gotoCmd.SetErr(nil)
	})

	key, err := selectAlias(gotoCmd, paths)
	if err != nil {
		t.Fatalf("selectAlias: %v", err)
	}
	if key != "beta" {
		t.Fatalf("got %q want beta", key)
	}
	if !strings.Contains(out.String(), "1) alpha -> /a") {
		t.Fatalf("numbered list missing: %q", out.String())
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

func TestRunInitMergesAndRespectsOverwrite(t *testing.T) {
	home := useTempHome(t)
	dirA := filepath.Join(home, "a")
	dirB := filepath.Join(home, "b")
	for _, d := range []string{dirA, dirB} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := SavePaths(map[string]string{"work": dirA, "keep": "/kept"}); err != nil {
		t.Fatal(err)
	}

	// Existing alias without --overwrite: the alias is rejected, no directory
	// is consumed, and the loop ends on the next empty alias.
	runInitForTest(t, "WORK\n\n", false)
	paths, err := LoadPaths()
	if err != nil {
		t.Fatal(err)
	}
	if paths["work"] != dirA {
		t.Fatalf("work overwritten without --overwrite: %q", paths["work"])
	}

	// Adding a new alias must preserve the existing ones.
	runInitForTest(t, "fresh\n"+dirB+"\n\n", false)
	paths, err = LoadPaths()
	if err != nil {
		t.Fatal(err)
	}
	if paths["keep"] != "/kept" || paths["work"] != dirA {
		t.Fatalf("unrelated alias lost: %#v", paths)
	}
	if paths["fresh"] != dirB {
		t.Fatalf("new alias not added cleanly: %#v", paths)
	}

	runInitForTest(t, "work\n"+dirB+"\n\n", true)
	paths, err = LoadPaths()
	if err != nil {
		t.Fatal(err)
	}
	if paths["work"] != dirB {
		t.Fatalf("--overwrite did not replace work: %q", paths["work"])
	}
}

// runInitForTest feeds stdin to the init command with the given overwrite flag.
func runInitForTest(t *testing.T, stdin string, overwrite bool) {
	t.Helper()
	initCmd.SetIn(strings.NewReader(stdin))
	initCmd.SetOut(&bytes.Buffer{})
	initCmd.SetErr(&bytes.Buffer{})
	t.Cleanup(func() {
		initCmd.SetIn(nil)
		initCmd.SetOut(nil)
		initCmd.SetErr(nil)
		_ = initCmd.Flags().Set("overwrite", "false")
	})
	if err := initCmd.Flags().Set("overwrite", boolString(overwrite)); err != nil {
		t.Fatal(err)
	}
	if err := runInit(initCmd, nil); err != nil {
		t.Fatalf("runInit: %v", err)
	}
}

func TestRunListSorted(t *testing.T) {
	useTempHome(t)
	paths := map[string]string{"zeta": "/z", "alpha": "/a", "mid": "/m"}
	if err := SavePaths(paths); err != nil {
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
	if !strings.HasPrefix(lines[0], "ALIAS") {
		t.Fatalf("missing header: %q", lines[0])
	}
	order := []string{"alpha", "mid", "zeta"}
	for i, alias := range order {
		if !strings.HasPrefix(strings.TrimSpace(lines[i+1]), alias) {
			t.Fatalf("row %d = %q, want alias %q", i, lines[i+1], alias)
		}
	}
}
