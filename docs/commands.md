# Commands

## `workspace init`

Creates a starter `workspace.toml` at the repository root. Fails if one already
exists.

```sh
workspace init
```

## `workspace graph`

Prints the project dependency graph.

```sh
workspace graph
workspace graph --base main
workspace graph --base origin/main --head HEAD --format json
```

| Flag       | Env              | Description                                                     |
| ---------- | ---------------- | --------------------------------------------------------------- |
| `--base`   | `WORKSPACE_BASE` | Git base ref. Enables change status annotations (`✚`, `●`, `✔`) |
| `--head`   | `WORKSPACE_HEAD` | Git head ref. Defaults to the working tree when omitted         |
| `--format` |                  | Output format: `tree` (default) or `json`                       |
| `--icons`  |                  | Show Nerd Font language icons instead of `(lang)` labels        |

Set `NO_COLOR=1` to disable ANSI colors.

## `workspace list`

Lists matching projects.

```sh
workspace list
workspace list --affected --base main
workspace list --lang go --tag deploy --format path
workspace list --affected --base main --format json
```

| Flag              | Env              | Description                                                          |
| ----------------- | ---------------- | -------------------------------------------------------------------- |
| `--modified`      |                  | Only directly modified projects (requires `--base`)                  |
| `--affected`      |                  | Modified and transitively dependent projects (requires `--base`)     |
| `--base`          | `WORKSPACE_BASE` | Git base ref                                                         |
| `--head`          | `WORKSPACE_HEAD` | Git head ref (defaults to working tree)                              |
| `-p`, `--project` |                  | Explicit project name (repeatable)                                   |
| `--lang`          |                  | Filter by language (repeatable)                                      |
| `--tag`           |                  | Filter by tag from `workspace.toml` (repeatable)                     |
| `--format`        |                  | Output format: `name` (default), `path`, or `json`                   |
| `-q`, `--quiet`   |                  | Suppress output; exit 0 if at least one project matches, 1 otherwise |

## `workspace run`

Runs a command inside each matching project directory, in dependency order.

```sh
workspace run -- mise run test
workspace run --affected --base main -- mise run check
workspace run -p api -p web -- make build
workspace run --affected --base main -j 4 --keep-going -- mise run test
```

| Flag               | Env              | Description                                                      |
| ------------------ | ---------------- | ---------------------------------------------------------------- |
| `--modified`       |                  | Only directly modified projects (requires `--base`)              |
| `--affected`       |                  | Modified and transitively dependent projects (requires `--base`) |
| `--base`           | `WORKSPACE_BASE` | Git base ref                                                     |
| `--head`           | `WORKSPACE_HEAD` | Git head ref (defaults to working tree)                          |
| `-p`, `--project`  |                  | Explicit project name (repeatable)                               |
| `--lang`           |                  | Filter by language (repeatable)                                  |
| `--tag`            |                  | Filter by tag from `workspace.toml` (repeatable)                 |
| `-j`, `--parallel` |                  | Max concurrent projects per dependency wave (default `1`)        |
| `--keep-going`     |                  | Continue running remaining projects after failures               |
| `--icons`          |                  | Show Nerd Font language icons in project headers                 |

Each delegated process receives:

- `WORKSPACE_ROOT`: absolute path to the repository root
- `WORKSPACE_PROJECT`: project name
- `WORKSPACE_PROJECT_PATH`: repository-relative path to the project
