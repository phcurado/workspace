package ecosystem

import (
	"encoding/json"
	"path/filepath"
)

// PHP detects Composer projects via composer.json and infers local path repositories.
var PHP = Ecosystem{
	Language:     LangPHP,
	Color:        ColorMagenta,
	Icon:         "\U000f031f",
	Detect:       detectPHP,
	Dependencies: depsPHP,
}

type composerManifest struct {
	Name         string          `json:"name"`
	Repositories json.RawMessage `json:"repositories"`
}

type composerRepo struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

func detectPHP(dir string) (Meta, bool, error) {
	data, ok, err := readOptional(filepath.Join(dir, "composer.json"))
	if err != nil || !ok {
		return Meta{}, false, err
	}
	var m composerManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return Meta{}, false, err
	}
	return Meta{ID: m.Name}, true, nil
}

func depsPHP(p Target, repo Repo) ([]string, error) {
	data, ok, err := readOptional(filepath.Join(p.Dir, "composer.json"))
	if err != nil || !ok {
		return nil, err
	}
	var m composerManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}

	var repos []composerRepo
	if len(m.Repositories) > 0 {
		if err := json.Unmarshal(m.Repositories, &repos); err != nil {
			var mapped map[string]composerRepo
			if json.Unmarshal(m.Repositories, &mapped) == nil {
				for _, r := range mapped {
					repos = append(repos, r)
				}
			}
		}
	}

	deps := newDepSet(p.Name)
	for _, r := range repos {
		if r.Type == "path" && r.URL != "" {
			deps.addPath(p.Dir, r.URL, repo)
		}
	}
	return deps.list, nil
}
