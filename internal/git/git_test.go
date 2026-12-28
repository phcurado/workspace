package git_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/phcurado/workspace/internal/git"
)

func initTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "commit.gpgsign", "false")
	writeFile(t, filepath.Join(dir, "README.md"), "hello\n")
	writeFile(t, filepath.Join(dir, ".gitignore"), "ignored/\n")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "init")
	return dir
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...) //nolint:gosec // test helper running fixed git binary
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestChangedFilesRequiresBase(t *testing.T) {
	_, err := git.ChangedFiles(context.Background(), t.TempDir(), "", "")
	if !errors.Is(err, git.ErrBaseRequired) {
		t.Fatalf("expected ErrBaseRequired, got %v", err)
	}
}

func TestChangedFilesWorkingTreeAndExplicitHead(t *testing.T) {
	dir := initTestRepo(t)
	runGit(t, dir, "checkout", "-b", "feat")
	writeFile(t, filepath.Join(dir, "apps/a/main.go"), "package main\n")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "add a")

	writeFile(t, filepath.Join(dir, "apps/b/file.txt"), "new\n")
	writeFile(t, filepath.Join(dir, "ignored/skip.txt"), "ignored\n")

	ctx := t.Context()
	got, err := git.ChangedFiles(ctx, dir, "main", "")
	if err != nil {
		t.Fatalf("ChangedFiles working tree: %v", err)
	}
	want := []string{"apps/a/main.go", "apps/b/file.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ChangedFiles(main, '') = %v, want %v", got, want)
	}

	gotHead, err := git.ChangedFiles(ctx, dir, "main", "HEAD")
	if err != nil {
		t.Fatalf("ChangedFiles HEAD: %v", err)
	}
	wantHead := []string{"apps/a/main.go"}
	if !reflect.DeepEqual(gotHead, wantHead) {
		t.Fatalf("ChangedFiles(main, HEAD) = %v, want %v", gotHead, wantHead)
	}
}

func TestCheckIgnored(t *testing.T) {
	dir := initTestRepo(t)
	writeFile(t, filepath.Join(dir, "ignored/sub/go.mod"), "module x\n")
	writeFile(t, filepath.Join(dir, "apps/ok/go.mod"), "module y\n")

	ign, err := git.CheckIgnored(t.Context(), dir, []string{"ignored", "ignored/sub", "apps/ok"})
	if err != nil {
		t.Fatalf("CheckIgnored: %v", err)
	}
	if !ign["ignored"] || !ign["ignored/sub"] {
		t.Fatalf("expected ignored paths to be reported: %+v", ign)
	}
	if ign["apps/ok"] {
		t.Fatalf("expected apps/ok not to be ignored: %+v", ign)
	}
}
