package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/viper"
)

// dirsKey is the top-level yaml key holding the directory entries.
const dirsKey = "dirs"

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
	if err := v.UnmarshalKey(dirsKey, &dirs); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return dirs, nil
}

// saveDirsTo writes the directory entries to path.
// The file is rewritten with only the dirs list; other top-level keys are
// not carried over.
func saveDirsTo(path string, dirs []DirEntry) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	v := viper.New()
	v.SetConfigType("yaml")
	v.Set(dirsKey, dirs)
	if err := v.WriteConfigAs(path); err != nil {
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
// empty string and the fallback could never fire. Matching is boundary-aware
// ($HOME must be followed by end-of-string, a path separator, or another $)
// so variables like $HOMEDRIVE are not mangled.
func expandHome(dir string) string {
	home, ok := os.LookupEnv("HOME")
	if !ok || home == "" {
		if h, err := os.UserHomeDir(); err == nil {
			home = h
		}
	}
	if home == "" {
		// Nothing to resolve to (e.g. unix with HOME empty). Returning the
		// literal keeps "$HOME/x" intact; os.ExpandEnv then expands it to an
		// empty string, and the caller sees the expanded path, not a leftover
		// "$HOME". Returning a lone "$" here would be re-expanded by
		// os.ExpandEnv into nothing anyway, so drop it.
		return os.Expand(dir, func(key string) string {
			if key == "HOME" {
				return ""
			}
			return "$" + key
		})
	}
	return os.Expand(dir, func(key string) string {
		if key == "HOME" {
			return home
		}
		return "$" + key
	})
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
// when it does not exist yet, and reports whether it created the file.
// An existing config is never modified.
func InitConfigFile() (created bool, path string, err error) {
	path, err = ConfigPath()
	if err != nil {
		return false, "", err
	}
	if _, err := os.Stat(path); err == nil {
		return false, path, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return false, path, fmt.Errorf("stat %s: %w", path, err)
	}

	example := DirEntry{Name: "github", Path: defaultConfigEntry}
	if err := saveDirsTo(path, []DirEntry{example}); err != nil {
		return false, path, err
	}
	return true, path, nil
}
