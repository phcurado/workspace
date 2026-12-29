package config_test

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/phcurado/workspace/internal/config"
)

func TestLoadRootMissing(t *testing.T) {
	cfg, ok, err := config.LoadRoot(t.TempDir())
	if err != nil {
		t.Fatalf("LoadRoot: %v", err)
	}
	if ok {
		t.Fatal("expected ok=false for missing file")
	}
	if len(cfg.Ignore) != 0 || len(cfg.Projects) != 0 {
		t.Fatalf("expected zero config, got %+v", cfg)
	}
}

func TestLoadRootValid(t *testing.T) {
	dir := t.TempDir()
	content := `
ignore = ["examples/*", "sandbox/**"]
projects = [".", "apps/*", "packages/*"]
watch = ["mise.toml"]
ignore_changes = ["LICENSE", "*.md"]

[root]
name = "core-root"
tags = ["go"]
`
	if err := os.WriteFile(filepath.Join(dir, config.Filename), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, ok, err := config.LoadRoot(dir)
	if err != nil || !ok {
		t.Fatalf("LoadRoot: ok=%v err=%v", ok, err)
	}
	if !reflect.DeepEqual(cfg.Ignore, []string{"examples/*", "sandbox/**"}) {
		t.Errorf("Ignore = %v", cfg.Ignore)
	}
	if !reflect.DeepEqual(cfg.Projects, []string{".", "apps/*", "packages/*"}) {
		t.Errorf("Projects = %v", cfg.Projects)
	}
	if !reflect.DeepEqual(cfg.Watch, []string{"mise.toml"}) {
		t.Errorf("Watch = %v", cfg.Watch)
	}
	if !reflect.DeepEqual(cfg.IgnoreChanges, []string{"LICENSE", "*.md"}) {
		t.Errorf("IgnoreChanges = %v", cfg.IgnoreChanges)
	}
	if cfg.Root == nil || cfg.Root.Name != "core-root" || !reflect.DeepEqual(cfg.Root.Tags, []string{"go"}) {
		t.Errorf("Root = %+v", cfg.Root)
	}
}

func TestLoadProjectValid(t *testing.T) {
	dir := t.TempDir()
	content := "name = \"platform\"\ntags = [\"deploy\"]\ndeps = [\"core\"]\nwatch = [\"platform.yaml\"]\n"
	if err := os.WriteFile(filepath.Join(dir, config.Filename), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, ok, err := config.LoadProject(dir)
	if err != nil || !ok {
		t.Fatalf("LoadProject: ok=%v err=%v", ok, err)
	}
	if cfg.Name != "platform" || !reflect.DeepEqual(cfg.Tags, []string{"deploy"}) ||
		!reflect.DeepEqual(cfg.Deps, []string{"core"}) || !reflect.DeepEqual(cfg.Watch, []string{"platform.yaml"}) {
		t.Fatalf("unexpected project config: %+v", cfg)
	}
}

func TestLoadStrictRejectsUnknownKey(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, config.Filename), []byte("bogus = true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err := config.LoadProject(dir)
	if !errors.Is(err, config.ErrUnknownKey) {
		t.Fatalf("expected ErrUnknownKey, got %v", err)
	}
	var ukErr *config.UnknownKeysError
	if !errors.As(err, &ukErr) || !reflect.DeepEqual(ukErr.Keys, []string{"bogus"}) {
		t.Fatalf("unexpected UnknownKeysError: %+v", ukErr)
	}
}

func TestLoadRejectsInvalidGlob(t *testing.T) {
	rootDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(rootDir, config.Filename), []byte("ignore = [\"apps/[bad\"]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err := config.LoadRoot(rootDir)
	if !errors.Is(err, config.ErrInvalidGlob) || !errors.Is(err, path.ErrBadPattern) {
		t.Fatalf("LoadRoot invalid glob err = %v, want ErrInvalidGlob + ErrBadPattern", err)
	}

	projDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(projDir, config.Filename), []byte("watch = [\"shared/[bad\"]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err = config.LoadProject(projDir)
	if !errors.Is(err, config.ErrInvalidGlob) || !errors.Is(err, path.ErrBadPattern) {
		t.Fatalf("LoadProject invalid glob err = %v, want ErrInvalidGlob + ErrBadPattern", err)
	}
}

func TestWriteStarter(t *testing.T) {
	dir := t.TempDir()
	path, err := config.WriteStarter(dir)
	if err != nil {
		t.Fatalf("WriteStarter: %v", err)
	}
	if path != filepath.Join(dir, config.Filename) {
		t.Fatalf("path = %q", path)
	}
	// Starter file must itself parse cleanly under strict decoding.
	if _, ok, err := config.LoadRoot(dir); err != nil || !ok {
		t.Fatalf("starter config failed to parse: ok=%v err=%v", ok, err)
	}
	// Second call must refuse to overwrite.
	if _, err := config.WriteStarter(dir); !errors.Is(err, config.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists, got %v", err)
	}
}
