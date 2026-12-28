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
builds their dependency graph, checks the Git diff, and delegates commands to
affected projects in dependency order.

Use it locally or in CI across Go, JavaScript, Rust, Python, Elixir, Ruby, PHP,
Dart, .NET, Zig, or any other stack in the same repository.

## Quick start

Install the latest release:

```sh
curl -fsSL https://raw.githubusercontent.com/phcurado/workspace/main/install.sh | sh
```

Or with [mise](https://mise.jdx.dev) or Go:

```sh
mise use -g github:phcurado/workspace
# or
go install github.com/phcurado/workspace/cmd/workspace@latest
```

No setup is required to start. Run `workspace graph` in any repository to
inspect its dependency graph and see what changed against `main`:

```sh
workspace graph --base main
```

```text
● web (js)
└── ✚ ui (js)
✔ api (go)
└── ✔ core (go)
```

- `✚` modified directly
- `●` affected through a dependency
- `✔` clean (not modified nor affected)

Run a command on affected projects in dependency order:

```sh
workspace run --affected --base main -- mise run test
workspace run --affected --base main --lang go -- go test ./...
```

List affected projects as JSON for CI matrices:

```sh
workspace list --affected --base main --format json
```

```json
[{"name": "web", "path": "apps/web", "languages": ["js"], "deps": ["ui"]}]
```

## Commands

| Command           | Description                                                                                                                   |
| ----------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| `workspace init`  | Create a starter `workspace.toml` at the repository root                                                                      |
| `workspace graph` | Print the project dependency tree (`--base`, `--head`, `--format`)                                                            |
| `workspace list`  | List projects as names, paths, or JSON (`--modified`, `--affected`, `--lang`, `--tag`, `--format`)                            |
| `workspace run`   | Run a command across projects in dependency order (`--modified`, `--affected`, `-p`, `--lang`, `--tag`, `-j`, `--keep-going`) |

Run `workspace <command> -h` for help.

## Configuration

`workspace` works without any config file by walking the repository (respecting
`.gitignore`) and detecting projects from their manifests.

When you need overrides or extra metadata, add a `workspace.toml`.

### Root `workspace.toml` (optional)

```toml
# Directories or globs to exclude from discovery
ignore = ["examples/*", "sandbox/**"]

# Optional: restrict discovery to specific globs instead of walking the repo
# projects = ["apps/*", "packages/*"]
```

### Per-project `workspace.toml` (optional)

Place a `workspace.toml` inside any directory to configure project-specific
options or to register a directory that has no recognized language manifest
(such as `infra/` or `docs/`):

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

Any directory with a `workspace.toml` can participate in the workspace,
regardless of language.

For common stacks, `workspace` detects projects and in-repo dependencies
automatically:

| Language       | Manifest               | In-repo dependency inference                            |
| -------------- | ---------------------- | ------------------------------------------------------- |
| Go             | `go.mod`               | `replace` directives and `go.work` modules              |
| JS / TS        | `package.json`         | `workspace:`, `file:`, `link:`, and `portal:` deps      |
| Rust           | `Cargo.toml`           | `path` and workspace dependencies                       |
| Python         | `pyproject.toml`       | uv (`path` / `workspace`), Poetry `path`, and `file://` |
| Elixir         | `mix.exs`              | `path:` dependencies                                    |
| Ruby           | `Gemfile`              | `path:` / `:path =>` dependencies                       |
| PHP            | `composer.json`        | `path` repositories                                     |
| Dart / Flutter | `pubspec.yaml`         | `path:` dependencies                                    |
| .NET (C# / F#) | `*.csproj`, `*.fsproj` | `<ProjectReference>` elements                           |
| Zig            | `build.zig.zon`        | `.path` dependencies                                    |

## License

[MIT](LICENSE)
