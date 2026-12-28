package ecosystem

import (
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Gleam detects Gleam packages via gleam.toml and infers local path dependencies.
var Gleam = Ecosystem{
	Language:     LangGleam,
	Color:        ColorMagenta,
	Icon:         "\U000f0627",
	Detect:       detectGleam,
	Dependencies: depsGleam,
}

type gleamManifest struct {
	Name            string         `toml:"name"`
	Dependencies    map[string]any `toml:"dependencies"`
	DevDependencies map[string]any `toml:"dev-dependencies"`
}

func detectGleam(dir string) (Meta, bool, error) {
	data, ok, err := readOptional(filepath.Join(dir, "gleam.toml"))
	if err != nil || !ok {
		return Meta{}, false, err
	}
	var m gleamManifest
	if _, err := toml.Decode(string(data), &m); err != nil {
		return Meta{}, false, err
	}
	return Meta{ID: m.Name}, true, nil
}

func depsGleam(p Target, repo Repo) ([]string, error) {
	data, ok, err := readOptional(filepath.Join(p.Dir, "gleam.toml"))
	if err != nil || !ok {
		return nil, err
	}
	var m gleamManifest
	if _, err := toml.Decode(string(data), &m); err != nil {
		return nil, err
	}

	deps := newDepSet(p.Name)
	for _, table := range []map[string]any{m.Dependencies, m.DevDependencies} {
		for _, raw := range table {
			if spec, ok := raw.(map[string]any); ok {
				if rel, ok := spec["path"].(string); ok && rel != "" {
					deps.addPath(p.Dir, rel, repo)
				}
			}
		}
	}
	return deps.list, nil
}
