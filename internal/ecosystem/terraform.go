package ecosystem

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Terraform detects Terraform and OpenTofu modules via *.tf / *.tofu files and
// infers local module source dependencies.
var Terraform = Ecosystem{
	Language:     LangTerraform,
	Color:        ColorMagenta,
	Icon:         "\U000f1062",
	Detect:       detectTerraform,
	Dependencies: depsTerraform,
}

var tfModuleSourceRe = regexp.MustCompile(`\bmodule\s+"[^"]+"\s*\{[^}]*\bsource\s*=\s*"([^"]+)"`)

func findTerraformFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext == ".tf" || ext == ".tofu" {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	return files, nil
}

func detectTerraform(dir string) (Meta, bool, error) {
	files, err := findTerraformFiles(dir)
	if err != nil || len(files) == 0 {
		return Meta{}, false, err
	}
	return Meta{}, true, nil
}

func depsTerraform(p Target, repo Repo) ([]string, error) {
	files, err := findTerraformFiles(p.Dir)
	if err != nil || len(files) == 0 {
		return nil, err
	}

	deps := newDepSet(p.Name)
	for _, file := range files {
		data, err := os.ReadFile(file) //nolint:gosec // workspace manifest path
		if err != nil {
			return nil, err
		}
		clean := stripHCLComments(data)
		for _, m := range tfModuleSourceRe.FindAllSubmatch(clean, -1) {
			if len(m) >= 2 {
				addHCLModulePath(deps, p.Dir, string(m[1]), repo)
			}
		}
	}
	return deps.list, nil
}

func stripHCLComments(data []byte) []byte {
	return stripLineComments(stripLineComments(data, "//"), "#")
}

func addHCLModulePath(deps *depSet, baseDir, src string, repo Repo) {
	if !strings.HasPrefix(src, "./") && !strings.HasPrefix(src, "../") {
		return
	}
	if strings.Contains(src, "${") {
		return
	}
	if base, sub, ok := strings.Cut(src, "//"); ok {
		if deps.addPath(baseDir, filepath.Join(base, sub), repo) {
			return
		}
		deps.addPath(baseDir, base, repo)
		return
	}
	deps.addPath(baseDir, src, repo)
}
