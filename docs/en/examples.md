# Examples

> **2.0:** ordinary work uses `/spk-do` (one `do.md` card). `/spk-package` is the escalation for multi-module, contract/data/security, cross-service, or unclear work. `/spk-audit` is the independent checker. The 1.x recipes (propose/spec/plan/tasks/implement/verify/resume/recap/...) are kept in the [1.x docs](/v1/en/examples).

## Quick Usage Patterns

### New Project

```bash
mkdir billing-api && cd billing-api
speckeep init . --lang en --agents claude --shell sh
speckeep doctor .
```

`init` writes `.speckeep/` (config, templates, scripts), the managed block in `AGENTS.md`, and the agent skills. Then create the constitution — nothing closes without it:

```text
/spk-constitution
```

Answer for the stack you actually ship. The constitution is short and testable: purpose, non-negotiables, stack/architecture, workflow/DoD, branching, languages. The phase also writes a ≤120-word `.speckeep/constitution.summary.md` — project-specific rules only (MUST/MUST NOT, checks, docs sync); speckeep mechanics stay out of it because `AGENTS.md` and `rules.md` already carry them.

Then start the first task:

```text
/spk-do add-health-endpoint
```

### Existing Project

Do not let the agent scan the repository with `ls`/`find`. Build durable context first:

```text
/spk-repo-map
/spk-module-context src/billing
/spk-constitution
```

- `REPOSITORY_MAP.md` — entrypoints, top-level code, key paths, and a `## Modules & Context` index. Compact and code-only.
- `src/billing/module-context/context.md` — what the module does, its contracts, gotchas.
- `CONSTITUTION.md` — the non-negotiable rules.

After that an ordinary request goes straight to `/spk-do`; the agent reads the map and the touched module context instead of re-deriving the architecture every session.

### Close Intents in Chat

You do not have to type CLI commands. When the work is done, `speckeep check` prints the intent it accepts:

```text
verdict:  ready
next:     speckeep archive export-report .
reply:    archive
```

Replying `archive` means: archive the package, then merge through a PR or by hand. If `speckeep finish` is available, the line becomes `reply: archive | finish`, and `finish` means: archive, commit the snapshot, merge `--no-ff` into the base branch, delete the local branch. `archive` is the safe default.

## 1. One-Pass Card, End to End

Request:

```text
/spk-do Let a user export the current filtered report view as CSV.
```

The agent creates `feature/export-report`, writes `specs/active/export-report/do.md`, and snapshots proof with `speckeep baseline export-report .`:

```md
# Export report as CSV

Status: in-progress
Mode: card
Context: .speckeep/constitution.summary.md, REPOSITORY_MAP.md, server/report_export/module-context/context.md
Baseline: worktree:1a2b3c4d

## Goal
Let a user export the current filtered report view as CSV.
Out: XLSX export and scheduled exports.

## Acceptance Criteria
- AC-001 Given a report with visible rows When the user clicks "Export CSV" Then a CSV with headers and those rows downloads.
- AC-002 Given an empty report When the user clicks "Export CSV" Then a headers-only CSV downloads without an error.

## Scope
- In: server/report_export/, client/report_table_toolbar/
- Out: server/report_filters/

## Tasks
- [x] T1.1 Serialize the filtered rows as CSV — Touches: server/report_export/handler.go
      Proof: code server/report_export/handler.go ExportHandler
- [x] T1.2 Wire the export endpoint — Touches: server/report_export/handler.go
      Proof: test server/report_export/handler_test.go TestExportCSV
- [ ] T1.3 Add the toolbar button — Touches: client/report_table_toolbar/README.md
- [ ] T1.4 Cover the empty state — Touches: tests/report_export/README.md

## Acceptance Coverage
- AC-001 -> T1.1, T1.2, T1.3
- AC-002 -> T1.1, T1.4
```

Rules that matter in that file:

- every `[x]` has a `Proof: <kind> <path> [<anchor>]` line right under it; `trace`, `doctor`, and `archive` read only these lines;
- `Touches:` is the plan; `git diff --name-only` is the fact — anything unexplained is a scope violation;
- there is no task or line cap: split for an independent deliverable/contract, not for task count.

Check readiness while working:

```text
$ speckeep check export-report .
verdict:  ready
next:     /spk-do export-report
checks:   warnings=1  warning_categories=readiness=1
detail:   warning [readiness] open tasks remain in specs/active/export-report/do.md
```

When the last task closes, the same command proposes the close:

```text
hint:     card looks closeable — run `speckeep archive export-report .`

verdict:  ready
next:     speckeep archive export-report .
reply:    archive
```

Close it:

```text
$ speckeep archive export-report .
║ status: completed
║ mode: move
║ archive_dir: .../specs/archived/2026-12-04/export-report
```

`--compact` stores only `summary.md` plus a `snapshot.sha` git pointer instead of copying every artifact; `--restore` brings the files back. Park or reject work with `--status deferred|superseded|abandoned|rejected --reason "<why>"` — those statuses skip the proof gates, so they are not a way around a missing `Proof:`.

## 2. Package Lane (Escalation)

Escalate only on real signals: several modules or features, a public contract/API/schema change or a backfill, security, cross-service coordination, or ACs that cannot be written without inventing decisions.

```text
/spk-package Support idempotency keys on POST /invoices across the billing API and the payment worker.
```

The lane writes:

- `spec.md` — goal, ACs (`AC-*`), scope, open questions;
- `tasks.md` — `Surface Map`, tasks with `Touches:` and `Proof:`, `## Implementation Context`, `## Acceptance Coverage`;
- on demand only: `plan.md` (real design choices, migration/rollout), `data-model.md`, `contracts/api.md`, `research.md`.

Keep `spec.md` ≤ ~80 lines; `tasks.md` holds as many tasks as the deliverable needs. Split a package only for an independent deliverable/contract, never for task or session count.

When the artifacts are ready the lane stops at a checkpoint: it reports `spec.md`/`tasks.md` and the AC coverage, then waits for an explicit yes before writing code.

Implementation is still the same discipline: one phase at a time, minimal diff, only `Touches:`, a `Proof:` under every closed task:

```md
- [x] T2.1 Store the idempotency key with the invoice — Touches: billing/idempotency.go
      Proof: code billing/idempotency.go StoreKey
- [x] T2.2 Reject a replay with the stored response — Touches: billing/idempotency.go
      Proof: test billing/idempotency_test.go TestReplayReturnsStored
```

Close the same way: `speckeep check` → `speckeep archive` (or `finish` for a local merge).

## 3. Audit Recipes

`/spk-audit` is one independent checker with modes. It reports; it never rewrites code or expands scope.

| Mode | Use it when | Output |
|---|---|---|
| `intent` | before writing: is the card/spec clear and testable? | findings, no verdict |
| `evidence` | before closing: does every AC/task have observable proof? | `pass` / `concerns` / `blocked` |
| `diff` | the change is written and you want a standards review | ≤10 findings |
| `loop` | evidence gaps should become follow-up tasks and repeat | no report file; hard stop after 2 rounds |
| `scope` | the boundary feels fuzzy | findings |
| `challenge` | you want the assumptions attacked before committing | findings + minimal fixes |

Examples:

```text
/spk-audit intent partner-scheduling
/spk-audit evidence export-report
/spk-audit diff export-report
/spk-audit loop partner-scheduling
```

Default for a finished card or package is `evidence` + `diff`; for a draft it is `intent`.

`evidence` reads `Proof:` lines, not source annotations. It flags open tasks, missing or stale proof, coverage gaps, and `Touches:` surfaces that do not exist. With `workflow.verify: required`, run it before `archive` and persist the report to `verify.md`; otherwise `speckeep check` plus `Proof:` is enough.

## 4. Navigation and Shared Language

```text
/spk-repo-map
/spk-module-context src/billing
/spk-glossary
```

- `REPOSITORY_MAP.md` must stay honest when entrypoints or top-level structure change. It saves more tokens than any prompt optimization: agents read it once per session instead of globbing, and re-read it only after the map itself changed.
- `module-context/context.md` is per module: purpose, how it works, contracts, gotchas. `REPOSITORY_MAP.md` points to it, never duplicates it; changes live in `module-context/changelog/`.
- `.speckeep/glossary.md` fixes the domain language once (`Invoice`, `Reconciliation`, `Export run`), so the agent stops inventing synonyms. Only `/spk-glossary` creates it.

## 5. Shaping a Raw Idea

```text
/spk-grill Add a way for partners to schedule ingestion with retry overrides.
```

The agent asks the design-tree frontier in rounds (1–5 questions each, each with a recommended answer), finds facts itself, and stops when the frontier is empty or after the hard cap of **3 rounds / 12 questions**. It writes no files; it ends with settled decisions, open questions, and the next lane: `/spk-do` for an ordinary task, `/spk-package` when the idea spans several features, breaks a contract, or needs cross-service work.

## 6. Brownfield Constitution

```text
/spk-constitution
```

Inputs: the request plus the minimum repo context needed to state constraints. Output: `CONSTITUTION.md` (path from `project.constitution_file`) and the compact summary.

The rule is "fewest testable rules", not a manifesto: no `TBD` placeholders, no philosophy. When docs and code disagree, code and its project manifest win, and the mismatch is recorded as Known Debt.

## 7. Guard in CI

`speckeep guard` is the machine gate: exit 0 only when every active feature is archive-ready.

```yaml
- name: speckeep guard
  run: |
    go build -o bin/speckeep ./src/cmd/speckeep
    ./bin/speckeep guard .
```

Combined with `archive`-on-merge, this keeps a branch from landing with open tasks or unproven work.

## 8. Import and Upgrade

```bash
speckeep import openspec ./
speckeep import speckit ./
```

Existing feature directories are never overwritten; they are reported as skipped. Imported `tasks.md` is best-effort — re-run `/spk-package <slug>` when you want it regenerated with the current format.

Upgrading the binary does not touch project-local prompts and skills:

```bash
speckeep self check
speckeep self upgrade
speckeep refresh . --dry-run
speckeep refresh .
speckeep doctor .
```

In 2.0 `refresh` also removes the retired `sdd` router, the per-phase skills, and the legacy phase prompts. `doctor` reports missing files as errors and leftover artifacts as warnings.

## 9. Try It Without a Project

```bash
speckeep demo ./speckeep-demo --agents claude
cd speckeep-demo
speckeep check export-report .
speckeep trace export-report .
speckeep doctor .
```

The demo is a worked card with two tasks left open on purpose — enough to see `check`, `trace`, and the close hints immediately.
