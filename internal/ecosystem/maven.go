package ecosystem

import (
	"encoding/xml"
	"path/filepath"
	"strings"
)

// Maven detects Maven projects via pom.xml and infers in-repo dependencies
// from <parent> and <dependencies> elements.
var Maven = Ecosystem{
	Language:     LangMaven,
	Color:        ColorRed,
	Icon:         "\ue738",
	Detect:       detectMaven,
	Dependencies: depsMaven,
}

type pomManifest struct {
	Parent struct {
		GroupID      string `xml:"groupId"`
		ArtifactID   string `xml:"artifactId"`
		RelativePath string `xml:"relativePath"`
	} `xml:"parent"`
	GroupID      string `xml:"groupId"`
	ArtifactID   string `xml:"artifactId"`
	Dependencies struct {
		Items []struct {
			GroupID    string `xml:"groupId"`
			ArtifactID string `xml:"artifactId"`
		} `xml:"dependency"`
	} `xml:"dependencies"`
}

func (m pomManifest) effectiveGroupID() string {
	if g := strings.TrimSpace(m.GroupID); g != "" {
		return g
	}
	return strings.TrimSpace(m.Parent.GroupID)
}

func mavenCoord(groupID, artifactID string) string {
	g := strings.TrimSpace(groupID)
	a := strings.TrimSpace(artifactID)
	if a == "" {
		return ""
	}
	if g == "" {
		return a
	}
	return g + ":" + a
}

func detectMaven(dir string) (Meta, bool, error) {
	data, ok, err := readOptional(filepath.Join(dir, "pom.xml"))
	if err != nil || !ok {
		return Meta{}, false, err
	}
	var m pomManifest
	if err := xml.Unmarshal(data, &m); err != nil {
		return Meta{}, false, err
	}
	return Meta{ID: mavenCoord(m.effectiveGroupID(), m.ArtifactID)}, true, nil
}

func depsMaven(p Target, repo Repo) ([]string, error) {
	data, ok, err := readOptional(filepath.Join(p.Dir, "pom.xml"))
	if err != nil || !ok {
		return nil, err
	}
	var m pomManifest
	if err := xml.Unmarshal(data, &m); err != nil {
		return nil, err
	}

	groupID := m.effectiveGroupID()
	mavenIDs := repo.ByID[LangMaven]
	deps := newDepSet(p.Name)

	if rel := strings.TrimSpace(m.Parent.RelativePath); rel != "" {
		parentDir := rel
		if strings.EqualFold(filepath.Base(rel), "pom.xml") {
			parentDir = filepath.Dir(rel)
		}
		deps.addPath(p.Dir, parentDir, repo)
	}
	if coord := mavenCoord(m.Parent.GroupID, m.Parent.ArtifactID); coord != "" {
		deps.add(mavenIDs[coord])
	}

	for _, dep := range m.Dependencies.Items {
		dg := strings.TrimSpace(dep.GroupID)
		if dg == "${project.groupId}" || dg == "" {
			dg = groupID
		}
		if coord := mavenCoord(dg, dep.ArtifactID); coord != "" {
			deps.add(mavenIDs[coord])
		}
	}

	return deps.list, nil
}
