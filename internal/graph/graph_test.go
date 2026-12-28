package graph_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/phcurado/workspace/internal/graph"
)

func TestTopoStatusAndWaves(t *testing.T) {
	g, err := graph.Build(
		[]string{"api", "core", "ui", "web"},
		map[string][]string{
			"api": {"core"},
			"web": {"ui", "core"},
		},
	)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	topo := g.Topo()
	pos := make(map[string]int, len(topo))
	for i, n := range topo {
		pos[n] = i
	}
	if pos["core"] > pos["api"] || pos["core"] > pos["web"] || pos["ui"] > pos["web"] {
		t.Fatalf("invalid topo order: %v", topo)
	}

	st := g.Status(map[string]bool{"core": true})
	if st.StatusOf("core") != graph.StatusModified {
		t.Errorf("core status = %q, want modified", st.StatusOf("core"))
	}
	if st.StatusOf("api") != graph.StatusAffected || st.StatusOf("web") != graph.StatusAffected {
		t.Errorf("expected api and web affected, got api=%q web=%q", st.StatusOf("api"), st.StatusOf("web"))
	}
	if st.StatusOf("ui") != graph.StatusClean {
		t.Errorf("ui status = %q, want clean", st.StatusOf("ui"))
	}

	waves := g.TopoWaves(map[string]bool{"api": true, "core": true, "ui": true, "web": true})
	wantWaves := [][]string{{"core", "ui"}, {"api", "web"}}
	if !reflect.DeepEqual(waves, wantWaves) {
		t.Fatalf("waves = %v, want %v", waves, wantWaves)
	}
}

func TestTopoWavesPreservesTransitiveOrder(t *testing.T) {
	g, err := graph.Build([]string{"a", "b", "c"}, map[string][]string{
		"a": {"b"},
		"b": {"c"},
	})
	if err != nil {
		t.Fatal(err)
	}
	waves := g.TopoWaves(map[string]bool{"a": true, "c": true})
	want := [][]string{{"c"}, {"a"}}
	if !reflect.DeepEqual(waves, want) {
		t.Fatalf("waves = %v, want %v", waves, want)
	}
}

func TestBuildRejectsCycle(t *testing.T) {
	_, err := graph.Build([]string{"a", "b"}, map[string][]string{
		"a": {"b"},
		"b": {"a"},
	})
	if !errors.Is(err, graph.ErrCycle) {
		t.Fatalf("expected ErrCycle, got %v", err)
	}
	var cycleErr *graph.CycleError
	if !errors.As(err, &cycleErr) || len(cycleErr.Cycle) < 3 {
		t.Fatalf("unexpected CycleError: %+v", cycleErr)
	}
}

func TestBuildRejectsUnknownDep(t *testing.T) {
	_, err := graph.Build([]string{"a"}, map[string][]string{
		"a": {"missing"},
	})
	if !errors.Is(err, graph.ErrUnknownNode) {
		t.Fatalf("expected ErrUnknownNode, got %v", err)
	}
}

func TestModifiedFromChanges(t *testing.T) {
	targets := []graph.WatchTarget{
		{Name: "web", Path: "apps/web", Watch: []string{"shared/**"}},
		{Name: "web-e2e", Path: "apps/web/e2e"},
		{Name: "api", Path: "apps/api"},
	}
	mod := graph.ModifiedFromChanges([]string{
		"apps/web/e2e/spec.ts",
		"shared/schema.json",
	}, targets, graph.ChangeOptions{})

	want := map[string]bool{"web-e2e": true, "web": true}
	if !reflect.DeepEqual(mod, want) {
		t.Fatalf("ModifiedFromChanges = %v, want %v", mod, want)
	}
}

func TestModifiedFromChangesRootProjectFallback(t *testing.T) {
	targets := []graph.WatchTarget{
		{Name: "root", Path: "."},
		{Name: "docs", Path: "docs", Watch: []string{"logo.png"}},
	}

	if got := graph.ModifiedFromChanges([]string{"docs/index.md"}, targets, graph.ChangeOptions{}); !reflect.DeepEqual(got, map[string]bool{"docs": true}) {
		t.Errorf("docs change = %v, want only docs", got)
	}
	if got := graph.ModifiedFromChanges([]string{"cmd/main.go"}, targets, graph.ChangeOptions{}); !reflect.DeepEqual(got, map[string]bool{"root": true}) {
		t.Errorf("root change = %v, want only root", got)
	}
	if got := graph.ModifiedFromChanges([]string{"logo.png"}, targets, graph.ChangeOptions{}); !reflect.DeepEqual(got, map[string]bool{"root": true, "docs": true}) {
		t.Errorf("watched logo change = %v, want root and docs", got)
	}
}

func TestModifiedFromChangesGlobalWatchAndIgnore(t *testing.T) {
	targets := []graph.WatchTarget{
		{Name: "root", Path: "."},
		{Name: "api", Path: "apps/api"},
		{Name: "docs", Path: "docs"},
	}
	opts := graph.ChangeOptions{
		GlobalWatch:   []string{"mise.toml"},
		IgnoreChanges: []string{"README.md", "LICENSE"},
	}

	// Ignored root files do not mark "." or any other project modified.
	if got := graph.ModifiedFromChanges([]string{"README.md", "LICENSE"}, targets, opts); len(got) != 0 {
		t.Errorf("ignored changes = %v, want empty", got)
	}

	// Global watch marks every project modified.
	wantAll := map[string]bool{"root": true, "api": true, "docs": true}
	if got := graph.ModifiedFromChanges([]string{"mise.toml"}, targets, opts); !reflect.DeepEqual(got, wantAll) {
		t.Errorf("global watch = %v, want %v", got, wantAll)
	}
}
