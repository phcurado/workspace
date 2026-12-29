# CI / CD

## GitHub Actions

Check out full Git history (`fetch-depth: 0`) so `workspace` can diff against
the base branch:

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

      - name: Install workspace
        run: curl -fsSL https://raw.githubusercontent.com/phcurado/workspace/main/install.sh | sh

      - name: Show affected projects
        run: workspace graph --base origin/main

      - name: Lint
        run: workspace run --affected --base origin/main -- make lint

      - name: Test
        run: workspace run --affected --base origin/main -- make test

      - name: Build
        run: workspace run --affected --base origin/main -- make build
```

## Setting `WORKSPACE_BASE` once

Set `WORKSPACE_BASE` once so you don't have to pass `--base` on every step:

```yaml
      - name: Set base ref
        run: |
          if [ "${{ github.event_name }}" = "pull_request" ]; then
            echo "WORKSPACE_BASE=origin/${{ github.base_ref }}" >> "$GITHUB_ENV"
          else
            echo "WORKSPACE_BASE=HEAD~1" >> "$GITHUB_ENV"
          fi

      - run: workspace graph
      - run: workspace run --affected -- make test
```

## Filtering steps

Run a step only on specific languages or tags:

```sh
workspace run --affected --lang go -- go test -race ./...
workspace run --affected --lang elixir -- mix test
workspace run --affected --tag deploy -- make deploy
```

Use `-q` when a script only needs a yes/no check:

```sh
workspace list -q --affected -p docs && ./scripts/deploy-docs.sh
```

## Running in parallel

On one runner, use `-j` to run independent projects at the same time
(dependencies still run first):

```sh
workspace run --affected -j 4 -- make test
```

To run each affected project on its own runner, pass `workspace list --format
json` into a matrix:

```yaml
jobs:
  plan:
    runs-on: ubuntu-latest
    outputs:
      projects: ${{ steps.affected.outputs.projects }}
    steps:
      - uses: actions/checkout@v7
        with:
          fetch-depth: 0
      - run: curl -fsSL https://raw.githubusercontent.com/phcurado/workspace/main/install.sh | sh
      - id: affected
        run: echo "projects=$(workspace list --affected --base origin/main --format json)" >> "$GITHUB_OUTPUT"

  test:
    needs: plan
    if: needs.plan.outputs.projects != '[]'
    runs-on: ubuntu-latest
    strategy:
      fail-fast: false
      matrix:
        project: ${{ fromJson(needs.plan.outputs.projects) }}
    steps:
      - uses: actions/checkout@v7
      - name: Test ${{ matrix.project.name }}
        working-directory: ${{ matrix.project.path }}
        run: make test
```
