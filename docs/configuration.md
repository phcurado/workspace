# Configuration

You don't need a config file to use `workspace`. By default it walks the repo,
respects `.gitignore`, skips build folders (`node_modules`, `vendor`, `target`,
`.venv`, `dist`, `.terraform`, and hidden folders), and stops descending once a
folder is detected as a project.

Add a `workspace.toml` when you need overrides. Unknown keys and bad glob
patterns fail with an error.

## Root `workspace.toml`

Put a `workspace.toml` at the repo root for repo-wide settings:

```toml
ignore = ["examples/*", "sandbox/**"]
watch = [".github/workflows/ci.yml"]
ignore_changes = ["LICENSE", ".goreleaser.yaml"]

# Optional: only look at specific folders instead of walking the whole repo
# projects = [".", "apps/*", "packages/*"]

# Optional: configure the repo root "." when it is a project
[root]
name = "workspace"
```

- `ignore`: folders or globs to skip during discovery.
- `projects`: limit discovery to specific folders or globs (`apps/*`,
  `packages/*`, `.`).
- `watch`: repo-relative globs that mark all projects modified when changed
  (good for shared files like CI config or a root `Makefile`).
- `ignore_changes`: repo-relative globs ignored during change detection (useful
  when `.` is a project and you don't want `LICENSE` or `.goreleaser.yaml` to
  trigger builds).
- `[root]`: sets `name`, `tags`, `deps`, or `watch` for `.` and includes `.` as
  a project. Repos with a root `go.work` containing `use .` already include `.`;
  `[root]` lets you set a fixed name instead of the folder name.

## Project `workspace.toml`

Add a `workspace.toml` inside any folder to override its settings or to include
a folder that has no manifest (like scripts, Lua, or Kubernetes configs):

```toml
name = "platform"
tags = ["deploy"]
deps = ["shared-proto"]
watch = [
  "platform.yaml",
  "infra/terraform/live/cloudflare/**",
]
```

- `name`: overrides the default project name (the folder basename). When two
  folders share a basename (`infra/dev/worker` and `infra/prod/worker`),
  `workspace` names them `dev/worker` and `prod/worker` automatically, so you
  only need `name` if you want something else.
- `tags`: labels used with `--tag`.
- `deps`: extra in-repo dependencies added on top of inferred ones (useful for
  cross-language links).
- `watch`: repo-relative globs outside the project folder that mark it modified
  when changed in Git.

## Globs

Glob fields (`ignore`, `projects`, `watch`, `ignore_changes`) take forward-slash
repo-relative paths:

- `*` matches within one path segment (`apps/*` matches `apps/api`, not
  `apps/api/sub`).
- `**` matches zero or more segments (`infra/**` matches `infra/main.tf` and
  `infra/live/prod/main.tf`).
