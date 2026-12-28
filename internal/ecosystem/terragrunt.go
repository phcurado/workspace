package ecosystem

import (
	"path/filepath"
	"regexp"
	"strings"
)

// Terragrunt detects Terragrunt units via terragrunt.hcl and infers local
// terraform.source, dependency.config_path, and dependencies.paths edges.
var Terragrunt = Ecosystem{
	Language:     LangTerragrunt,
	Color:        ColorBlue,
	Icon:         "\U000f1062",
	Detect:       detectTerragrunt,
	Dependencies: depsTerragrunt,
}

var (
	tgTerraformSourceRe = regexp.MustCompile(`\bterraform\s*\{[^}]*\bsource\s*=\s*"([^"]+)"`)
	tgConfigPathRe      = regexp.MustCompile(`\bconfig_path\s*=\s*"([^"]+)"`)
	tgDependenciesRe    = regexp.MustCompile(`\bdependencies\s*\{[^}]*\bpaths\s*=\s*\[([^\]]*)\]`)
	tgQuotedStringRe    = regexp.MustCompile(`"([^"]+)"`)
)

func detectTerragrunt(dir string) (Meta, bool, error) {
	_, ok, err := readOptional(filepath.Join(dir, "terragrunt.hcl"))
	if err != nil || !ok {
		return Meta{}, false, err
	}
	return Meta{}, true, nil
}

func depsTerragrunt(p Target, repo Repo) ([]string, error) {
	data, ok, err := readOptional(filepath.Join(p.Dir, "terragrunt.hcl"))
	if err != nil || !ok {
		return nil, err
	}

	clean := stripHCLComments(data)
	deps := newDepSet(p.Name)

	for _, m := range tgTerraformSourceRe.FindAllSubmatch(clean, -1) {
		if len(m) >= 2 {
			addHCLModulePath(deps, p.Dir, string(m[1]), repo)
		}
	}
	for _, m := range tgConfigPathRe.FindAllSubmatch(clean, -1) {
		if len(m) >= 2 {
			addTerragruntRelPath(deps, p.Dir, string(m[1]), repo)
		}
	}
	for _, block := range tgDependenciesRe.FindAllSubmatch(clean, -1) {
		if len(block) < 2 {
			continue
		}
		for _, m := range tgQuotedStringRe.FindAllSubmatch(block[1], -1) {
			if len(m) >= 2 {
				addTerragruntRelPath(deps, p.Dir, string(m[1]), repo)
			}
		}
	}

	return deps.list, nil
}

func addTerragruntRelPath(deps *depSet, baseDir, rel string, repo Repo) {
	if rel == "" || strings.Contains(rel, "${") {
		return
	}
	deps.addPath(baseDir, rel, repo)
}
