# speckeep — Agent Guide

Lightweight Proof Cards kit for development agents. Module: `speckeep` (Go).

## Map

- `src/cmd/speckeep/` — CLI entrypoint; `src/internal/` — packages (`cli`, `workflow`, `project`, `templates`, `agents`, `doctor`, `status`, `trace`)
- `src/internal/templates/assets/` — generated templates per language (`lang/en/`, `lang/ru/`) and the `demo/` workspace
- `docs/` — VitePress site; `docs/v1/` is the frozen 1.x docs; `demo/` — tape and GIF assets
- `.speckeep/` — local self-host output, gitignored, never committed
- `README.md` / `README.ru.md`, `MVP.md`, `CHANGELOG.md` — product docs

## Workflow

Default is the one-pass card: `/spk-do` writes `specs/active/<slug>/do.md` (Goal/AC/tasks/`Proof:`) and closes with `speckeep archive <slug> .`. Escalate to `/spk-package` (spec/inspect/plan/tasks/implement) only for multi-module, contract/data/security, cross-service, or unclear work; `/spk-audit` is the on-demand independent check, and `workflow.verify: required` makes `/spk-audit evidence` mandatory before archive. Hotfix work lives on `hotfix/<slug>`, everything else on `feature/<slug>`.

No `[x]` without `Proof:`, no `archive` without a non-empty constitution — the canonical proof, verify-gate, end-block, and close rules live in the generated `agents-snippet.md`. Its source is `src/internal/templates/assets/lang/{en,ru}/templates/agents-snippet.md`; edit both languages, never fork copies into prompts. Gate with `speckeep check <slug> .`; `archive` is the default close, `finish` only on an explicit merge request.

## Development Rules

- `gofmt`/`go vet`/`go test ./...` — clean before commit.
- Clean Architecture: domain → application → infrastructure; external deps behind interfaces; `context.Context` first.
- Do not commit `.speckeep/`, `bin/`, build output, or secrets.
- Language: docs and agent replies Russian, godoc Russian, identifiers English.

## Templates

Templates are embedded: edit `src/internal/templates/assets/` in both `lang/en/` and `lang/ru/`, keep sizes within `TestContextFootprintBudgets`, then check with `speckeep demo ./test-demo` and `speckeep refresh <dir>`.

## Build

`go build -ldflags "-X speckeep/src/internal/cli.Version=<ver>" -o bin/speckeep ./src/cmd/speckeep`
