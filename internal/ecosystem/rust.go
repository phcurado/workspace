package ecosystem

import (
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Rust detects Cargo crates via Cargo.toml (skipping virtual workspace manifests)
// and infers local path and workspace dependencies.
var Rust = Ecosystem{
	Language:     LangRust,
	Color:        ColorRed,
	Icon:         "\U000f1617",
	Detect:       detectRust,
	Dependencies: depsRust,
}

type cargoManifest struct {
	Package struct {
		Name string `toml:"name"`
	} `toml:"package"`
	Workspace struct {
		Dependencies map[string]any `toml:"dependencies"`
	} `toml:"workspace"`
	Dependencies      map[string]any `toml:"dependencies"`
	DevDependencies   map[string]any `toml:"dev-dependencies"`
	BuildDependencies map[string]any `toml:"build-dependencies"`
	Target            map[string]struct {
		Dependencies      map[string]any `toml:"dependencies"`
		DevDependencies   map[string]any `toml:"dev-dependencies"`
		BuildDependencies map[string]any `toml:"build-dependencies"`
	} `toml:"target"`
}

func detectRust(dir string) (Meta, bool, error) {
	data, ok, err := readOptional(filepath.Join(dir, "Cargo.toml"))
	if err != nil || !ok {
		return Meta{}, false, err
	}
	var m cargoManifest
	if _, err := toml.Decode(string(data), &m); err != nil {
		return Meta{}, false, err
	}
	if m.Package.Name == "" {
		return Meta{}, false, nil
	}
	return Meta{ID: m.Package.Name}, true, nil
}

func depsRust(p Target, repo Repo) ([]string, error) {
	data, ok, err := readOptional(filepath.Join(p.Dir, "Cargo.toml"))
	if err != nil || !ok {
		return nil, err
	}
	var m cargoManifest
	if _, err := toml.Decode(string(data), &m); err != nil {
		return nil, err
	}

	wsDeps := loadRootCargoWorkspaceDeps(repo.Root)
	rustIDs := repo.ByID[LangRust]
	deps := newDepSet(p.Name)

	inspect := func(table map[string]any) {
		for depKey, raw := range table {
			spec, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if rel, ok := spec["path"].(string); ok && rel != "" {
				deps.addPath(p.Dir, rel, repo)
				continue
			}
			if isWS, ok := spec["workspace"].(bool); ok && isWS {
				if wsRel, ok := wsDeps[depKey]; ok && deps.addPath(repo.Root, wsRel, repo) {
					continue
				}
				pkgName := depKey
				if rename, ok := spec["package"].(string); ok && rename != "" {
					pkgName = rename
				}
				deps.add(rustIDs[pkgName])
			}
		}
	}

	inspect(m.Dependencies)
	inspect(m.DevDependencies)
	inspect(m.BuildDependencies)
	for _, tgt := range m.Target {
		inspect(tgt.Dependencies)
		inspect(tgt.DevDependencies)
		inspect(tgt.BuildDependencies)
	}
	return deps.list, nil
}

func loadRootCargoWorkspaceDeps(root string) map[string]string {
	out := make(map[string]string)
	data, ok, err := readOptional(filepath.Join(root, "Cargo.toml"))
	if err != nil || !ok {
		return out
	}
	var m cargoManifest
	if _, err := toml.Decode(string(data), &m); err != nil {
		return out
	}
	for k, raw := range m.Workspace.Dependencies {
		spec, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if rel, ok := spec["path"].(string); ok && rel != "" {
			out[k] = rel
		}
	}
	return out
}
