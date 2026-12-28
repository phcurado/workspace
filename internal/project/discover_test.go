package project_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/project"
)

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestDiscoverPolyglotZeroSetup(t *testing.T) {
	root := t.TempDir()

	writeFile(t, root, "package.json", `{"name":"root","private":true}`)
	writeFile(t, root, "services/api/go.mod", "module example.com/api\n\ngo 1.25\n\nrequire example.com/core v0.0.0\n")
	writeFile(t, root, "services/api/assets/package.json", `{"name":"embedded-assets"}`)
	writeFile(t, root, "libs/core/go.mod", "module example.com/core\n\ngo 1.25\n")
	writeFile(t, root, "apps/platform/go.mod", "module example.com/platform\n\ngo 1.25\n\nreplace example.com/core => ../../libs/core\n")
	writeFile(t, root, "apps/platform/package.json", `{"name":"@org/platform","dependencies":{"@org/ui":"workspace:*"}}`)
	writeFile(t, root, "apps/platform/workspace.toml", "tags = [\"deploy\"]\nwatch = [\"platform.yaml\"]\n")
	writeFile(t, root, "packages/ui/package.json", `{"name":"@org/ui"}`)
	writeFile(t, root, "packages/ui/node_modules/dep/package.json", `{"name":"dep"}`)
	writeFile(t, root, "infra/k3s/workspace.toml", "deps = [\"platform\"]\ntags = [\"infra\"]\n")

	projects, err := project.Discover(t.Context(), root)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	byName := make(map[string]project.Project, len(projects))
	for _, p := range projects {
		byName[p.Name] = p
	}

	cases := []struct {
		name  string
		langs []ecosystem.Language
		deps  []string
	}{
		{"api", []ecosystem.Language{ecosystem.LangGo}, []string{"core"}},
		{"core", []ecosystem.Language{ecosystem.LangGo}, []string{}},
		{"platform", []ecosystem.Language{ecosystem.LangGo, ecosystem.LangJS}, []string{"core", "ui"}},
		{"ui", []ecosystem.Language{ecosystem.LangJS}, []string{}},
		{"k3s", []ecosystem.Language{}, []string{"platform"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, ok := byName[tc.name]
			if !ok {
				t.Fatalf("project %q not found", tc.name)
			}
			if !reflect.DeepEqual(p.Languages, tc.langs) {
				t.Errorf("languages = %v, want %v", p.Languages, tc.langs)
			}
			if !reflect.DeepEqual(p.Deps, tc.deps) {
				t.Errorf("deps = %v, want %v", p.Deps, tc.deps)
			}
		})
	}

	if _, bad := byName["dep"]; bad {
		t.Fatal("node_modules package should not be discovered")
	}
	if _, bad := byName["assets"]; bad {
		t.Fatal("nested assets inside an existing project should not be discovered")
	}
}

func TestDiscoverDisambiguatesSameBasename(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "infra/terraform/modules/cloudflare/email/worker/main.tf", "variable \"a\" {}\n")
	writeFile(t, root, "infra/terraform/modules/cloudflare/worker/main.tf", "variable \"b\" {}\n")
	writeFile(t, root, "infra/terraform/live/app/main.tf", "module \"w\" {\n  source = \"../../modules/cloudflare/worker\"\n}\n")

	projects, err := project.Discover(t.Context(), root)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	byName := make(map[string]project.Project, len(projects))
	for _, p := range projects {
		byName[p.Name] = p
	}
	if _, ok := byName["email/worker"]; !ok {
		t.Fatalf("expected email/worker, got %+v", projects)
	}
	if _, ok := byName["cloudflare/worker"]; !ok {
		t.Fatalf("expected cloudflare/worker, got %+v", projects)
	}
	if !reflect.DeepEqual(byName["app"].Deps, []string{"cloudflare/worker"}) {
		t.Fatalf("app deps = %v, want [cloudflare/worker]", byName["app"].Deps)
	}
}

func TestDiscoverDuplicateExplicitNameError(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "apps/api/go.mod", "module example.com/apps-api\n")
	writeFile(t, root, "apps/api/workspace.toml", "name = \"shared\"\n")
	writeFile(t, root, "packages/api/go.mod", "module example.com/pkg-api\n")
	writeFile(t, root, "packages/api/workspace.toml", "name = \"shared\"\n")

	_, err := project.Discover(t.Context(), root)
	if !errors.Is(err, project.ErrDuplicateName) {
		t.Fatalf("expected ErrDuplicateName, got %v", err)
	}
	var dupErr *project.DuplicateNameError
	if !errors.As(err, &dupErr) || dupErr.Name != "shared" {
		t.Fatalf("unexpected DuplicateNameError: %+v", dupErr)
	}
}

func TestDiscoverRootIgnoreAndProjects(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "workspace.toml", "ignore = [\"examples/*\"]\nprojects = [\"apps/*\"]\n")
	writeFile(t, root, "apps/a/go.mod", "module example.com/a\n")
	writeFile(t, root, "examples/demo/go.mod", "module example.com/demo\n")
	writeFile(t, root, "other/b/go.mod", "module example.com/b\n")

	projects, err := project.Discover(t.Context(), root)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(projects) != 1 || projects[0].Name != "a" {
		t.Fatalf("got %+v, want only [a]", projects)
	}
}

func TestDiscoverExplicitRootProject(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "workspace.toml", "projects = [\".\", \"docs\"]\n\n[root]\nname = \"my-root\"\ntags = [\"go\"]\n")
	writeFile(t, root, "go.mod", "module example.com/root\n\ngo 1.25\n")
	writeFile(t, root, "docs/package.json", `{"name":"docs"}`)

	projects, err := project.Discover(t.Context(), root)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(projects) != 2 {
		t.Fatalf("got %d projects (%+v), want 2", len(projects), projects)
	}
	byPath := make(map[string]project.Project, len(projects))
	for _, p := range projects {
		byPath[p.Path] = p
	}
	if byPath["."].Name != "my-root" || !reflect.DeepEqual(byPath["."].Tags, []string{"go"}) {
		t.Errorf("root project = %+v, want name=my-root tags=[go]", byPath["."])
	}
	if !reflect.DeepEqual(byPath["."].Languages, []ecosystem.Language{ecosystem.LangGo}) {
		t.Errorf("root languages = %v, want [go]", byPath["."].Languages)
	}
	if !reflect.DeepEqual(byPath["docs"].Languages, []ecosystem.Language{ecosystem.LangJS}) {
		t.Errorf("docs languages = %v, want [js]", byPath["docs"].Languages)
	}
}

func TestDiscoverGoWorkAutoDetectsRoot(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "go.work", "go 1.25\n\nuse (\n\t.\n\t./apps/server\n)\n")
	writeFile(t, root, "go.mod", "module example.com/repo\n\ngo 1.25\n")
	writeFile(t, root, "apps/server/go.mod", "module example.com/repo/apps/server\n\ngo 1.25\n\nrequire example.com/repo v0.0.0\n")

	// Zero-config: go.work with `use .` auto-discovers root without workspace.toml.
	projects, err := project.Discover(t.Context(), root)
	if err != nil {
		t.Fatalf("Discover zero-config: %v", err)
	}
	rootName := filepath.Base(root)
	byName := make(map[string]project.Project, len(projects))
	for _, p := range projects {
		byName[p.Name] = p
	}
	if _, ok := byName[rootName]; !ok {
		t.Fatalf("expected root project %q to be auto-discovered, got %+v", rootName, projects)
	}
	if !reflect.DeepEqual(byName["server"].Deps, []string{rootName}) {
		t.Errorf("server deps = %v, want [%s]", byName["server"].Deps, rootName)
	}

	// Setting [root] name overrides the folder-derived name.
	writeFile(t, root, "workspace.toml", "[root]\nname = \"core\"\n")
	projects, err = project.Discover(t.Context(), root)
	if err != nil {
		t.Fatalf("Discover with [root]: %v", err)
	}
	byName = make(map[string]project.Project, len(projects))
	for _, p := range projects {
		byName[p.Name] = p
	}
	if _, ok := byName["core"]; !ok {
		t.Fatalf("expected root project 'core', got %+v", projects)
	}
	if !reflect.DeepEqual(byName["server"].Deps, []string{"core"}) {
		t.Errorf("server deps = %v, want [core]", byName["server"].Deps)
	}
}
