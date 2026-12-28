package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phcurado/workspace/internal/ecosystem"
)

func setupMonorepo(t *testing.T) string {
	t.Helper()
	t.Setenv("WORKSPACE_BASE", "")
	t.Setenv("WORKSPACE_HEAD", "")
	root := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "git", args...) //nolint:gosec // test helper running fixed git binary
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(rel, content string) {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	runGit("init", "-b", "main")
	runGit("config", "user.name", "Test")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "commit.gpgsign", "false")

	write("packages/core/go.mod", "module example.com/core\n\ngo 1.25\n")
	write("packages/core/core.go", "package core\n")
	write("apps/api/go.mod", "module example.com/api\n\ngo 1.25\n\nrequire example.com/core v0.0.0\n")
	write("apps/api/workspace.toml", "tags = [\"deploy\"]\n")
	write("packages/ui/package.json", `{"name":"@org/ui"}`)
	write("apps/web/package.json", `{"name":"@org/web","dependencies":{"@org/ui":"workspace:*"}}`)
	write("apps/web/workspace.toml", "tags = [\"deploy\"]\nwatch = [\"shared/**\"]\n")
	write("shared/tokens.json", "{}\n")

	runGit("add", ".")
	runGit("commit", "-m", "initial")

	write("packages/core/core.go", "package core\n\nconst Version = 2\n")
	return root
}

func TestExecuteInit(t *testing.T) {
	root := t.TempDir()
	var out, errb bytes.Buffer
	if code := execute(t.Context(), []string{"init"}, root, &out, &errb); code != 0 {
		t.Fatalf("init exit %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "workspace.toml") {
		t.Fatalf("unexpected output: %q", out.String())
	}
	if code := execute(t.Context(), []string{"init"}, root, &out, &errb); code != 1 {
		t.Fatalf("second init exit = %d, want 1", code)
	}
}

func TestExecuteGraph(t *testing.T) {
	root := setupMonorepo(t)
	var out, errb bytes.Buffer
	if code := execute(t.Context(), []string{"graph", "--base", "main"}, root, &out, &errb); code != 0 {
		t.Fatalf("graph exit %d: %s", code, errb.String())
	}
	want := strings.Join([]string{
		"● (go) api  [deploy]",
		"└── ✚ (go) core",
		"✔ (js) web  [deploy]",
		"└── ✔ (js) ui",
		"",
	}, "\n")
	if out.String() != want {
		t.Fatalf("graph:\n%s\nwant:\n%s", out.String(), want)
	}

	out.Reset()
	errb.Reset()
	if code := execute(t.Context(), []string{"graph", "--icons"}, root, &out, &errb); code != 0 {
		t.Fatalf("graph --icons exit %d: %s", code, errb.String())
	}
	wantIcons := strings.Join([]string{
		ecosystem.Go.Icon + " api  [deploy]",
		"└── " + ecosystem.Go.Icon + " core",
		ecosystem.JS.Icon + " web  [deploy]",
		"└── " + ecosystem.JS.Icon + " ui",
		"",
	}, "\n")
	if out.String() != wantIcons {
		t.Fatalf("graph --icons:\n%q\nwant:\n%q", out.String(), wantIcons)
	}
}

func TestExecuteList(t *testing.T) {
	root := setupMonorepo(t)
	var out, errb bytes.Buffer
	if code := execute(t.Context(), []string{"list", "--affected", "--base", "main", "--format", "json"}, root, &out, &errb); code != 0 {
		t.Fatalf("list exit %d: %s", code, errb.String())
	}
	var listed []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(out.Bytes(), &listed); err != nil {
		t.Fatalf("invalid json %q: %v", out.String(), err)
	}
	if len(listed) != 2 || listed[0].Name != "api" || listed[1].Name != "core" {
		t.Fatalf("unexpected affected list: %+v", listed)
	}

	out.Reset()
	errb.Reset()
	if code := execute(t.Context(), []string{"list", "--tag", "deploy", "--lang", "js"}, root, &out, &errb); code != 0 {
		t.Fatalf("list filtered exit %d: %s", code, errb.String())
	}
	if out.String() != "web\n" {
		t.Fatalf("list filtered = %q, want %q", out.String(), "web\n")
	}

	// Quiet mode: 0 when matching, 1 when empty, no stdout.
	out.Reset()
	errb.Reset()
	if code := execute(t.Context(), []string{"list", "-q", "--affected", "--base", "main", "-p", "api"}, root, &out, &errb); code != 0 {
		t.Fatalf("list -q -p api exit = %d, want 0", code)
	}
	if out.Len() != 0 {
		t.Fatalf("list -q wrote stdout: %q", out.String())
	}
	if code := execute(t.Context(), []string{"list", "-q", "--affected", "--base", "main", "-p", "web"}, root, &out, &errb); code != 1 {
		t.Fatalf("list -q -p web exit = %d, want 1", code)
	}
	if code := execute(t.Context(), []string{"list", "-q", "--affected", "--base", "main", "-p", "missing"}, root, &out, &errb); code != 2 {
		t.Fatalf("list -q -p missing exit = %d, want 2", code)
	}
}

func TestExecuteRunOrder(t *testing.T) {
	root := setupMonorepo(t)
	var out, errb bytes.Buffer
	args := []string{"run", "--affected", "--base", "main", "--", "sh", "-c", "echo $WORKSPACE_PROJECT"}
	if code := execute(t.Context(), args, root, &out, &errb); code != 0 {
		t.Fatalf("run exit %d: %s", code, errb.String())
	}
	if out.String() != "core\napi\n" {
		t.Fatalf("run order = %q, want %q", out.String(), "core\napi\n")
	}
}

func TestExecuteWorkspaceBaseEnv(t *testing.T) {
	root := setupMonorepo(t)
	t.Setenv("WORKSPACE_BASE", "main")

	var out, errb bytes.Buffer
	if code := execute(t.Context(), []string{"list", "--affected"}, root, &out, &errb); code != 0 {
		t.Fatalf("list --affected exit %d: %s", code, errb.String())
	}
	if out.String() != "api\ncore\n" {
		t.Fatalf("list --affected = %q, want %q", out.String(), "api\ncore\n")
	}

	out.Reset()
	errb.Reset()
	if code := execute(t.Context(), []string{"list", "--modified"}, root, &out, &errb); code != 0 {
		t.Fatalf("list --modified exit %d: %s", code, errb.String())
	}
	if out.String() != "core\n" {
		t.Fatalf("list --modified = %q, want %q", out.String(), "core\n")
	}
}

func TestExecuteRejectsInvalidInputs(t *testing.T) {
	t.Setenv("WORKSPACE_BASE", "")
	t.Setenv("WORKSPACE_HEAD", "")
	root := t.TempDir()
	cases := []struct {
		name string
		args []string
	}{
		{"unknown command", []string{"bogus"}},
		{"invalid language flag", []string{"list", "--lang", "cobol"}},
		{"invalid list format", []string{"list", "--format", "xml"}},
		{"invalid graph format", []string{"graph", "--format", "yaml"}},
		{"affected without base", []string{"list", "--affected"}},
		{"modified and affected together", []string{"list", "--modified", "--affected", "--base", "main"}},
		{"run without command", []string{"run", "--affected", "--base", "main"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if code := execute(t.Context(), tc.args, root, &out, &errb); code != 2 {
				t.Errorf("execute(%v) = %d, want 2 (stderr: %s)", tc.args, code, errb.String())
			}
		})
	}
}
