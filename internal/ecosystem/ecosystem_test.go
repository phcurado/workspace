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
		t.Run(string(eco.Language), func(t *testing.T) {
			got, err := ecosystem.ParseLanguage(string(eco.Language))
			if err != nil {
				t.Fatalf("ParseLanguage(%q): %v", eco.Language, err)
			}
			if got != eco.Language {
				t.Errorf("got %q, want %q", got, eco.Language)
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
		eco        ecosystem.Ecosystem
		libFile    string
		libContent string
		appFile    string
		appContent string
	}{
		{
			eco:        ecosystem.Go,
			libFile:    "go/lib/go.mod",
			libContent: "module example.com/lib\n\ngo 1.25\n",
			appFile:    "go/app/go.mod",
			appContent: "module example.com/app\n\ngo 1.25\n\nrequire example.com/lib v0.0.0\n",
		},
		{
			eco:        ecosystem.JS,
			libFile:    "js/lib/package.json",
			libContent: `{"name":"@org/lib"}`,
			appFile:    "js/app/package.json",
			appContent: `{"name":"@org/app","dependencies":{"@org/lib":"workspace:*"}}`,
		},
		{
			eco:        ecosystem.Rust,
			libFile:    "rust/lib/Cargo.toml",
			libContent: "[package]\nname = \"crate-lib\"\nversion = \"0.1.0\"\n",
			appFile:    "rust/app/Cargo.toml",
			appContent: "[package]\nname = \"crate-app\"\nversion = \"0.1.0\"\n\n[dependencies]\ncrate-lib = { workspace = true }\n",
		},
		{
			eco:        ecosystem.Python,
			libFile:    "python/lib/pyproject.toml",
			libContent: "[project]\nname = \"py_lib\"\n",
			appFile:    "python/app/pyproject.toml",
			appContent: "[project]\nname = \"py-app\"\n\n[tool.uv.sources]\npy-lib = { workspace = true }\n",
		},
		{
			eco:        ecosystem.Elixir,
			libFile:    "elixir/lib/mix.exs",
			libContent: "defmodule Lib.MixProject do\n  def project, do: [app: :ex_lib]\nend\n",
			appFile:    "elixir/app/mix.exs",
			appContent: "defmodule App.MixProject do\n  def project, do: [app: :ex_app]\n  def deps, do: [{:ex_lib, path: \"../lib\"}]\nend\n",
		},
		{
			eco:        ecosystem.Ruby,
			libFile:    "ruby/lib/Gemfile",
			libContent: "source 'https://rubygems.org'\n",
			appFile:    "ruby/app/Gemfile",
			appContent: "gem 'my_lib', path: '../lib'\n",
		},
		{
			eco:        ecosystem.PHP,
			libFile:    "php/lib/composer.json",
			libContent: `{"name":"org/lib"}`,
			appFile:    "php/app/composer.json",
			appContent: `{"name":"org/app","repositories":[{"type":"path","url":"../lib"}]}`,
		},
		{
			eco:        ecosystem.Dart,
			libFile:    "dart/lib/pubspec.yaml",
			libContent: "name: dart_lib\n",
			appFile:    "dart/app/pubspec.yaml",
			appContent: "name: dart_app\ndependencies:\n  dart_lib:\n    path: ../lib\n",
		},
		{
			eco:        ecosystem.DotNet,
			libFile:    "dotnet/lib/Lib.csproj",
			libContent: `<Project Sdk="Microsoft.NET.Sdk"></Project>`,
			appFile:    "dotnet/app/App.csproj",
			appContent: `<Project Sdk="Microsoft.NET.Sdk"><ItemGroup><ProjectReference Include="..\lib\Lib.csproj" /></ItemGroup></Project>`,
		},
		{
			eco:        ecosystem.Zig,
			libFile:    "zig/lib/build.zig.zon",
			libContent: `.{ .name = .zig_lib, .version = "0.1.0" }`,
			appFile:    "zig/app/build.zig.zon",
			appContent: `.{ .name = .zig_app, .dependencies = .{ .zig_lib = .{ .path = "../lib" } } }`,
		},
		{
			eco:        ecosystem.Swift,
			libFile:    "swift/lib/Package.swift",
			libContent: `let package = Package(name: "Core")`,
			appFile:    "swift/app/Package.swift",
			appContent: "let package = Package(\n  name: \"App\",\n  dependencies: [\n    .package(name: \"Core\", path: \"../lib\"),\n  ]\n)\n",
		},
		{
			eco:        ecosystem.Maven,
			libFile:    "maven/lib/pom.xml",
			libContent: `<project><groupId>com.example</groupId><artifactId>core</artifactId></project>`,
			appFile:    "maven/app/pom.xml",
			appContent: `<project><parent><groupId>com.example</groupId><artifactId>root</artifactId></parent><artifactId>app</artifactId><dependencies><dependency><groupId>${project.groupId}</groupId><artifactId>core</artifactId></dependency></dependencies></project>`,
		},
		{
			eco:        ecosystem.Gradle,
			libFile:    "gradle/lib/build.gradle.kts",
			libContent: `plugins { kotlin("jvm") }`,
			appFile:    "gradle/app/build.gradle.kts",
			appContent: "dependencies {\n  implementation(project(\":gradle:lib\"))\n}\n",
		},
		{
			eco:        ecosystem.Gleam,
			libFile:    "gleam/lib/gleam.toml",
			libContent: "name = \"core\"\n",
			appFile:    "gleam/app/gleam.toml",
			appContent: "name = \"app\"\n\n[dependencies]\ncore = { path = \"../lib\" }\n",
		},
		{
			eco:        ecosystem.Terraform,
			libFile:    "tf/lib/main.tofu",
			libContent: "variable \"name\" {}\n",
			appFile:    "tf/app/main.tf",
			appContent: "module \"vpc\" {\n  source = \"../lib\"\n}\n",
		},
		{
			eco:        ecosystem.Terragrunt,
			libFile:    "tg/lib/terragrunt.hcl",
			libContent: "inputs = {}\n",
			appFile:    "tg/app/terragrunt.hcl",
			appContent: "dependency \"vpc\" {\n  config_path = \"../lib\"\n}\n",
		},
	}

	for _, tc := range cases {
		t.Run(string(tc.eco.Language), func(t *testing.T) {
			writeManifest(t, root, tc.libFile, tc.libContent)
			writeManifest(t, root, tc.appFile, tc.appContent)

			libDir := filepath.Dir(filepath.Join(root, filepath.FromSlash(tc.libFile)))
			appDir := filepath.Dir(filepath.Join(root, filepath.FromSlash(tc.appFile)))

			libMeta, ok, err := tc.eco.Detect(libDir)
			if err != nil || !ok {
				t.Fatalf("Detect(%s): ok=%v err=%v", libDir, ok, err)
			}
			appMeta, ok, err := tc.eco.Detect(appDir)
			if err != nil || !ok {
				t.Fatalf("Detect(%s): ok=%v err=%v", appDir, ok, err)
			}

			targets := []ecosystem.Target{
				{Name: "lib", Dir: libDir, Meta: map[ecosystem.Language]ecosystem.Meta{tc.eco.Language: libMeta}},
				{Name: "app", Dir: appDir, Meta: map[ecosystem.Language]ecosystem.Meta{tc.eco.Language: appMeta}},
			}
			repo := ecosystem.NewRepo(root, targets)
			deps, err := tc.eco.Dependencies(targets[1], repo)
			if err != nil {
				t.Fatalf("Dependencies: %v", err)
			}
			if !reflect.DeepEqual(deps, []string{"lib"}) {
				t.Errorf("deps = %v, want [lib]", deps)
			}
		})
	}
}

func TestCommentedDepsIgnored(t *testing.T) {
	root := t.TempDir()

	cases := []struct {
		eco        ecosystem.Ecosystem
		libFile    string
		appFile    string
		appContent string
	}{
		{
			eco:        ecosystem.Elixir,
			libFile:    "ex/lib/mix.exs",
			appFile:    "ex/app/mix.exs",
			appContent: "defmodule App.MixProject do\n  # {:lib, path: \"../lib\"}\nend\n",
		},
		{
			eco:        ecosystem.Ruby,
			libFile:    "rb/lib/Gemfile",
			appFile:    "rb/app/Gemfile",
			appContent: "# gem 'lib', path: '../lib'\n",
		},
		{
			eco:        ecosystem.Zig,
			libFile:    "zg/lib/build.zig.zon",
			appFile:    "zg/app/build.zig.zon",
			appContent: ".{ .name = .app, // .lib = .{ .path = \"../lib\" }\n}\n",
		},
		{
			eco:        ecosystem.Dart,
			libFile:    "dt/lib/pubspec.yaml",
			appFile:    "dt/app/pubspec.yaml",
			appContent: "name: app\n# dependencies:\n#   lib:\n#     path: ../lib\n",
		},
		{
			eco:        ecosystem.Swift,
			libFile:    "sw/lib/Package.swift",
			appFile:    "sw/app/Package.swift",
			appContent: "let package = Package(\n  name: \"App\",\n  dependencies: [\n    // .package(path: \"../lib\"),\n  ]\n)\n",
		},
		{
			eco:        ecosystem.Gradle,
			libFile:    "gr/lib/build.gradle.kts",
			appFile:    "gr/app/build.gradle.kts",
			appContent: "dependencies {\n  // implementation(project(\":gr:lib\"))\n}\n",
		},
		{
			eco:        ecosystem.Terraform,
			libFile:    "tfc/lib/main.tf",
			appFile:    "tfc/app/main.tf",
			appContent: "# module \"vpc\" {\n#   source = \"../lib\"\n# }\n// module \"vpc2\" { source = \"../lib\" }\n",
		},
		{
			eco:        ecosystem.Terragrunt,
			libFile:    "tgc/lib/terragrunt.hcl",
			appFile:    "tgc/app/terragrunt.hcl",
			appContent: "# dependency \"vpc\" { config_path = \"../lib\" }\n// terraform { source = \"../lib\" }\n",
		},
	}

	for _, tc := range cases {
		t.Run(string(tc.eco.Language), func(t *testing.T) {
			writeManifest(t, root, tc.libFile, "name: lib\n")
			writeManifest(t, root, tc.appFile, tc.appContent)
			libDir := filepath.Dir(filepath.Join(root, filepath.FromSlash(tc.libFile)))
			appDir := filepath.Dir(filepath.Join(root, filepath.FromSlash(tc.appFile)))
			targets := []ecosystem.Target{
				{Name: "lib", Dir: libDir},
				{Name: "app", Dir: appDir},
			}
			deps, err := tc.eco.Dependencies(targets[1], ecosystem.NewRepo(root, targets))
			if err != nil {
				t.Fatalf("Dependencies: %v", err)
			}
			if len(deps) != 0 {
				t.Errorf("expected commented dep to be ignored, got %v", deps)
			}
		})
	}
}

func TestGradleNestedSettingsAndCustomProjectDir(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "mobile/settings.gradle.kts", "include(\":app\", \":core\")\nproject(\":core\").projectDir = file(\"libs/shared-core\")\n")
	writeManifest(t, root, "mobile/libs/shared-core/build.gradle.kts", `plugins { kotlin("jvm") }`)
	writeManifest(t, root, "mobile/app/build.gradle.kts", "dependencies {\n  implementation(project(\":core\"))\n}\n")

	coreDir := filepath.Join(root, "mobile", "libs", "shared-core")
	appDir := filepath.Join(root, "mobile", "app")
	targets := []ecosystem.Target{
		{Name: "shared-core", Dir: coreDir},
		{Name: "app", Dir: appDir},
	}
	deps, err := ecosystem.Gradle.Dependencies(targets[1], ecosystem.NewRepo(root, targets))
	if err != nil {
		t.Fatalf("Gradle.Dependencies: %v", err)
	}
	if !reflect.DeepEqual(deps, []string{"shared-core"}) {
		t.Fatalf("deps = %v, want [shared-core]", deps)
	}
}

func TestMavenParentRelativePath(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "jvm/parent/pom.xml", `<project><groupId>com.example</groupId><artifactId>parent</artifactId></project>`)
	writeManifest(t, root, "jvm/service/pom.xml", `<project><parent><groupId>com.example</groupId><artifactId>parent</artifactId><relativePath>../parent/pom.xml</relativePath></parent><artifactId>service</artifactId></project>`)

	parentDir := filepath.Join(root, "jvm", "parent")
	svcDir := filepath.Join(root, "jvm", "service")
	targets := []ecosystem.Target{
		{Name: "parent", Dir: parentDir},
		{Name: "service", Dir: svcDir},
	}
	deps, err := ecosystem.Maven.Dependencies(targets[1], ecosystem.NewRepo(root, targets))
	if err != nil {
		t.Fatalf("Maven.Dependencies: %v", err)
	}
	if !reflect.DeepEqual(deps, []string{"parent"}) {
		t.Fatalf("deps = %v, want [parent]", deps)
	}
}

func TestTerragruntCrossModuleAndDependenciesBlock(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "infra/modules/vpc/main.tf", "variable \"cidr\" {}\n")
	writeManifest(t, root, "infra/live/iam/terragrunt.hcl", "inputs = {}\n")
	writeManifest(t, root, "infra/live/dns/terragrunt.hcl", "inputs = {}\n")
	writeManifest(t, root, "infra/live/app/terragrunt.hcl", `
terraform {
  source = "../../modules/vpc//."
}

dependencies {
  paths = ["../iam", "../dns"]
}
`)

	targets := []ecosystem.Target{
		{Name: "vpc", Dir: filepath.Join(root, "infra", "modules", "vpc")},
		{Name: "iam", Dir: filepath.Join(root, "infra", "live", "iam")},
		{Name: "dns", Dir: filepath.Join(root, "infra", "live", "dns")},
		{Name: "app", Dir: filepath.Join(root, "infra", "live", "app")},
	}
	deps, err := ecosystem.Terragrunt.Dependencies(targets[3], ecosystem.NewRepo(root, targets))
	if err != nil {
		t.Fatalf("Terragrunt.Dependencies: %v", err)
	}
	want := []string{"vpc", "iam", "dns"}
	if !reflect.DeepEqual(deps, want) {
		t.Fatalf("deps = %v, want %v", deps, want)
	}
}
