package project_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/project"
)

func TestFilterByLanguageAndTag(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Path: "apps/api", Languages: []ecosystem.Language{ecosystem.LangGo}, Tags: []string{"deploy"}},
		{Name: "web", Path: "apps/web", Languages: []ecosystem.Language{ecosystem.LangJS}, Tags: []string{"deploy"}},
		{Name: "ui", Path: "packages/ui", Languages: []ecosystem.Language{ecosystem.LangJS}},
	}
	g, err := project.BuildGraph(projects)
	if err != nil {
		t.Fatal(err)
	}

	got, err := project.Filter(t.Context(), t.TempDir(), projects, g, project.FilterOptions{
		Scope:     project.ScopeAll,
		Languages: []ecosystem.Language{ecosystem.LangJS},
		Tags:      []string{"deploy"},
	})
	if err != nil {
		t.Fatalf("Filter: %v", err)
	}
	want := map[string]bool{"web": true}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Filter = %v, want %v", got, want)
	}
}

func TestFilterUnknownProject(t *testing.T) {
	projects := []project.Project{{Name: "api", Path: "apps/api"}}
	g, err := project.BuildGraph(projects)
	if err != nil {
		t.Fatal(err)
	}

	_, err = project.Filter(t.Context(), t.TempDir(), projects, g, project.FilterOptions{
		Only: []string{"nope"},
	})
	if !errors.Is(err, project.ErrUnknownProject) {
		t.Fatalf("expected ErrUnknownProject, got %v", err)
	}
}

func TestFilterRejectsInvalidScope(t *testing.T) {
	projects := []project.Project{{Name: "api", Path: "apps/api"}}
	g, err := project.BuildGraph(projects)
	if err != nil {
		t.Fatal(err)
	}

	_, err = project.Filter(t.Context(), t.TempDir(), projects, g, project.FilterOptions{
		Scope: project.ChangeScope("bogus"),
	})
	if !errors.Is(err, project.ErrInvalidScope) {
		t.Fatalf("expected ErrInvalidScope, got %v", err)
	}
}
