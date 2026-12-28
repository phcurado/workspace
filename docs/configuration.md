# Configuration

`workspace` requires no configuration to start. By default it walks the
repository, respects `.gitignore`, skips standard dependency/build directories
(`node_modules`, `vendor`, `target`, `.venv`, `dist`, etc.), and stops
descending once a directory is recognized as a project.

When you need overrides or extra metadata, add a `workspace.toml`. Unknown keys
are rejected so typos fail immediately.

## Root `workspace.toml` (optional)

Place at the repository root to control discovery:

```toml
# Directories or globs to exclude from discovery
ignore = ["examples/*", "sandbox/**"]

# Restrict discovery to specific globs instead of walking the full repository
# projects = ["apps/*", "packages/*"]
```

- `ignore`: repo-relative globs to skip during discovery.
- `projects`: optional repo-relative globs restricting which directories are
  considered as projects.

## Per-project `workspace.toml` (optional)

Place inside any directory to configure project-specific options, or to
register a directory that has no recognized language manifest (such as `infra/`
or `docs/`):

```toml
name = "platform"
tags = ["deploy"]
deps = ["shared-proto"]
watch = [
  "platform.yaml",
  "infra/terraform/live/cloudflare/**",
]
```

- `name`: overrides the default project name (which is the directory basename).
  Required if two projects share the same directory basename.
- `tags`: labels usable with `--tag`.
- `deps`: explicit in-repo dependencies merged with auto-inferred dependencies.
- `watch`: repo-relative globs outside the project directory that mark it
  modified when matched in a Git diff.
