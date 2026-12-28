# Quick Start

`workspace` finds projects in a repository, infers in-repo dependencies, checks
what changed in Git, and runs commands on affected projects in dependency order.

## Install

Install the latest release:

```sh
curl -fsSL https://raw.githubusercontent.com/phcurado/workspace/main/install.sh | sh
```

Or install with [mise](https://mise.jdx.dev):

```sh
mise use -g github:phcurado/workspace
```

Or with Go:

```sh
go install github.com/phcurado/workspace/cmd/workspace@latest
```

Prebuilt binaries are also available on
[GitHub Releases](https://github.com/phcurado/workspace/releases).

## Inspect the graph

Run `workspace graph` from anywhere inside a repository:

```sh
workspace graph
```

Pass `--base` to compare against a Git ref:

```sh
workspace graph --base main
```

```text
● (js) web  [deploy]
└── ✚ (js) ui
✔ (go) api
└── ✔ (go) core
```

- `✚` modified directly (files inside the project or matching `watch` globs)
- `●` affected through a dependency
- `✔` clean

Pass `--icons` to show Nerd Font language icons instead of `(go)`, `(js)`, etc.
Set `NO_COLOR=1` to disable colors.

When `--head` is omitted, `workspace` compares the merge-base of `--base` and
`HEAD` against the current working tree, including untracked files.

## Run commands on affected projects

Pass the command to run after `--`:

```sh
workspace run --affected --base main -- mise run test
workspace run --affected --base main --lang go -- go test ./...
workspace run --affected --base main -j 4 -- mise run check
```

Dependencies finish before dependents start. With `-j` greater than 1,
independent projects in the same wave run in parallel.

## List projects

```sh
workspace list
workspace list --affected --base main
workspace list --affected --base main --format json
```
