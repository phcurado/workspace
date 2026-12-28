<div align="center">

# workspace

<p><img title="workspace logo" src="logo.png" width="360" alt="workspace logo"></p>

**Manage monorepos across languages with minimal setup**

**[Quick start](#quick-start) &nbsp;&nbsp;•&nbsp;&nbsp;**
**[Commands](#commands) &nbsp;&nbsp;•&nbsp;&nbsp;**
**[Languages](#languages) &nbsp;&nbsp;•&nbsp;&nbsp;**
**[Releases](https://github.com/phcurado/workspace/releases)**

</div>

## Introduction

`workspace` helps you work with monorepos. It finds projects in a repository,
builds their dependency graph, checks the Git diff and runs tasks on
the affected projects in dependency order.

Use it locally or in CI across Go, JavaScript, Rust, Python, Elixir, or any other
stack in the same repository.

## Quick start

Install the latest release:

```sh
go install github.com/phcurado/workspace/cmd/workspace@latest
```

Initialize a workspace at the repository root:

```sh
workspace init
```

Inspect the dependency graph and see what changed against `main`:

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

Run a task only on affected projects, in dependency order:

```sh
workspace run test --affected --base main
```

List affected projects as JSON for CI matrices:

```sh
workspace list --affected --base main --format json
```

```json
[{"name": "web", "path": "apps/web", "type": "javascript"}]
```

## Commands

| Command           | Description                                                                                          |
| ----------------- | ---------------------------------------------------------------------------------------------------- |
| `workspace init`  | Create a starter config at the repository root                                                       |
| `workspace graph` | Print the project dependency tree (`--base`, `--head`)                                               |
| `workspace list`  | List projects as lines or JSON (`--modified`, `--affected`, `--has`, `--format`)                     |
| `workspace run`   | Run a command across projects in dependency order (`--modified`, `--affected`, `-p`, `--keep-going`) |

Run `workspace <command> -h` for help.

## Languages

Any project directory can participate in the workspace, regardless of language.

For common stacks, `workspace` also detects projects and in-repo dependencies
automatically:

- **Go**: `go.mod`
- **JS / TS**: `package.json`
- **Rust**: `Cargo.toml`
- **Python**: `pyproject.toml`
- **Elixir**: `mix.exs`

## License

[MIT](LICENSE)
