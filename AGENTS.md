# workspace

This repo holds the `workspace` Go CLI (`cmd/workspace`, `internal/`) and its VitePress docs (`docs/`).

## Commands

- Run `mise run ci` from the repo root to verify changes (see `mise.toml` for individual tasks).
- When docs change, run `mise -C docs run ci`.

## Package boundaries

- Each `internal/<domain>` package owns its types, sentinel errors and rules. Keep `cmd/workspace` thin: parse flags, wire domain calls and map errors to exit codes (`0` ok, `1` runtime error, `2` usage error).
- Write domain logic as plain functions that take their inputs as arguments, rather than as methods on a struct that holds dependencies. Only use a struct when it genuinely manages lifecycle state.
- Name each file after the domain concept it holds and keep its types and rules together, instead of splitting by technical layer (`types.go`, `helpers.go`, `utils.go`) or introducing a generic `core/` package.
- Each language ecosystem lives in one file under `internal/ecosystem` and owns its detection, dependency inference, color and icon behind `Ecosystem`. Adding or removing a language should not require switches in other packages.
- Use typed string enums for closed sets and plain `string` only for open identifiers.
- Prefer Go's standard library over wrapper layers or heavy UI frameworks, and keep direct dependencies minimal.
- `workspace` discovers projects, builds their graph, diffs Git and delegates commands to each project's own tools. Don't turn it into a task runner, guess missing config or fall back silently on invalid input.
- Don't keep deprecated flags, config keys, workflow options or compatibility shims around. Remove obsolete paths cleanly and update callers and docs in the same change.
- Update `README.md` and affected pages under `docs/` whenever commands, flags, config keys or ecosystems change.

## Tests

- Tests for `foo.go` go in `foo_test.go` in the same folder. Add cases to that file instead of creating a new one named after a bug, scenario or PR, and reuse existing fixtures.
- Use a table with `t.Run` when cases share setup and checks. When they need different setup or assertions, such as success and error cases, write separate tests instead of adding flags and branches to the loop.
- A test is worth keeping only if it fails when the production code is wrong. Before you keep one, break the code it covers and check that it fails. Every bug fix or behavior change ships with a test that fails without it. Don't add a test to tick a box or raise coverage.
- Test what the code does, not how it does it. Call it the way its callers do (exported functions or CLI `execute`), so a refactor that keeps the behavior keeps the test passing.
- Don't assert which helper ran or what a constant's value is.
- Check errors with `errors.Is` or `errors.As`, not by matching `err.Error()`, unless the user-facing message itself is the contract.
- Prefer real dependencies (`t.TempDir()` and real `git` repos with `commit.gpgsign=false`) over mocks. In CLI tests, clear `WORKSPACE_BASE` and `WORKSPACE_HEAD` with `t.Setenv` so host or CI environment variables don't leak in.
- When touching rendering or terminal detection, also run tests with `GITHUB_ACTIONS=true FORCE_COLOR=1`.
- When several functions call the same helper, test that helper's behavior once through one of them rather than repeating the same cases everywhere.
- To cover another input on a branch that's already tested, add a row to that test's table instead of writing a new test.
- Don't sleep to wait for a goroutine or a timer. Coordinate with channels or contexts, or use `testing/synctest`.
- Don't weaken a failing test to make it pass.

## Commits

- Keep diffs focused on the task and leave unrelated code alone. Squash exploratory churn with `jj` so history stays clean.
- Keep comments short: explain decisions that aren't obvious, and update them when the code changes.
- Commit messages follow Conventional Commits (`feat(scope): ...`, `fix(scope): ...`, `docs:`, `chore:`).
