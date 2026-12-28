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

      - uses: jdx/mise-action@v5

      - name: Install workspace
        run: curl -fsSL https://raw.githubusercontent.com/phcurado/workspace/main/install.sh | sh

      - name: Show affected projects
        run: workspace graph --base origin/main

      - name: Lint
        run: workspace run --affected --base origin/main -- mise run lint

      - name: Test
        run: workspace run --affected --base origin/main -- mise run test

      - name: Build
        run: workspace run --affected --base origin/main -- mise run build
```

You can also export `WORKSPACE_BASE=origin/main` once (in `$GITHUB_ENV` or
`env:`) to omit `--base` from each command.

## Push to `main` and pull requests

On a pull request, compare against the PR base branch (`origin/<base_ref>`). On
a push to `main`, compare against `HEAD~1`:

```yaml
      - name: Set base ref
        run: |
          if [ "${{ github.event_name }}" = "pull_request" ]; then
            echo "WORKSPACE_BASE=origin/${{ github.base_ref }}" >> "$GITHUB_ENV"
          else
            echo "WORKSPACE_BASE=HEAD~1" >> "$GITHUB_ENV"
          fi

      - run: workspace graph
      - run: workspace run --affected -- mise run test
```

## Filtering by tag or language

Scope a CI step to a subset of affected projects:

```sh
workspace run --affected --base origin/main --lang go -- go test -race ./...
workspace run --affected --base origin/main --tag deploy -- mise run deploy
```

Use `-q` (`--quiet`) when a script only needs a yes/no check:

```sh
workspace list --quiet --affected --base origin/main --tag deploy && ./scripts/notify.sh
```

## Parallel jobs

On a single runner, pass `-j` (`--parallel`) to run independent projects
concurrently while still respecting dependency order:

```sh
workspace run --affected --base origin/main -j 4 -- mise run test
```

To fan out across separate GitHub Actions runners, pass the JSON output of
`workspace list` into a matrix:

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
      - uses: jdx/mise-action@v5
      - name: Test ${{ matrix.project.name }}
        working-directory: ${{ matrix.project.path }}
        run: mise run test
```
