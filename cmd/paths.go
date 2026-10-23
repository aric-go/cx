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

// pathsKey is the top-level yaml key holding the alias -> directory mapping.
const pathsKey = "paths"

// ConfigPath returns the fixed per-user config location: $HOME/gopath.yaml.
// This is deliberately separate from internal/assets/strings.yml (app strings).
func ConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, "gopath.yaml"), nil
}

// LoadPaths reads alias -> directory mappings from $HOME/gopath.yaml.
// A missing config file is not an error and yields an empty map.
func LoadPaths() (map[string]string, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}
	return loadPathsFrom(path)
}

func loadPathsFrom(path string) (map[string]string, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	if err := v.ReadInConfig(); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	paths := v.GetStringMapString(pathsKey)
	if paths == nil {
		paths = map[string]string{}
	}
	return paths, nil
}

// SavePaths writes alias -> directory mappings to $HOME/gopath.yaml.
// viper lowercases nested map keys, so aliases are normalized to lowercase
// by normalizeAlias before they ever reach this function.
func SavePaths(paths map[string]string) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	return savePathsTo(path, paths)
}

func savePathsTo(path string, paths map[string]string) error {
	// viper lowercases nested keys when reading, so normalize before writing
	// to guarantee an exact round trip.
	normalized := make(map[string]string, len(paths))
	for alias, dir := range paths {
		normalized[normalizeAlias(alias)] = dir
	}

	v := viper.New()
	v.SetConfigType("yaml")
	v.Set(pathsKey, normalized)
	// WriteConfigAs truncates/replaces the target file.
	if err := v.WriteConfigAs(path); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// normalizeAlias trims space and lowercases an alias. viper treats keys
// case-insensitively, so normalizing up front keeps lookup and storage aligned.
func normalizeAlias(alias string) string {
	return strings.ToLower(strings.TrimSpace(alias))
}

// validAlias rejects aliases that cannot round-trip through viper or cobra:
// empty aliases, "." (viper's key delimiter, which would create nested keys),
// whitespace, and a leading "-" (cobra would parse it as a flag).
func validAlias(alias string) bool {
	if alias == "" || strings.HasPrefix(alias, "-") {
		return false
	}
	if strings.Contains(alias, ".") || strings.ContainsAny(alias, " \t\r\n") {
		return false
	}
	return true
}

// normalizeDir expands a leading "~" and returns a cleaned absolute path.
// init resolves relative input against the current directory, because the
// eventual "cd" runs in the shell at a later point in time.
func normalizeDir(dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return "", errors.New("empty directory")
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

// sortedAliases returns the keys of paths in ascending order.
func sortedAliases(paths map[string]string) []string {
	keys := make([]string, 0, len(paths))
	for k := range paths {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
