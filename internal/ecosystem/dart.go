package ecosystem

import (
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

// Dart detects Dart/Flutter packages via pubspec.yaml and infers local path dependencies.
var Dart = Ecosystem{
	Language:     LangDart,
	Color:        ColorCyan,
	Icon:         "\ue798",
	Detect:       detectDart,
	Dependencies: depsDart,
}

type pubspecManifest struct {
	Name                string         `yaml:"name"`
	Dependencies        map[string]any `yaml:"dependencies"`
	DevDependencies     map[string]any `yaml:"dev_dependencies"`
	DependencyOverrides map[string]any `yaml:"dependency_overrides"`
}

func detectDart(dir string) (Meta, bool, error) {
	data, ok, err := readOptional(filepath.Join(dir, "pubspec.yaml"))
	if err != nil || !ok {
		return Meta{}, false, err
	}
	var m pubspecManifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return Meta{}, false, err
	}
	return Meta{ID: m.Name}, true, nil
}

func depsDart(p Target, repo Repo) ([]string, error) {
	data, ok, err := readOptional(filepath.Join(p.Dir, "pubspec.yaml"))
	if err != nil || !ok {
		return nil, err
	}
	var m pubspecManifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, err
	}

	deps := newDepSet(p.Name)
	for _, table := range []map[string]any{
		m.Dependencies,
		m.DevDependencies,
		m.DependencyOverrides,
	} {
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
