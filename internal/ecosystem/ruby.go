package ecosystem

import (
	"path/filepath"
	"regexp"
)

var rubyPathDepRe = regexp.MustCompile(`(?:path:|(?::path\s*=>))\s*["']([^"']+)["']`)

func detectRuby(dir string) (Meta, bool, error) {
	_, ok, err := readOptional(filepath.Join(dir, "Gemfile"))
	return Meta{}, ok, err
}

func rubyDeps(p Target, repo Repo) ([]string, error) {
	return pathDepsFromRegex(filepath.Join(p.Dir, "Gemfile"), rubyPathDepRe, p, repo)
}
