# Quick Start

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

Prebuilt binaries for Linux, macOS, and Windows are also available on [GitHub Releases](https://github.com/phcurado/workspace/releases).

## Inspect a repository

Run `workspace graph` from anywhere inside a repository. No config file is
required:

```sh
workspace graph
```

Pass `--base` to compare against a Git ref and annotate changed projects:

```sh
workspace graph --base main
```

```text
● web (js)
└── ✚ ui (js)
✔ api (go)
└── ✔ core (go)
```

- `✚` modified directly (files inside the project or matching `watch` globs)
- `●` affected through a dependency
- `✔` clean

When `--head` is omitted, `workspace` compares the merge-base of `--base` and
`HEAD` against your current working tree, including untracked files.

## Run commands on affected projects

`workspace` delegates execution to whatever command you pass after `--`:

```sh
workspace run --affected --base main -- mise run test
workspace run --affected --base main --lang go -- go test ./...
workspace run --affected --base main -j 4 -- mise run check
```

Commands run in dependency order (dependencies finish before dependents start).
When `-j` / `--parallel` is greater than 1, independent projects within each
dependency wave run concurrently.

## List projects for scripts and CI

```sh
workspace list
workspace list --affected --base main
workspace list --affected --base main --format json
```
