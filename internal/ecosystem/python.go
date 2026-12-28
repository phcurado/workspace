package ecosystem

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

// Python detects Python projects via pyproject.toml and infers uv, Poetry,
// and PEP 621 file:// local dependencies.
var Python = Ecosystem{
	Language:     LangPython,
	Color:        ColorBlue,
	Icon:         "\U000f0320",
	Detect:       detectPython,
	Dependencies: depsPython,
}

var pep503SepRe = regexp.MustCompile(`[-_.]+`)

func normalizePythonName(name string) string {
	return pep503SepRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(name)), "-")
}

type pyprojectManifest struct {
	Project struct {
		Name         string   `toml:"name"`
		Dependencies []string `toml:"dependencies"`
	} `toml:"project"`
	Tool struct {
		UV struct {
			Sources map[string]any `toml:"sources"`
		} `toml:"uv"`
		Poetry struct {
			Name         string         `toml:"name"`
			Dependencies map[string]any `toml:"dependencies"`
			Group        map[string]struct {
				Dependencies map[string]any `toml:"dependencies"`
			} `toml:"group"`
		} `toml:"poetry"`
	} `toml:"tool"`
}

func detectPython(dir string) (Meta, bool, error) {
	data, ok, err := readOptional(filepath.Join(dir, "pyproject.toml"))
	if err != nil || !ok {
		return Meta{}, false, err
	}
	var m pyprojectManifest
	if _, err := toml.Decode(string(data), &m); err != nil {
		return Meta{}, false, err
	}
	name := m.Project.Name
	if name == "" {
		name = m.Tool.Poetry.Name
	}
	return Meta{ID: normalizePythonName(name)}, true, nil
}

func depsPython(p Target, repo Repo) ([]string, error) {
	data, ok, err := readOptional(filepath.Join(p.Dir, "pyproject.toml"))
	if err != nil || !ok {
		return nil, err
	}
	var m pyprojectManifest
	if _, err := toml.Decode(string(data), &m); err != nil {
		return nil, err
	}

	pyIDs := repo.ByID[LangPython]
	deps := newDepSet(p.Name)

	inspectUV := func(depKey string, item map[string]any) {
		if rel, ok := item["path"].(string); ok && rel != "" {
			deps.addPath(p.Dir, rel, repo)
			return
		}
		if ws, ok := item["workspace"].(bool); ok && ws {
			deps.add(pyIDs[normalizePythonName(depKey)])
		}
	}
	for depKey, raw := range m.Tool.UV.Sources {
		switch v := raw.(type) {
		case map[string]any:
			inspectUV(depKey, v)
		case []any:
			for _, elem := range v {
				if item, ok := elem.(map[string]any); ok {
					inspectUV(depKey, item)
				}
			}
		}
	}

	inspectPoetry := func(table map[string]any) {
		for _, raw := range table {
			if spec, ok := raw.(map[string]any); ok {
				if rel, ok := spec["path"].(string); ok && rel != "" {
					deps.addPath(p.Dir, rel, repo)
				}
			}
		}
	}
	inspectPoetry(m.Tool.Poetry.Dependencies)
	for _, grp := range m.Tool.Poetry.Group {
		inspectPoetry(grp.Dependencies)
	}

	for _, dep := range m.Project.Dependencies {
		_, rhs, ok := strings.Cut(dep, "@")
		if !ok {
			continue
		}
		rhs = strings.TrimSpace(rhs)
		rawPath, ok := strings.CutPrefix(rhs, "file://")
		if !ok {
			continue
		}
		rawPath = strings.ReplaceAll(rawPath, "${PROJECT_ROOT}", p.Dir)
		rawPath = strings.ReplaceAll(rawPath, "${ROOT_URI}", repo.Root)
		deps.addPath(p.Dir, rawPath, repo)
	}

	return deps.list, nil
}
