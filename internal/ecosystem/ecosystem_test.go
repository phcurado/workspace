package ecosystem_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/phcurado/workspace/internal/ecosystem"
)

func writeManifest(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestParseLanguageValid(t *testing.T) {
	for _, eco := range ecosystem.Default() {
		t.Run(string(eco.Language()), func(t *testing.T) {
			got, err := ecosystem.ParseLanguage(string(eco.Language()))
			if err != nil {
				t.Fatalf("ParseLanguage(%q): %v", eco.Language(), err)
			}
			if got != eco.Language() {
				t.Errorf("got %q, want %q", got, eco.Language())
			}
		})
	}
}

func TestParseLanguageInvalid(t *testing.T) {
	_, err := ecosystem.ParseLanguage("cobol")
	if !errors.Is(err, ecosystem.ErrUnknownLanguage) {
		t.Fatalf("expected ErrUnknownLanguage, got %v", err)
	}
}

func TestAllEcosystemsDetectAndInferDeps(t *testing.T) {
	root := t.TempDir()

	writeManifest(t, root, "Cargo.toml", "[workspace]\nmembers = [\"rust/*\"]\n[workspace.dependencies]\ncrate-lib = { path = \"rust/lib\" }\n")

	cases := []struct {
		lang       ecosystem.Language
		libFile    string
		libContent string
		appFile    string
		appContent string
	}{
		{
			lang:       ecosystem.LangGo,
			libFile:    "go/lib/go.mod",
			libContent: "module example.com/lib\n\ngo 1.25\n",
			appFile:    "go/app/go.mod",
			appContent: "module example.com/app\n\ngo 1.25\n\nrequire example.com/lib v0.0.0\n",
		},
		{
			lang:       ecosystem.LangJS,
			libFile:    "js/lib/package.json",
			libContent: `{"name":"@org/lib"}`,
			appFile:    "js/app/package.json",
			appContent: `{"name":"@org/app","dependencies":{"@org/lib":"workspace:*"}}`,
		},
		{
			lang:       ecosystem.LangRust,
			libFile:    "rust/lib/Cargo.toml",
			libContent: "[package]\nname = \"crate-lib\"\nversion = \"0.1.0\"\n",
			appFile:    "rust/app/Cargo.toml",
			appContent: "[package]\nname = \"crate-app\"\nversion = \"0.1.0\"\n\n[dependencies]\ncrate-lib = { workspace = true }\n",
		},
		{
			lang:       ecosystem.LangPython,
			libFile:    "python/lib/pyproject.toml",
			libContent: "[project]\nname = \"py_lib\"\n",
			appFile:    "python/app/pyproject.toml",
			appContent: "[project]\nname = \"py-app\"\n\n[tool.uv.sources]\npy-lib = { workspace = true }\n",
		},
		{
			lang:       ecosystem.LangElixir,
			libFile:    "elixir/lib/mix.exs",
			libContent: "defmodule Lib.MixProject do\n  def project, do: [app: :ex_lib]\nend\n",
			appFile:    "elixir/app/mix.exs",
			appContent: "defmodule App.MixProject do\n  def project, do: [app: :ex_app]\n  def deps, do: [{:ex_lib, path: \"../lib\"}]\nend\n",
		},
		{
			lang:       ecosystem.LangRuby,
			libFile:    "ruby/lib/Gemfile",
			libContent: "source 'https://rubygems.org'\n",
			appFile:    "ruby/app/Gemfile",
			appContent: "gem 'my_lib', path: '../lib'\n",
		},
		{
			lang:       ecosystem.LangPHP,
			libFile:    "php/lib/composer.json",
			libContent: `{"name":"org/lib"}`,
			appFile:    "php/app/composer.json",
			appContent: `{"name":"org/app","repositories":[{"type":"path","url":"../lib"}]}`,
		},
		{
			lang:       ecosystem.LangDart,
			libFile:    "dart/lib/pubspec.yaml",
			libContent: "name: dart_lib\n",
			appFile:    "dart/app/pubspec.yaml",
			appContent: "name: dart_app\ndependencies:\n  dart_lib:\n    path: ../lib\n",
		},
		{
			lang:       ecosystem.LangDotNet,
			libFile:    "dotnet/lib/Lib.csproj",
			libContent: `<Project Sdk="Microsoft.NET.Sdk"></Project>`,
			appFile:    "dotnet/app/App.csproj",
			appContent: `<Project Sdk="Microsoft.NET.Sdk"><ItemGroup><ProjectReference Include="..\lib\Lib.csproj" /></ItemGroup></Project>`,
		},
		{
			lang:       ecosystem.LangZig,
			libFile:    "zig/lib/build.zig.zon",
			libContent: `.{ .name = .zig_lib, .version = "0.1.0" }`,
			appFile:    "zig/app/build.zig.zon",
			appContent: `.{ .name = .zig_app, .dependencies = .{ .zig_lib = .{ .path = "../lib" } } }`,
		},
	}

	for _, tc := range cases {
		t.Run(string(tc.lang), func(t *testing.T) {
			eco, ok := ecosystem.Lookup(tc.lang)
			if !ok {
				t.Fatalf("Lookup(%q) not found", tc.lang)
			}
			writeManifest(t, root, tc.libFile, tc.libContent)
			writeManifest(t, root, tc.appFile, tc.appContent)

			libDir := filepath.Dir(filepath.Join(root, filepath.FromSlash(tc.libFile)))
			appDir := filepath.Dir(filepath.Join(root, filepath.FromSlash(tc.appFile)))

			libMeta, ok, err := eco.Detect(libDir)
			if err != nil || !ok {
				t.Fatalf("Detect(%s): ok=%v err=%v", libDir, ok, err)
			}
			appMeta, ok, err := eco.Detect(appDir)
			if err != nil || !ok {
				t.Fatalf("Detect(%s): ok=%v err=%v", appDir, ok, err)
			}

			targets := []ecosystem.Target{
				{Name: "lib", Dir: libDir, Meta: map[ecosystem.Language]ecosystem.Meta{tc.lang: libMeta}},
				{Name: "app", Dir: appDir, Meta: map[ecosystem.Language]ecosystem.Meta{tc.lang: appMeta}},
			}
			repo := ecosystem.NewRepo(root, targets)
			deps, err := eco.Dependencies(targets[1], repo)
			if err != nil {
				t.Fatalf("Dependencies: %v", err)
			}
			if !reflect.DeepEqual(deps, []string{"lib"}) {
				t.Errorf("deps = %v, want [lib]", deps)
			}
		})
	}
}
