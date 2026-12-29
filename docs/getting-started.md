# Quick Start

`workspace` discovers projects in a monorepo, maps their dependencies, checks
what changed in Git, and delegates commands to each project's own tools in
dependency order.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/phcurado/workspace/main/install.sh | sh
```

Or install with [mise](https://mise.jdx.dev) or Go:

```sh
mise use -g github:phcurado/workspace
# or
go install github.com/phcurado/workspace/cmd/workspace@latest
```

Prebuilt binaries are also on
[GitHub Releases](https://github.com/phcurado/workspace/releases).

## Inspect the graph

Say your repo looks like this:

```text
apps/
  api/go.mod           # depends on packages/core
  web/package.json     # depends on packages/ui
packages/
  core/go.mod
  ui/package.json
```

Run `workspace graph` from anywhere inside the repo:

```sh
workspace graph
```

```text
(go) api
└── (go) core
(js) web
└── (js) ui
```

`workspace` reads `go.mod` and `package.json` directly, skips gitignored
folders, and builds the graph without a config file.

If you use a Nerd Font in your terminal, pass `--icons` to show language icons
instead of `(go)` and `(js)`.

## Check what changed

Edit a file in `packages/ui/` and compare against `main`:

```sh
workspace graph --base main
```

```text
✔ (go) api
└── ✔ (go) core
● (js) web
└── ✚ (js) ui
```

- `✚` modified directly
- `●` affected because a dependency changed
- `✔` clean

When `--head` is left out, `workspace` compares `main` against your working
tree, including untracked files. Pass `--head HEAD` to check committed changes
only.

## Run commands on affected projects

Put the command to run after `--`:

```sh
workspace run --affected --base main --lang js -- pnpm test
```

```text
ui  $ pnpm test
│ PASS src/button.test.ts
└─ Done in 410ms

web  $ pnpm test
│ PASS src/app.test.ts
└─ Done in 620ms

✓ 2/2 passed  1.03s
```

`ui` runs before `web` because `web` depends on `ui`. `api` and `core` are
skipped.

You can filter by language, tag, or project name, or run independent projects in
parallel with `-j`:

```sh
workspace run --affected --base main --lang go -- go test ./...
workspace run --affected --base main --lang elixir -- mix test
workspace run --affected --base main --lang rust -- cargo test
workspace run --affected --base main -j 4 -- make check
```

## List projects

Use `workspace list` when you only want project names, paths, or JSON:

```sh
workspace list --affected --base main
```

```text
ui
web
```

```sh
workspace list --affected --base main --format json
```

```json
[{"name":"ui","path":"packages/ui","languages":["js"],"deps":[]},{"name":"web","path":"apps/web","languages":["js"],"deps":["ui"]}]
```

See [Configuration](configuration.md) for tags, extra dependencies, and watch
globs, or [CI / CD](ci.md) for GitHub Actions examples.
