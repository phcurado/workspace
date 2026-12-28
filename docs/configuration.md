# Configuration

`workspace` works without a config file. By default it walks the repository,
respects `.gitignore`, skips common build and dependency directories
(`node_modules`, `vendor`, `target`, `.venv`, `dist`, and hidden directories),
and stops descending once a directory is recognized as a project.

Add a `workspace.toml` when you need overrides. Unknown keys return an error.

## Root `workspace.toml`

Controls discovery for the repository:

```toml
ignore = ["examples/*", "sandbox/**"]

# Optional: restrict discovery to specific paths or globs
# projects = ["apps/*", "packages/*"]
```

- `ignore`: repo-relative globs to skip during discovery.
- `projects`: repo-relative globs limiting which directories are discovered.
  Include `"."` if the repository root itself is a project (for example,
  `projects = [".", "docs"]`).

## Project `workspace.toml`

Add a `workspace.toml` inside any directory to configure that project or to
include a directory that has no language manifest (such as `infra/` or `docs/`):

```toml
name = "platform"
tags = ["deploy"]
deps = ["shared-proto"]
watch = [
  "platform.yaml",
  "infra/terraform/live/cloudflare/**",
]
```

- `name`: overrides the default project name (the directory basename). Required
  if two projects share the same directory basename.
- `tags`: labels used with `--tag`.
- `deps`: extra in-repo dependencies merged with inferred dependencies.
- `watch`: repo-relative globs outside the project directory that mark it
  modified when changed in Git.
