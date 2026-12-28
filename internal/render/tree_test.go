package render_test

import (
	"bytes"
	"testing"

	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/graph"
	"github.com/phcurado/workspace/internal/render"
)

func TestTree(t *testing.T) {
	nodes := []render.Node{
		{Name: "web", Languages: []ecosystem.Language{ecosystem.LangJS}, Deps: []string{"ui"}, Status: graph.StatusAffected},
		{Name: "ui", Languages: []ecosystem.Language{ecosystem.LangJS}, Status: graph.StatusModified},
		{Name: "api", Languages: []ecosystem.Language{ecosystem.LangGo}, Deps: []string{"core"}, Status: graph.StatusClean},
		{Name: "core", Languages: []ecosystem.Language{ecosystem.LangGo}, Status: graph.StatusClean},
	}
	var buf bytes.Buffer
	render.Tree(&buf, nodes, render.Options{ShowStatus: true})

	want := "✔ api (go)\n└── ✔ core (go)\n● web (js)\n└── ✚ ui (js)\n"
	if buf.String() != want {
		t.Fatalf("Tree output:\n%s\nwant:\n%s", buf.String(), want)
	}
}
