# Self-Hosting and Development

## Developing SpecKeep Itself

Inside the SpecKeep repository, generated `/.speckeep/` is local development output and stays gitignored; `AGENTS.md` is committed and hand-maintained, so the repo itself needs no generated workspace. Smoke tests run against a throwaway `speckeep demo` workspace.

## Recommended Local Workflow

```bash
go test ./...
go build -o bin/speckeep ./src/cmd/speckeep
./bin/speckeep demo /tmp/speckeep-demo --agents claude
./bin/speckeep doctor /tmp/speckeep-demo
./bin/speckeep doctor /tmp/speckeep-demo --json
sh scripts/release-check.sh --quick
```

`release-check.sh` is the same end-to-end gate CI runs: static analysis, the Go suites, a demo workspace with every agent target, feature readiness and trace, the archive lifecycle, refresh idempotency, and `doctor`.

## Current Test Coverage

The repository already includes unit tests for:

- config loading, defaults, save, and path resolution
- project initialization and agent lifecycle operations
- workspace health checks through `doctor`
- spec listing, reading, and template-based creation
- localized template asset consistency
- agent file generation
- CLI-level command behavior

## Why `doctor` and `cleanup-agents` Matter

When you test multiple agent targets, it is easy to leave stale generated files behind. SpecKeep separates these concerns:

- `remove-agent` updates config and removes files for selected enabled targets
- `cleanup-agents` removes leftover artifacts for targets that are no longer enabled
- `doctor` reports missing files as `error` and leftover artifacts as `warning`

## Source of Truth

The main sources of truth in this repository are:

- `src/` for Go code
- `src/internal/templates/assets/lang/` for localized generated assets
- `README.md` for product summary
- `MVP.md` for the current product model
- `docs/` for broader documentation
