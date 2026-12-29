package runner_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/phcurado/workspace/internal/runner"
)

func TestRunSerialAndEnv(t *testing.T) {
	waves := [][]runner.Job{
		{{Project: "core", RelPath: "packages/core", Dir: t.TempDir()}},
		{{Project: "api", RelPath: "apps/api", Dir: t.TempDir()}},
	}
	var out, errb bytes.Buffer
	res := runner.Run(t.Context(), waves, runner.Options{
		RepoRoot: "/repo",
		Command:  []string{"sh", "-c", `echo "$WORKSPACE_PROJECT:$WORKSPACE_PROJECT_PATH"`},
		Stdout:   &out,
		Stderr:   &errb,
	})
	if res.Failures != 0 {
		t.Fatalf("failures = %d\nstderr:\n%s", res.Failures, errb.String())
	}
	want := "core:packages/core\napi:apps/api\n"
	if out.String() != want {
		t.Fatalf("stdout = %q, want %q", out.String(), want)
	}
}

func TestRunParallelAndKeepGoing(t *testing.T) {
	waves := [][]runner.Job{
		{
			{Project: "ok", RelPath: "apps/ok", Dir: t.TempDir()},
			{Project: "fail", RelPath: "apps/fail", Dir: t.TempDir()},
		},
	}
	var out, errb bytes.Buffer
	res := runner.Run(t.Context(), waves, runner.Options{
		RepoRoot:  "/repo",
		Command:   []string{"sh", "-c", `if [ "$WORKSPACE_PROJECT" = "fail" ]; then exit 1; fi; echo done`},
		Stdout:    &out,
		Stderr:    &errb,
		Parallel:  2,
		KeepGoing: true,
	})
	if res.Failures != 1 {
		t.Fatalf("failures = %d, want 1", res.Failures)
	}
	if !strings.Contains(out.String(), "ok   │ done") {
		t.Fatalf("expected aligned gutter output, got %q", out.String())
	}
}

func TestRunSerialStopsOnFailure(t *testing.T) {
	waves := [][]runner.Job{
		{{Project: "first", RelPath: "packages/first", Dir: t.TempDir()}},
		{{Project: "second", RelPath: "apps/second", Dir: t.TempDir()}},
	}
	var out, errb bytes.Buffer
	res := runner.Run(t.Context(), waves, runner.Options{
		RepoRoot: "/repo",
		Command:  []string{"sh", "-c", `echo "$WORKSPACE_PROJECT"; exit 1`},
		Stdout:   &out,
		Stderr:   &errb,
	})
	if res.Failures != 1 {
		t.Fatalf("failures = %d, want 1", res.Failures)
	}
	if out.String() != "first\n" {
		t.Fatalf("stdout = %q, want only first wave to run", out.String())
	}
}
