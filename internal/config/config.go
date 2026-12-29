// Package config loads and writes root and per-project workspace.toml files.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/phcurado/workspace/internal/glob"
)

// Filename is the configuration filename used at both the repo root and inside
// individual project directories.
const Filename = "workspace.toml"

var (
	// ErrUnknownKey is returned when a workspace.toml contains unrecognized keys.
	ErrUnknownKey = errors.New("unknown config key")
	// ErrInvalidGlob is returned when a workspace.toml contains a malformed glob pattern.
	ErrInvalidGlob = errors.New("invalid glob pattern")
	// ErrAlreadyExists is returned by WriteStarter when workspace.toml is already present.
	ErrAlreadyExists = errors.New("config file already exists")
)

// UnknownKeysError reports unrecognized keys encountered while decoding workspace.toml.
type UnknownKeysError struct {
	Path string
	Keys []string
}

func (e *UnknownKeysError) Error() string {
	return fmt.Sprintf("parse %s: unknown key(s): %s", e.Path, strings.Join(e.Keys, ", "))
}

func (e *UnknownKeysError) Unwrap() error { return ErrUnknownKey }

// Root is the optional repo-level workspace.toml.
type Root struct {
	Ignore        []string `toml:"ignore"`
	Projects      []string `toml:"projects"`
	Watch         []string `toml:"watch"`
	IgnoreChanges []string `toml:"ignore_changes"`
	Root          *Project `toml:"root"`
}

// Project is an optional per-project workspace.toml.
type Project struct {
	Name  string   `toml:"name"`
	Tags  []string `toml:"tags"`
	Deps  []string `toml:"deps"`
	Watch []string `toml:"watch"`
}

const starterTemplate = `# workspace.toml (optional)
#
# By default, workspace discovers all projects in the repository while
# respecting .gitignore. Uncomment options below only when you need overrides.

# Directories or globs to exclude from discovery:
# ignore = ["examples/*", "sandbox/**"]

# Restrict discovery to specific globs instead of walking the full repository:
# projects = ["apps/*", "packages/*"]

# Repo-relative globs that mark all projects modified when changed:
# watch = ["mise.toml"]

# Repo-relative globs excluded from change detection:
# ignore_changes = ["LICENSE"]

# Metadata for the repository root "." when it is itself a project:
# [root]
# name = "my-project"
`

// LoadRoot reads <root>/workspace.toml. Missing file returns zero config, false, nil.
func LoadRoot(root string) (Root, bool, error) {
	path := filepath.Join(root, Filename)
	var cfg Root
	ok, err := decodeStrict(path, &cfg)
	if err != nil || !ok {
		return cfg, ok, err
	}
	for _, check := range []struct {
		field    string
		patterns []string
	}{
		{"ignore", cfg.Ignore},
		{"projects", cfg.Projects},
		{"watch", cfg.Watch},
		{"ignore_changes", cfg.IgnoreChanges},
	} {
		if err := validateGlobs(path, check.field, check.patterns); err != nil {
			return Root{}, false, err
		}
	}
	if cfg.Root != nil {
		if err := validateGlobs(path, "root.watch", cfg.Root.Watch); err != nil {
			return Root{}, false, err
		}
	}
	return cfg, true, nil
}

// LoadProject reads <projectDir>/workspace.toml. Missing file returns zero config, false, nil.
func LoadProject(projectDir string) (Project, bool, error) {
	path := filepath.Join(projectDir, Filename)
	var cfg Project
	ok, err := decodeStrict(path, &cfg)
	if err != nil || !ok {
		return cfg, ok, err
	}
	if err := validateGlobs(path, "watch", cfg.Watch); err != nil {
		return Project{}, false, err
	}
	return cfg, true, nil
}

func validateGlobs(path, field string, patterns []string) error {
	for _, p := range patterns {
		if err := glob.Validate(p); err != nil {
			return fmt.Errorf("parse %s: %s %q: %w: %w", path, field, p, ErrInvalidGlob, err)
		}
	}
	return nil
}

// WriteStarter creates a starter <root>/workspace.toml, returning ErrAlreadyExists if present.
func WriteStarter(root string) (string, error) {
	target := filepath.Join(root, Filename)
	if _, err := os.Stat(target); err == nil {
		return "", fmt.Errorf("%s: %w", target, ErrAlreadyExists)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if err := os.WriteFile(target, []byte(starterTemplate), 0o600); err != nil {
		return "", err
	}
	return target, nil
}

func decodeStrict(path string, target any) (bool, error) {
	data, err := os.ReadFile(path) //nolint:gosec // user-controlled workspace config path
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	md, err := toml.Decode(string(data), target)
	if err != nil {
		return false, fmt.Errorf("parse %s: %w", path, err)
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, len(undecoded))
		for i, k := range undecoded {
			keys[i] = k.String()
		}
		return false, &UnknownKeysError{Path: path, Keys: keys}
	}
	return true, nil
}
