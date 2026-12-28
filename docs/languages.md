# Languages

Add a `workspace.toml` to any directory to include it as a project, even if its
language is not listed below. A single directory can also contain multiple
manifests (for example, `go.mod` and `package.json`), and dependency inference
runs for all of them.

These ecosystems are detected automatically:

| Language             | Manifest                           | In-repo dependency inference                                       |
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

For cross-language or dynamic dependencies that static manifest parsing cannot
see, declare `deps` or `watch` in the project's `workspace.toml`.
