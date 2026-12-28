package project_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/phcurado/workspace/internal/project"
)

func TestFilterByLanguageAndTag(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Path: "apps/api", Languages: []string{"go"}, Tags: []string{"deploy"}},
		{Name: "web", Path: "apps/web", Languages: []string{"js"}, Tags: []string{"deploy"}},
		{Name: "ui", Path: "packages/ui", Languages: []string{"js"}},
	}
	g, err := project.BuildGraph(projects)
	if err != nil {
		t.Fatal(err)
	}

	got, err := project.Filter(t.Context(), t.TempDir(), projects, g, project.FilterOptions{
		Scope:     project.ScopeAll,
		Languages: []string{"js"},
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
