package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// pathsKey is the top-level yaml key holding the directory entries.
const pathsKey = "paths"

// DirEntry is one name -> directory mapping in the config file.
type DirEntry struct {
	Name string `mapstructure:"name" yaml:"name"`
	Path string `mapstructure:"path" yaml:"path"`
}

// ConfigPath returns the per-user config location,
// $HOME/.config/cx/config.yml, resolved from the current user's home.
func ConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".config", "cx", "config.yml"), nil
}

// LoadDirs reads the directory entries from $HOME/.config/cx/config.yml.
// A missing config file is not an error and yields no entries.
func LoadDirs() ([]DirEntry, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}
	return loadDirsFrom(path)
}

func loadDirsFrom(path string) ([]DirEntry, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	if err := v.ReadInConfig(); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	var dirs []DirEntry
	if err := v.UnmarshalKey(pathsKey, &dirs); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return dirs, nil
}

// saveDirsTo writes the directory entries to path with 2-space YAML indent.
// The file is rewritten with only the paths list; other top-level keys are
// not carried over.
func saveDirsTo(path string, dirs []DirEntry) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	// Marshal the wrapped document through an encoder with SetIndent(2):
	// plain yaml.Marshal indents list items 4 spaces under a key, while the
	// user wants the conventional 2-space "- name:" layout.
	doc := struct {
		Paths []DirEntry `yaml:"paths"`
	}{Paths: dirs}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return fmt.Errorf("marshal %s: %w", path, err)
	}
	if err := enc.Close(); err != nil {
		return fmt.Errorf("marshal %s: %w", path, err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// sortedDirs returns a copy of dirs sorted by name. The sort is stable so
// duplicate names keep their config-file order, which keeps the picker's
// index-to-entry mapping deterministic.
func sortedDirs(dirs []DirEntry) []DirEntry {
	out := make([]DirEntry, len(dirs))
	copy(out, dirs)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// normalizeDir expands environment variables and a leading "~", then returns
// a cleaned absolute path.
//
// Expansion happens at read/use time, not when saving: the config file keeps
// literal values such as "$HOME/github". Tilde expansion is required because
// `cd "~/x"` does not expand the tilde in a quoted string, and environment
// expansion is required for the same reason.
func normalizeDir(dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if err := validateDir(dir); err != nil {
		return "", err
	}

	dir = os.ExpandEnv(expandHome(dir))
	// Expansion can introduce a newline (e.g. "$NL/dir"), so validate again.
	if err := validateDir(dir); err != nil {
		return "", err
	}

	if dir == "~" || strings.HasPrefix(dir, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}
		dir = filepath.Join(home, strings.TrimPrefix(dir, "~"))
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolve %q: %w", dir, err)
	}
	return filepath.Clean(abs), nil
}

// expandHome replaces $HOME / ${HOME} with the current user's home directory.
// $HOME is often unset on Windows, where the home directory lives in
// USERPROFILE; os.UserHomeDir handles that portably. The replacement happens
// before os.ExpandEnv: with HOME unset, ExpandEnv would swallow $HOME to an
// empty string and the fallback could never fire. Only $HOME/${HOME} are
// substituted; every other byte is passed through verbatim, so forms like
// ${XDG}cache, ${HOMEDRIVE}/x and $HOMEDRIVE reach os.ExpandEnv untouched.
// The bare $HOME form is replaced only when the next character cannot be
// part of a variable name (not [A-Za-z0-9_]), so $HOMEDRIVE is left alone.
func expandHome(dir string) string {
	if !strings.Contains(dir, "$HOME") && !strings.Contains(dir, "${HOME}") {
		return dir
	}
	home, ok := os.LookupEnv("HOME")
	if !ok || home == "" {
		if h, err := os.UserHomeDir(); err == nil {
			home = h
		}
	}
	if home == "" {
		// Nothing to resolve to (e.g. unix with HOME empty): leave $HOME as
		// the literal so the following os.ExpandEnv expands it to an empty
		// string, the same as it would without this pre-pass.
		return dir
	}
	dir = strings.ReplaceAll(dir, "${HOME}", home)
	if !strings.Contains(dir, "$HOME") {
		return dir
	}

	var b strings.Builder
	b.Grow(len(dir))
	for i := 0; i < len(dir); {
		if dir[i] == '$' && strings.HasPrefix(dir[i:], "$HOME") {
			// Boundary: the char after $HOME must not continue a variable
			// name. The ${HOME} form is already handled above, so a "{" here
			// is a different variable like ${HOME_X}.
			end := i + len("$HOME")
			if end >= len(dir) || !isNameChar(dir[end]) {
				b.WriteString(home)
				i = end
				continue
			}
		}
		b.WriteByte(dir[i])
		i++
	}
	return b.String()
}

// isNameChar reports whether c can appear in a variable name after the first
// character, matching os.ExpandEnv's identifier rules.
func isNameChar(c byte) bool {
	return c == '_' || ('0' <= c && c <= '9') || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

// validateDir rejects paths that cannot be represented on a single line of
// shell input. formatCdLine cannot escape a newline into one command.
func validateDir(dir string) error {
	if dir == "" {
		return errors.New("empty directory")
	}
	if strings.ContainsAny(dir, "\n\r") {
		return errors.New("directory must not contain newlines")
	}
	return nil
}

// defaultConfigEntry is written by `cx init` as an example. It is stored
// literally; the environment variable is expanded when the entry is used.
const defaultConfigEntry = "$HOME/github"

// InitConfigFile creates $HOME/.config/cx/config.yml with one example entry
// when it does not exist yet, and reports whether it created the file. With
// force the file is recreated with the example entry, replacing whatever was
// there. Without force an existing config is never modified.
func InitConfigFile(force bool) (created bool, path string, err error) {
	path, err = ConfigPath()
	if err != nil {
		return false, "", err
	}
	if !force {
		if _, err := os.Stat(path); err == nil {
			return false, path, nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return false, path, fmt.Errorf("stat %s: %w", path, err)
		}
	}

	example := DirEntry{Name: "github", Path: defaultConfigEntry}
	if err := saveDirsTo(path, []DirEntry{example}); err != nil {
		return false, path, err
	}
	return true, path, nil
}
