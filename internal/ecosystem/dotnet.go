package ecosystem

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
)

// DotNet detects .NET (C#/F#) projects via *.csproj / *.fsproj and infers
// dependencies from <ProjectReference Include="..." /> elements.
var DotNet = Ecosystem{
	Language:     LangDotNet,
	Color:        ColorBlue,
	Icon:         "\U000f0aae",
	Detect:       detectDotNet,
	Dependencies: depsDotNet,
}

type msbuildProject struct {
	ItemGroups []struct {
		ProjectReferences []struct {
			Include string `xml:"Include,attr"`
		} `xml:"ProjectReference"`
	} `xml:"ItemGroup"`
}

func findDotNetProject(dir string) (string, bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false, err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext == ".csproj" || ext == ".fsproj" {
			return filepath.Join(dir, e.Name()), true, nil
		}
	}
	return "", false, nil
}

func detectDotNet(dir string) (Meta, bool, error) {
	file, ok, err := findDotNetProject(dir)
	if err != nil || !ok {
		return Meta{}, false, err
	}
	id := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	return Meta{ID: id}, true, nil
}

func depsDotNet(p Target, repo Repo) ([]string, error) {
	file, ok, err := findDotNetProject(p.Dir)
	if err != nil || !ok {
		return nil, err
	}
	data, err := os.ReadFile(file) //nolint:gosec // workspace manifest path
	if err != nil {
		return nil, err
	}
	var proj msbuildProject
	if err := xml.Unmarshal(data, &proj); err != nil {
		return nil, err
	}
	deps := newDepSet(p.Name)
	for _, grp := range proj.ItemGroups {
		for _, ref := range grp.ProjectReferences {
			if ref.Include == "" {
				continue
			}
			refPath := strings.ReplaceAll(ref.Include, "\\", "/")
			deps.addPath(p.Dir, filepath.Dir(refPath), repo)
		}
	}
	return deps.list, nil
}
