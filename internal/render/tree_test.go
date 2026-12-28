package render_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/graph"
	"github.com/phcurado/workspace/internal/render"
)

func TestTree(t *testing.T) {
	nodes := []render.Node{
		{Name: "web", Languages: []ecosystem.Language{ecosystem.LangJS}, Tags: []string{"deploy"}, Deps: []string{"ui"}, Status: graph.StatusAffected},
		{Name: "ui", Languages: []ecosystem.Language{ecosystem.LangJS}, Status: graph.StatusModified},
		{Name: "api", Languages: []ecosystem.Language{ecosystem.LangGo}, Deps: []string{"core"}, Status: graph.StatusClean},
		{Name: "core", Languages: []ecosystem.Language{ecosystem.LangGo}, Status: graph.StatusClean},
	}
	var buf bytes.Buffer
	render.Tree(&buf, nodes, render.Options{ShowStatus: true})

	want := strings.Join([]string{
		"✔ api       go",
		"└── ✔ core  go",
		"● web       js  [deploy]",
		"└── ✚ ui    js",
		"",
	}, "\n")
	if buf.String() != want {
		t.Fatalf("Tree output:\n%s\nwant:\n%s", buf.String(), want)
	}
}

func TestTreeColor(t *testing.T) {
	nodes := []render.Node{
		{Name: "docs", Languages: []ecosystem.Language{ecosystem.LangJS}, Tags: []string{"docs"}},
		{Name: "workspace", Languages: []ecosystem.Language{ecosystem.LangGo}},
	}
	var buf bytes.Buffer
	render.Tree(&buf, nodes, render.Options{Color: true})

	if !strings.Contains(buf.String(), "\033[") {
		t.Fatalf("expected ANSI escape codes in colored output: %q", buf.String())
	}
	if !strings.Contains(buf.String(), "docs") || !strings.Contains(buf.String(), "workspace") {
		t.Fatalf("missing project names in output: %q", buf.String())
	}
}
