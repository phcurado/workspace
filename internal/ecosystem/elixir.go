package ecosystem

import (
	"path/filepath"
	"regexp"
)

var (
	elixirAppRe     = regexp.MustCompile(`\bapp:\s*:([a-zA-Z0-9_]+)`)
	elixirPathDepRe = regexp.MustCompile(`\bpath:\s*"([^"]+)"`)
)

func detectElixir(dir string) (Meta, bool, error) {
	data, ok, err := readOptional(filepath.Join(dir, "mix.exs"))
	if err != nil || !ok {
		return Meta{}, false, err
	}
	var id string
	if m := elixirAppRe.FindSubmatch(data); len(m) == 2 {
		id = string(m[1])
	}
	return Meta{ID: id}, true, nil
}

func elixirDeps(p Target, repo Repo) ([]string, error) {
	return pathDepsFromRegex(filepath.Join(p.Dir, "mix.exs"), elixirPathDepRe, p, repo)
}
