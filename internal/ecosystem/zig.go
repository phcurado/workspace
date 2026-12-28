package ecosystem

import (
	"path/filepath"
	"regexp"
)

var (
	zigNameRe    = regexp.MustCompile(`\.name\s*=\s*(?:\.|")([a-zA-Z0-9_-]+)`)
	zigPathDepRe = regexp.MustCompile(`\.path\s*=\s*"([^"]+)"`)
)

func detectZig(dir string) (Meta, bool, error) {
	data, ok, err := readOptional(filepath.Join(dir, "build.zig.zon"))
	if err != nil || !ok {
		return Meta{}, false, err
	}
	var id string
	if m := zigNameRe.FindSubmatch(data); len(m) == 2 {
		id = string(m[1])
	}
	return Meta{ID: id}, true, nil
}

func zigDeps(p Target, repo Repo) ([]string, error) {
	return pathDepsFromRegex(filepath.Join(p.Dir, "build.zig.zon"), zigPathDepRe, p, repo)
}
