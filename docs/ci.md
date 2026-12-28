# CI / CD

## Running checks on affected projects

In GitHub Actions, check out full Git history (`fetch-depth: 0`) so `workspace`
can compute the diff against the base branch:

```yaml
- uses: actions/checkout@v4
  with:
    fetch-depth: 0

- name: Show affected projects
  run: workspace graph --base origin/main

- name: Run checks
  run: workspace run --affected --base origin/main -- mise run check

- name: Run tests
  run: workspace run --affected --base origin/main -- mise run test
```

## Dynamic CI matrices

Use `workspace list --format json` to drive a matrix job:

```yaml
jobs:
  detect:
    runs-on: ubuntu-latest
    outputs:
      projects: ${{ steps.list.outputs.projects }}
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - id: list
        run: |
          echo "projects=$(workspace list --affected --base HEAD~1 --tag deploy --format json)" >> "$GITHUB_OUTPUT"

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
