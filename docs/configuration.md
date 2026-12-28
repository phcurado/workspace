# Configuration

`workspace` works without a config file. By default it walks the repository,
respects `.gitignore`, skips common build and dependency directories
(`node_modules`, `vendor`, `target`, `.venv`, `dist`, and hidden directories),
and stops descending once a directory is recognized as a project. If a root
`go.work` explicitly includes `.`, the repository root is discovered
automatically as well.

Add a `workspace.toml` when you need overrides. Unknown keys return an error.

## Root `workspace.toml`

Controls discovery and change detection for the repository:

```toml
ignore = ["examples/*", "sandbox/**"]
watch = ["mise.toml"]
ignore_changes = ["LICENSE", ".goreleaser.yaml"]

# Optional: restrict discovery to specific paths or globs
# projects = [".", "apps/*", "packages/*"]

# Optional: metadata for the repository root "." when it is a project
[root]
name = "workspace"
```

- `ignore`: repo-relative globs to skip during discovery.
- `projects`: repo-relative globs limiting which directories are discovered.
  Include `"."` if the repository root itself is a project.
- `watch`: repo-relative globs that mark all projects modified when changed.
- `ignore_changes`: repo-relative globs excluded from change detection (for
  example, root docs or release files when `.` is a project).
- `[root]`: optional `name`, `tags`, `deps`, and `watch` for the root `"."`
  project. Setting `[root]` also includes `"."` in discovery.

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

- `name`: overrides the default project name (the directory basename, or the
  shortest unique path suffix when two directories share the same basename).
- `tags`: labels used with `--tag`.
- `deps`: extra in-repo dependencies merged with inferred dependencies.
- `watch`: repo-relative globs outside the project directory that mark it
  modified when changed in Git.
