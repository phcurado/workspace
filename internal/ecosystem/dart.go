package ecosystem

import (
	"path/filepath"
	"regexp"
)

var (
	dartNameRe    = regexp.MustCompile(`(?m)^name:\s*([a-zA-Z0-9_-]+)`)
	dartPathDepRe = regexp.MustCompile(`(?m)^\s+path:\s*["']?([^"'\s#]+)["']?`)
)

func detectDart(dir string) (Meta, bool, error) {
	data, ok, err := readOptional(filepath.Join(dir, "pubspec.yaml"))
	if err != nil || !ok {
		return Meta{}, false, err
	}
	var id string
	if m := dartNameRe.FindSubmatch(data); len(m) == 2 {
		id = string(m[1])
	}
	return Meta{ID: id}, true, nil
}

func dartDeps(p Target, repo Repo) ([]string, error) {
	return pathDepsFromRegex(filepath.Join(p.Dir, "pubspec.yaml"), dartPathDepRe, p, repo)
}
