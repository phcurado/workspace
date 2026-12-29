# Commands

You can run any command from any folder inside a Git repo. `workspace` finds the
repo root automatically.

## `workspace init`

Creates a starter `workspace.toml` at the repo root. Fails if one already
exists.

```sh
workspace init
```

## `workspace graph`

Prints the project dependency tree. Top-level items are projects nothing else
depends on, ordered by folder, language, and name.

```sh
workspace graph
workspace graph --base main
workspace graph --base origin/main --head HEAD --format json
workspace graph --icons
```

With `--base` (or `WORKSPACE_BASE`), each project shows its status:

- `✚` modified directly
- `●` affected through a dependency
- `✔` clean

| Flag       | Env              | Description                                              |
| ---------- | ---------------- | -------------------------------------------------------- |
| `--base`   | `WORKSPACE_BASE` | Git base ref; shows `✚`, `●`, `✔` change status          |
| `--head`   | `WORKSPACE_HEAD` | Git head ref (defaults to working tree)                  |
| `--format` |                  | Output format: `tree` (default) or `json`                |
| `--icons`  |                  | Show Nerd Font language icons instead of `(lang)` labels |

Set `NO_COLOR=1` to disable colors.

## `workspace list`

Prints projects matching your filters, or every project if you pass none.

```sh
workspace list
workspace list --affected --base main
workspace list --lang go --tag deploy --format path
workspace list --affected --base main --format json
```

Use `-q` in scripts when you only need a yes/no check (`0` if at least one
project matches, `1` if not):

```sh
if workspace list -q --affected --base origin/main -p docs; then
  echo "docs changed"
fi
```

| Flag              | Env              | Description                                                   |
| ----------------- | ---------------- | ------------------------------------------------------------- |
| `--modified`      |                  | Only directly modified projects (requires `--base`)           |
| `--affected`      |                  | Modified projects and their dependents (requires `--base`)    |
| `--base`          | `WORKSPACE_BASE` | Git base ref                                                  |
| `--head`          | `WORKSPACE_HEAD` | Git head ref (defaults to working tree)                       |
| `-p`, `--project` |                  | Match specific project name (repeatable)                      |
| `--lang`          |                  | Match by language (repeatable)                                |
| `--tag`           |                  | Match by tag from `workspace.toml` (repeatable)               |
| `--format`        |                  | Output format: `name` (default), `path`, or `json`            |
| `-q`, `--quiet`   |                  | Print nothing; exit `0` if any project matches, `1` otherwise |

## `workspace run`

Runs the command after `--` inside each matching project folder, dependencies
first.

```sh
workspace run --lang go -- go test ./...
workspace run --affected --base main --lang elixir -- mix test
workspace run -p api -p web -- make build
workspace run --affected --base main -j 4 --keep-going -- make test
```

Projects run one at a time by default (`-j 1`) and stop on the first failure.
Pass `-j` greater than `1` to run independent projects in parallel with aligned
project prefixes, or `--keep-going` to keep running remaining projects after a
failure.

| Flag               | Env              | Description                                                |
| ------------------ | ---------------- | ---------------------------------------------------------- |
| `--modified`       |                  | Only directly modified projects (requires `--base`)        |
| `--affected`       |                  | Modified projects and their dependents (requires `--base`) |
| `--base`           | `WORKSPACE_BASE` | Git base ref                                               |
| `--head`           | `WORKSPACE_HEAD` | Git head ref (defaults to working tree)                    |
| `-p`, `--project`  |                  | Run only on specific project name (repeatable)             |
| `--lang`           |                  | Filter by language (repeatable)                            |
| `--tag`            |                  | Filter by tag from `workspace.toml` (repeatable)           |
| `-j`, `--parallel` |                  | Max concurrent projects per wave (default `1`)             |
| `--keep-going`     |                  | Keep running remaining projects after failures             |
| `--icons`          |                  | Show Nerd Font language icons in project headers           |

Each command gets three environment variables:

- `WORKSPACE_ROOT`: absolute path to the repo root
- `WORKSPACE_PROJECT`: project name
- `WORKSPACE_PROJECT_PATH`: repo-relative path to the project

## Exit codes

- `0`: success (or a match for `workspace list -q`)
- `1`: runtime error, failed command, or no match for `workspace list -q`
- `2`: invalid flags or arguments
