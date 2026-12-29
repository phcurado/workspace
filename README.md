<div align="center">

# workspace

<p><img title="workspace logo" src="logo.png" width="360" alt="workspace logo"></p>

**Project discovery and dependency graphs for monorepos**

**[Docs](https://phcurado.github.io/workspace/) &nbsp;&nbsp;•&nbsp;&nbsp;**
**[Quick start](https://phcurado.github.io/workspace/getting-started) &nbsp;&nbsp;•&nbsp;&nbsp;**
**[Commands](https://phcurado.github.io/workspace/commands) &nbsp;&nbsp;•&nbsp;&nbsp;**
**[Configuration](https://phcurado.github.io/workspace/configuration) &nbsp;&nbsp;•&nbsp;&nbsp;**
**[Languages](https://phcurado.github.io/workspace/languages) &nbsp;&nbsp;•&nbsp;&nbsp;**
**[Releases](https://github.com/phcurado/workspace/releases)**

</div>

## Introduction

`workspace` discovers projects in a monorepo, maps their dependencies, checks
what changed in Git, and delegates commands to your existing tools (`go`,
`pnpm`, `cargo`, `mix`, `make`, `mise`) in dependency order.

Use it locally or in CI across Go, JS/TS, Rust, Python, Elixir, Ruby, PHP, Dart,
.NET, Zig, Swift, Maven, Gradle, Gleam, Terraform / OpenTofu, Terragrunt, or any
other folder with a `workspace.toml`.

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

Inspect the dependency graph and see what changed against `main`:

```sh
workspace graph --base main
```

```text
✔ (go) api
└── ✔ (go) core
● (js) web  [deploy]
└── ✚ (js) ui
```

- `✚` modified directly
- `●` affected through a dependency
- `✔` clean

Run a command on affected projects, dependencies first:

```sh
workspace run --affected --base main --lang js -- pnpm test
workspace run --affected --base main --lang go -- go test ./...
workspace run --affected --base main -- make test
```

List affected projects as JSON:

```sh
workspace list --affected --base main --format json
```

```json
[{"name": "ui", "path": "packages/ui", "languages": ["js"], "deps": []}, {"name": "web", "path": "apps/web", "languages": ["js"], "deps": ["ui"]}]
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
      - run: workspace run --affected --base origin/main -- make lint
      - run: workspace run --affected --base origin/main -- make test
```

See the [docs](https://phcurado.github.io/workspace/) for commands,
configuration, languages, and CI examples.

## License

[MIT](LICENSE)
