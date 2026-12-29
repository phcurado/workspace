---
layout: home

hero:
  name: workspace
  text: Project discovery and dependency graphs for monorepos
  tagline: Find projects, map their dependencies, check what changed in Git, and run your own tools only where needed.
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
  - title: Works without config
    details: Walks your repo, respects .gitignore, and reads standard manifests like go.mod, package.json, Cargo.toml, and pyproject.toml.
  - title: Polyglot
    details: Detects projects and local dependencies across 16 ecosystems, including Go, JS/TS, Rust, Python, Swift, Maven, Gradle, Terraform, and Terragrunt.
  - title: Bring your own tools
    details: Delegates to go, pnpm, cargo, mix, make, mise, or any shell command instead of defining tasks in a new config format.
  - title: Local and CI
    details: Diff against any Git ref to see what changed, run checks on affected projects, or pass JSON into a CI matrix.
---
