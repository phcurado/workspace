<div align="center">

# workspace

<p><img title="workspace logo" src="logo.png" width="360" alt="workspace logo"></p>

**Manage monorepos across languages with minimal setup**

**[Docs](https://phcurado.github.io/workspace/) &nbsp;&nbsp;•&nbsp;&nbsp;**
**[Quick start](#quick-start) &nbsp;&nbsp;•&nbsp;&nbsp;**
**[Commands](#commands) &nbsp;&nbsp;•&nbsp;&nbsp;**
**[Configuration](#configuration) &nbsp;&nbsp;•&nbsp;&nbsp;**
**[Languages](#languages) &nbsp;&nbsp;•&nbsp;&nbsp;**
**[Releases](https://github.com/phcurado/workspace/releases)**

</div>

## Introduction

`workspace` helps you work with monorepos. It finds projects in a repository,
builds their dependency graph, checks the Git diff, and runs commands on the
affected projects in dependency order.

Use it locally or in CI across Go, JavaScript, Rust, Python, Elixir, Ruby, PHP,
Dart, .NET, Zig, Swift, Maven, Gradle, Gleam, Terraform / OpenTofu, Terragrunt,
or any other language in the same repository.

## Quick start

Install the latest release:

```sh
curl -fsSL https://raw.githubusercontent.com/phcurado/workspace/main/install.sh | sh
```

Or install with [mise](https://mise.jdx.dev) or Go:

```sh
mise use -g github:phcurado/workspace
# or
go install github.com/phcurado/workspace/cmd/workspace@latest
```

Run `workspace graph` in any repository to inspect the dependency tree and see
what changed against `main`:

```sh
workspace graph --base main
```

```text
● (js) web  [deploy]
└── ✚ (js) ui
✔ (go) api
└── ✔ (go) core
```

- `✚` modified directly
- `●` affected through a dependency
- `✔` clean

Run a command on affected projects in dependency order:

```sh
workspace run --affected --base main -- mise run test
workspace run --affected --base main --lang go -- go test ./...
```

List affected projects as JSON:

```sh
workspace list --affected --base main --format json
```

```json
[{"name": "web", "path": "apps/web", "languages": ["js"], "deps": ["ui"]}]
```

## GitHub Actions

```yaml
name: CI

on:
  pull_request:
    branches: [main]

jobs:
  ci:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with:
          fetch-depth: 0

      - run: curl -fsSL https://raw.githubusercontent.com/phcurado/workspace/main/install.sh | sh

      - run: workspace graph --base origin/main
      - run: workspace run --affected --base origin/main -- mise run lint
      - run: workspace run --affected --base origin/main -- mise run test
```

## Commands

| Command           | Description                                                                                                                   |
| ----------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| `workspace init`  | Create a starter `workspace.toml` at the repository root                                                                      |
| `workspace graph` | Print the project dependency tree (`--base`, `--head`, `--format`)                                                            |
| `workspace list`  | List projects as names, paths, or JSON (`--modified`, `--affected`, `-p`, `--lang`, `--tag`, `--format`, `-q`)                |
| `workspace run`   | Run a command across projects in dependency order (`--modified`, `--affected`, `-p`, `--lang`, `--tag`, `-j`, `--keep-going`) |

Run `workspace <command> -h` for help.

## Configuration

`workspace` works without a config file by walking the repository (respecting
`.gitignore`) and reading standard project manifests.

Add a `workspace.toml` when you need overrides.

### Root `workspace.toml`

```toml
ignore = ["examples/*", "sandbox/**"]
watch = ["mise.toml"]
ignore_changes = ["LICENSE", ".goreleaser.yaml"]

# Optional: limit discovery to specific paths instead of walking the repo
# projects = [".", "apps/*", "packages/*"]

# Optional: name/tags/deps/watch for "." when the repo root is a project
# [root]
# name = "my-project"
```

### Project `workspace.toml`

Add a `workspace.toml` inside a project directory to set tags, extra
dependencies, or watched files, or to include a directory with no manifest:

```toml
name = "platform"
tags = ["deploy"]
deps = ["shared-proto"]
watch = [
  "platform.yaml",
  "infra/terraform/live/cloudflare/**",
]
```

## Languages

Add a `workspace.toml` to any directory to include it as a project, regardless
of language.

These ecosystems are detected automatically along with their in-repo
dependencies:

| Language             | Manifest                           | In-repo dependency inference                                       |
| -------------------- | ---------------------------------- | ------------------------------------------------------------------ |
| Go                   | `go.mod`                           | `replace` directives and `go.work` modules                         |
| JS / TS              | `package.json`                     | `workspace:`, `file:`, `link:`, and `portal:` deps                 |
| Rust                 | `Cargo.toml`                       | `path` and workspace dependencies                                  |
| Python               | `pyproject.toml`                   | uv (`path` / `workspace`), Poetry `path`, and `file://`            |
| Elixir               | `mix.exs`                          | `path:` dependencies                                               |
| Ruby                 | `Gemfile`                          | `path:` / `:path =>` dependencies                                  |
| PHP                  | `composer.json`                    | `path` repositories                                                |
| Dart / Flutter       | `pubspec.yaml`                     | `path:` dependencies                                               |
| .NET (C# / F#)       | `*.csproj`, `*.fsproj`             | `<ProjectReference>` elements                                      |
| Zig                  | `build.zig.zon`                    | `.path` dependencies                                               |
| Swift                | `Package.swift`                    | `.package(path:)` dependencies                                     |
| Maven (Java)         | `pom.xml`                          | `<parent>` and `<dependencies>` coordinates                        |
| Gradle               | `build.gradle`, `build.gradle.kts` | `project(":...")` references and `settings.gradle`                 |
| Gleam                | `gleam.toml`                       | `path` dependencies                                                |
| Terraform / OpenTofu | `*.tf`, `*.tofu`                   | Local `module` `source` paths                                      |
| Terragrunt           | `terragrunt.hcl`                   | Local `terraform.source`, `dependency.config_path`, `dependencies` |

See the [docs](https://phcurado.github.io/workspace/) for more.

## License

[MIT](LICENSE)
