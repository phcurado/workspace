# Languages

`workspace` reads manifest files directly and does not run language compilers or
package managers to build the graph.

## Supported ecosystems

| Language             | Manifest                           | Local dependency inference                                         |
| -------------------- | ---------------------------------- | ------------------------------------------------------------------ |
| Go                   | `go.mod`                           | `replace` directives and `go.work` modules                         |
| JS / TS              | `package.json`                     | `workspace:`, `file:`, `link:`, and `portal:` deps                 |
| Rust                 | `Cargo.toml`                       | `path` and workspace dependencies                                  |
| Python               | `pyproject.toml`                   | uv (`path` / `workspace`), Poetry `path`, and `file://`            |
| Elixir               | `mix.exs`                          | `path:` dependencies                                               |
| Ruby                 | `Gemfile`                          | `path:` / `:path =>` dependencies                                  |
| PHP                  | `composer.json`                    | `path` repositories                                                |
| Dart / Flutter       | `pubspec.yaml`                     | `path:` dependencies                                               |
| .NET (C# / F#)       | `*.csproj`, `*.fsproj`             | `<ProjectReference>` elements                                      |
| Zig                  | `build.zig.zon`                    | `.path` dependencies                                               |
| Swift                | `Package.swift`                    | `.package(path:)` dependencies                                     |
| Maven (Java)         | `pom.xml`                          | `<parent>` and `<dependencies>` coordinates                        |
| Gradle               | `build.gradle`, `build.gradle.kts` | `project(":...")` references and `settings.gradle`                 |
| Gleam                | `gleam.toml`                       | `path` dependencies                                                |
| Terraform / OpenTofu | `*.tf`, `*.tofu`                   | Local `module` `source` paths                                      |
| Terragrunt           | `terragrunt.hcl`                   | Local `terraform.source`, `dependency.config_path`, `dependencies` |

## Multiple manifests

A folder can have more than one manifest (for example `go.mod` and
`package.json`, or `*.tf` and `terragrunt.hcl`). `workspace` detects all of them
and combines their dependencies.

## Other folders

Drop a `workspace.toml` in any folder (Lua, shell scripts, Dockerfiles,
Kubernetes manifests, docs) to include it in the graph:

```toml
tags = ["infra"]
deps = ["platform"]
```

Path-based references (like Terragrunt `terraform.source` pointing to a
Terraform module) resolve across ecosystems automatically. Anything else can be
added with `deps` or `watch` in `workspace.toml`.
