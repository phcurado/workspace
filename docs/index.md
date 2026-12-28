---
layout: home

hero:
  name: workspace
  text: Manage monorepos across languages
  tagline: Find projects, build their dependency graph, check Git diffs, and run commands on affected projects in dependency order.
  image:
    src: /logo.png
    alt: workspace
  actions:
    - theme: brand
      text: Quick Start
      link: /getting-started
    - theme: alt
      text: Commands
      link: /commands
    - theme: alt
      text: GitHub
      link: https://github.com/phcurado/workspace

features:
  - title: Automatic discovery
    details: Walks the repository while respecting .gitignore and reads standard project manifests without requiring a config file.
  - title: 16 ecosystems out of the box
    details: Detects projects and in-repo dependencies for Go, JS/TS, Rust, Python, Elixir, Ruby, PHP, Dart, .NET, Zig, Swift, Maven, Gradle, Gleam, Terraform/OpenTofu, and Terragrunt.
  - title: Delegates to your tools
    details: Runs whatever command you pass (mise, make, just, go, pnpm, cargo) in dependency order instead of replacing your task runner.
  - title: Git-aware filtering
    details: Filter by modified, affected, language, or tag locally and in CI, with name, path, or JSON output.
---
