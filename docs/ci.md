# CI / CD

## Running checks on affected projects

In GitHub Actions, check out full Git history (`fetch-depth: 0`) and set
`WORKSPACE_BASE` once so every subsequent command stays short:

```yaml
- uses: actions/checkout@v7
  with:
    fetch-depth: 0

- name: Set base ref
  run: echo "WORKSPACE_BASE=origin/main" >> "$GITHUB_ENV"

- name: Show affected projects
  run: workspace graph

- name: Run checks
  run: workspace run -a -- mise run check

- name: Run tests
  run: workspace run -a -- mise run test
```

## Dynamic CI matrices

Use `workspace list -a --format json` to drive a matrix job:

```yaml
jobs:
  detect:
    runs-on: ubuntu-latest
    outputs:
      projects: ${{ steps.list.outputs.projects }}
    steps:
      - uses: actions/checkout@v7
        with:
          fetch-depth: 0
      - id: list
        run: echo "projects=$(workspace list -a --base HEAD~1 --tag deploy --format json)" >> "$GITHUB_OUTPUT"

  deploy:
    needs: detect
    if: needs.detect.outputs.projects != '[]'
    runs-on: ubuntu-latest
    strategy:
      matrix:
        project: ${{ fromJSON(needs.detect.outputs.projects) }}
    steps:
      - run: echo "Deploying ${{ matrix.project.name }} from ${{ matrix.project.path }}"
```
