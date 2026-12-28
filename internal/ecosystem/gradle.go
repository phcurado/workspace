package ecosystem

import (
	"path/filepath"
	"regexp"
	"strings"
)

// Gradle detects Gradle projects via build.gradle.kts or build.gradle and
// infers project(":...") dependencies.
var Gradle = Ecosystem{
	Language:     LangGradle,
	Color:        ColorGreen,
	Icon:         "\ue660",
	Detect:       detectGradle,
	Dependencies: depsGradle,
}

var (
	gradleProjectDepRe = regexp.MustCompile(`\bproject\s*\(\s*["'](:[^"']+)["']\s*\)`)
	gradleProjectDirRe = regexp.MustCompile(`\bproject\s*\(\s*["'](:[^"']+)["']\s*\)\.projectDir\s*=\s*(?:file|File)\s*\(\s*(?:rootDir\s*,\s*)?["']([^"']+)["']\s*\)`)
)

func readGradleBuild(dir string) ([]byte, bool, error) {
	for _, name := range []string{"build.gradle.kts", "build.gradle"} {
		data, ok, err := readOptional(filepath.Join(dir, name))
		if err != nil || ok {
			return data, ok, err
		}
	}
	return nil, false, nil
}

func detectGradle(dir string) (Meta, bool, error) {
	_, ok, err := readGradleBuild(dir)
	if err != nil || !ok {
		return Meta{}, false, err
	}
	return Meta{}, true, nil
}

func depsGradle(p Target, repo Repo) ([]string, error) {
	data, ok, err := readGradleBuild(p.Dir)
	if err != nil || !ok {
		return nil, err
	}

	settingsRoot, customDirs := loadGradleSettings(p.Dir, repo.Root)
	clean := stripLineComments(data, "//")
	deps := newDepSet(p.Name)

	for _, m := range gradleProjectDepRe.FindAllSubmatch(clean, -1) {
		if len(m) < 2 {
			continue
		}
		projPath := string(m[1])
		if custom, ok := customDirs[projPath]; ok {
			deps.addPath(settingsRoot, custom, repo)
			continue
		}
		rel := strings.ReplaceAll(strings.TrimPrefix(projPath, ":"), ":", string(filepath.Separator))
		deps.addPath(settingsRoot, rel, repo)
	}

	return deps.list, nil
}

func loadGradleSettings(startDir, repoRoot string) (string, map[string]string) {
	dir := filepath.Clean(startDir)
	root := filepath.Clean(repoRoot)
	for {
		for _, name := range []string{"settings.gradle.kts", "settings.gradle"} {
			data, ok, err := readOptional(filepath.Join(dir, name))
			if err != nil || !ok {
				continue
			}
			clean := stripLineComments(data, "//")
			custom := make(map[string]string)
			for _, m := range gradleProjectDirRe.FindAllSubmatch(clean, -1) {
				if len(m) >= 3 {
					custom[string(m[1])] = string(m[2])
				}
			}
			return dir, custom
		}
		if dir == root {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return root, nil
}
