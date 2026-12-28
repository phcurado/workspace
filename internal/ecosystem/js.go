package ecosystem

import (
	"encoding/json"
	"path/filepath"
	"strings"
)

// JS detects JavaScript/TypeScript projects via package.json and infers
// workspace:, file:, link:, and portal: dependencies.
var JS = Ecosystem{
	Language:     LangJS,
	Color:        ColorYellow,
	Icon:         "\U000f031e",
	Detect:       detectJS,
	Dependencies: depsJS,
}

type packageJSON struct {
	Name                 string            `json:"name"`
	Dependencies         map[string]string `json:"dependencies"`
	DevDependencies      map[string]string `json:"devDependencies"`
	PeerDependencies     map[string]string `json:"peerDependencies"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
}

func detectJS(dir string) (Meta, bool, error) {
	data, ok, err := readOptional(filepath.Join(dir, "package.json"))
	if err != nil || !ok {
		return Meta{}, false, err
	}
	var pkg packageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return Meta{}, false, err
	}
	return Meta{ID: pkg.Name}, true, nil
}

func depsJS(p Target, repo Repo) ([]string, error) {
	data, ok, err := readOptional(filepath.Join(p.Dir, "package.json"))
	if err != nil || !ok {
		return nil, err
	}
	var pkg packageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, err
	}

	jsIDs := repo.ByID[LangJS]
	byProjectName := make(map[string]string, len(repo.Projects))
	for _, t := range repo.Projects {
		byProjectName[t.Name] = t.Name
	}

	deps := newDepSet(p.Name)
	resolveByName := func(depName string) {
		if name, ok := jsIDs[depName]; ok {
			deps.add(name)
			return
		}
		deps.add(byProjectName[depName])
	}

	for _, table := range []map[string]string{
		pkg.Dependencies,
		pkg.DevDependencies,
		pkg.PeerDependencies,
		pkg.OptionalDependencies,
	} {
		for depName, ver := range table {
			switch {
			case strings.HasPrefix(ver, "file:"), strings.HasPrefix(ver, "link:"), strings.HasPrefix(ver, "portal:"):
				raw := ver[strings.IndexByte(ver, ':')+1:]
				if !deps.addPath(p.Dir, raw, repo) {
					resolveByName(depName)
				}
			case strings.HasPrefix(ver, "workspace:"):
				resolveByName(depName)
			}
		}
	}

	return deps.list, nil
}
