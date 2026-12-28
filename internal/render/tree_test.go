package render_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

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
		{Name: "desktop", Languages: []ecosystem.Language{ecosystem.LangRust}, Status: graph.StatusClean},
	}
	var buf bytes.Buffer
	render.Tree(&buf, nodes, render.Options{ShowStatus: true})

	want := strings.Join([]string{
		"✔ (go) api",
		"└── ✔ (go) core",
		"● (js) web  [deploy]",
		"└── ✚ (js) ui",
		"✔ (rust) desktop",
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

func TestTreeIcons(t *testing.T) {
	nodes := []render.Node{
		{Name: "desktop", Languages: []ecosystem.Language{ecosystem.LangRust}, Deps: []string{"theme"}},
		{Name: "theme", Languages: []ecosystem.Language{ecosystem.LangGo}},
	}
	var buf bytes.Buffer
	render.Tree(&buf, nodes, render.Options{Icons: true})

	want := ecosystem.Rust.Icon + " desktop\n└── " + ecosystem.Go.Icon + " theme\n"
	if buf.String() != want {
		t.Fatalf("Tree icons output:\n%q\nwant:\n%q", buf.String(), want)
	}
}

func TestRunOutput(t *testing.T) {
	var buf bytes.Buffer
	render.RunHeader(&buf, false, false, "desktop", ecosystem.LangRust, "mise run setup", true)
	render.RunDone(&buf, false, 166*time.Millisecond)
	render.RunHeader(&buf, false, false, "docs", ecosystem.LangJS, "mise run setup", false)
	render.RunSummary(&buf, false, 2, []string{"docs"}, 1420*time.Millisecond)

	out := buf.String()
	if !strings.Contains(out, "desktop  $ mise run setup\n└─ Done in 166ms\n\ndocs  $ mise run setup\n") {
		t.Errorf("unexpected pnpm-style run output:\n%s", out)
	}
	if !strings.Contains(out, "✗ 1/2 failed: docs  1.42s") {
		t.Errorf("missing failure summary:\n%s", out)
	}
}

func TestNonStdioWriterIgnoresCIAndForceColorEnv(t *testing.T) {
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("FORCE_COLOR", "1")
	t.Setenv("CLICOLOR_FORCE", "1")
	var buf bytes.Buffer
	if render.ShouldColor(&buf) {
		t.Error("ShouldColor(&buf) = true, want false")
	}
	if render.IsInteractive(&buf) {
		t.Error("IsInteractive(&buf) = true, want false")
	}
}

func TestTreeOrdersByFolderThenLanguageAndDedupsIcons(t *testing.T) {
	nodes := []render.Node{
		{Name: "alpha", Path: "sites/alpha", Languages: []ecosystem.Language{ecosystem.LangJS}},
		{Name: "kb", Path: "apps/kb", Languages: []ecosystem.Language{ecosystem.LangPython}},
		{Name: "web", Path: "apps/web", Languages: []ecosystem.Language{ecosystem.LangJS}},
		{Name: "zebra", Path: "apps/zebra", Languages: []ecosystem.Language{ecosystem.LangGo}},
		{Name: "cloudflare", Path: "infra/live/cloudflare", Languages: []ecosystem.Language{ecosystem.LangTerraform, ecosystem.LangTerragrunt}},
	}
	var buf bytes.Buffer
	render.Tree(&buf, nodes, render.Options{Icons: true})

	want := strings.Join([]string{
		ecosystem.Go.Icon + " zebra",
		ecosystem.JS.Icon + " web",
		ecosystem.Python.Icon + " kb",
		ecosystem.Terraform.Icon + " cloudflare",
		ecosystem.JS.Icon + " alpha",
		"",
	}, "\n")
	if buf.String() != want {
		t.Fatalf("Tree output:\n%q\nwant:\n%q", buf.String(), want)
	}
}

func TestTreeExpandsSharedSubtreeConsistently(t *testing.T) {
	nodes := []render.Node{
		{Name: "api", Deps: []string{"accounts", "warehouse"}},
		{Name: "accounts", Deps: []string{"ecto_utils"}},
		{Name: "warehouse", Deps: []string{"ecto_utils"}},
		{Name: "ecto_utils", Deps: []string{"logger_utils"}},
		{Name: "logger_utils"},
	}
	var buf bytes.Buffer
	render.Tree(&buf, nodes, render.Options{})

	want := strings.Join([]string{
		"api",
		"├── accounts",
		"│   └── ecto_utils",
		"│       └── logger_utils",
		"└── warehouse",
		"    └── ecto_utils",
		"        └── logger_utils",
		"",
	}, "\n")
	if buf.String() != want {
		t.Fatalf("Tree diamond output:\n%s\nwant:\n%s", buf.String(), want)
	}
}
