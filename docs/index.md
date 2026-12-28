---
layout: home

hero:
  name: workspace
  text: Manage monorepos across languages
  tagline: Discover projects, build the dependency graph, check Git diffs, and run commands on affected projects in dependency order.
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
  - title: Zero setup by default
    details: Walks your repository while respecting .gitignore and detects projects from standard language manifests.
  - title: Built for polyglot repos
    details: Built-in detection and dependency inference for 10 languages, plus workspace.toml for any other directory.
  - title: Not a task runner
    details: Delegates execution to the tools your projects already use (mise, make, just, go, pnpm, cargo) in dependency order.
  - title: CI-friendly output
    details: Filter by modified, affected, language, or tag and emit plain names, paths, or JSON for CI matrices.
---
