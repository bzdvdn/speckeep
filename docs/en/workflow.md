# Workflow Model

## Default: one-pass

An ordinary task goes through `/spk-do`: one `specs/active/<slug>/do.md` (Goal, AC, tasks, proof, coverage), one pass, then `speckeep check` and `archive`. No `spec.md`, `plan.md`, or `tasks.md`. The card lives on `feature/<slug>`; `direct` (no file) is only for trivial edits on the current branch. A completed card cannot close without a Goal, a Scope section, and an `Out:` line — `check` reports them as errors, while a non-completed archive can still park the work. Before code the agent writes `do.md`, prints a short receipt (path, Goal, AC, tasks with planned `Proof:`, coverage, plus a 2–3 bullet plan), and keeps going; `workflow.approvals: all` turns that block into a stop that waits for an explicit yes.

The package lane below is an **escalation**, not the default. Use it for several modules, a public contract/API/schema/data change, security, cross-service coordination, or unclear intent. The constitution is mandatory: `speckeep check`, `guard`, and `archive` block if it is missing or empty.

## Package lane (escalation)

```text
constitution -> spec -> [plan, optional] -> tasks -> implement -> archive
```

`verify` is an optional on-demand audit: it is always available but skipped by default in the normal workflow.

Two lighter lanes keep package features closing fast without artifact bloat:

- **Package** (`/spk-package`): a multi-surface or risky idea → `spec.md` + `tasks.md` in one pass, then `implement`, plus `data-model.md` or `contracts/api.md` when the change really touches them. Ordinary tasks stay in `/spk-do` (one `do.md`). It never writes `plan.md`. After `spec.md` + `tasks.md` (and any optional design artifact) it stops at a checkpoint: it reports the artifacts and the AC coverage, then waits for an explicit yes before writing code. It escalates to the full spec reference only on hard signals — the request spans several features, a breaking change or schema migration with backfill, cross-service coordination or a security boundary, ACs that cannot be written without inventing decisions, or spec overflow. Uncertainty is recorded in `## Open Questions` and stays in package.
- **Audit loop** (`/spk-audit loop` / `speckeep converge <slug>`): after `implement`, re-checks task/proof/surface/AC coverage cheaply and reports gaps. The agent appends follow-up tasks and repeats until `converged` (hard stop after 2 fix rounds). `/spk-audit evidence` is the optional full evidence/diff report.

`speckeep guard .` is the machine gate variant: exit 0 only when every active feature is archive-ready. Features living in an OpenSpec or Spec Kit workspace can be brought in with `speckeep import openspec|speckit .`.

For new projects (Greenfield), work begins with a **Constitution** phase that codifies both the process rules and the project's technical foundation.

SpecKeep assumes branch-based delivery: each active feature should be developed in its own git branch, with the feature spec and artifact set acting as the shared source of truth instead of a mutable global memory file. The default branch naming convention is `feature/<slug>`.

### Starting the next feature

After a feature is archived and merged, start the next one in a fresh session. An ordinary task starts with `/spk-do` (one `do.md`); use `/spk-package` as the package lane for multi-surface/risky work (`spec.md` + `tasks.md`, then implementation inside package). Stay in package when unsure and record open questions. The full-spec path is internal to package and applies only on hard signals: several features in one request, a breaking change or schema migration with backfill, cross-service coordination or a security boundary, ACs that need invented decisions, or spec overflow. A natural-language request such as "build X" starts with `/spk-do`; name `/spk-package` explicitly to override. `plan` is opt-in and always comes after spec: the package plan reference is only for real design work (architectural choices that are hard to reverse, migration/rollout, or cross-service impact). A new feature legitimately re-loads its skills; within one session, never re-run a lane you are already in.

## Phase Responsibilities

### `constitution`

Defines the non-negotiable rules of the project. The phase starts with one short interview (4–6 questions, recommended answers, skip allowed) so project-specific agent rules — required checks, forbidden edits, generated code, docs sync, attribution — land in `Constraints` / `Development Workflow` instead of a separate rules file. Re-running it asks only what changed.

For from-scratch projects (Greenfield), the constitution is extended with **Tech Stack** and **Core Architecture** sections, replacing the need for a separate "zero" feature design. This creates a unified, non-archived source of truth for the entire project.

Mandatory sections:

- `Purpose`
- `Core Principles`
- `Constraints`
- `Tech Stack`
- `Core Architecture`
- `Language Policy`
- `Development Workflow`
- `Governance`
- `Last Updated`

After updating the constitution, the agent checks whether any active specs conflict with the changed rules and flags them as `NEEDS RE-INSPECT` without modifying the specs themselves.

### `spec`

Captures one feature request as a concrete spec. Acceptance criteria should use canonical `Given / When / Then` markers even when the surrounding document language is Russian.

Both lanes derive naming from the request: the agent picks a short kebab-case slug (2–5 words) and works on `feature/<slug>`. A branch named by the user becomes the working branch without changing the slug, and the spec stays branch-agnostic — the branch is execution context, not document content. If the request is ambiguous, combines multiple features, or asks to derive one spec from multiple constitutional changes, stop and ask for one concrete feature before creating the branch or spec.

### `inspect` (audit mode: intent)

`/spk-audit intent <slug>` checks consistency and quality for a single feature: missing scenarios, weak acceptance criteria, constitutional conflicts, plan drift, or missing task coverage. It is an optional check, never a required step: a clear, low-risk spec may go straight to tasks. When a report exists, it must be non-blocking (`pass` or `concerns`) to continue.

`--delta`: incremental re-check mode. After the spec is amended, re-checks only the changed sections instead of running a full inspection. Preserves valid findings from the previous report. Falls back to full inspection when changes are too broad (>50% rewritten).

A full inspection report should use a stable structure:

- `# Inspect Report: <slug>`
- `## Scope`
- `## Verdict`
- `## Errors`
- `## Warnings`
- `## Questions`
- `## Suggestions`
- `## Traceability`
- `## Next Step`

`Verdict` should be one of:

- `pass`
- `concerns`
- `blocked`

Suggested semantics:

- `pass`: no blocking problems; only minor or no warnings remain
- `concerns`: the workflow can continue, but warnings or open questions should be resolved soon
- `blocked`: the next workflow step would otherwise proceed on missing or contradictory information

When an inspection report is persisted to disk, SpecKeep should use this canonical path:

- `specs/active/<slug>/inspect.md`

Use `.speckeep/templates/inspect-report.md` as the canonical template when the report is written to disk.
Persisted inspect and verify reports should start with a machine-readable metadata block containing `report_type`, `slug`, `status`, `docs_language`, and `generated_at`.

Stable acceptance IDs such as `AC-001` make traceability lighter and easier to validate.

SpecKeep should prefer cheap helper findings as the first evidence layer for inspect:

- `check-inspect-ready` and `inspect-spec` should establish structural findings before the agent widens scope
- helper findings may carry categories such as `structure`, `traceability`, `ambiguity`, `consistency`, and `readiness`
- the inspect agent should preserve those findings in the report and only add reasoning where the cheap checks cannot prove the claim directly
- helper findings should not be silently ignored just because the broader narrative sounds acceptable

For cheap `spec <-> plan` consistency checks, SpecKeep should prefer this scope:

- always load: `CONSTITUTION.md`, `spec.md`
- load if needed: `plan.md`, `tasks.md`
- conditional deeper reads only when a concrete claim requires them: `data-model.md`, `contracts/`, `research.md`
- do not read implementation code by default

The goal is to catch obvious drift, not to run a full architectural review. Useful checks include:

- constitution-to-spec alignment
- goal alignment
- unjustified scope expansion
- acceptance-critical behavior reflected at the plan level
- plan-to-task alignment when `tasks.md` exists
- planned implementation surfaces compared with `tasks.md` `Surface Map` and `Touches:` references when both plan and tasks exist
- constitutional consistency
- justification for richer plan artifacts such as `data-model.md` and `contracts/`

### `plan`

Optional/opt-in: use plan only when the feature needs design work (multiple realistic options, data-model/contracts changes, migration/rollout, or cross-boundary impact). For small/low-risk changes, skip to `tasks`.

Produces technical design artifacts for one feature package:

- `plan.md`
- `data-model.md`
- `contracts/`
- `research.md` (optional) — used to identify and resolve technical unknowns, architecture trade-offs, or integration constraints before finalizing the implementation plan.

### `tasks`

Turns the plan (when present) or the spec into executable tasks. `tasks.md` lives next to other feature artifacts inside `specs/active/<slug>/`.

SpecKeep uses **Lazy Decomposition** to keep context narrow:

- **Phase `tasks`**: Produces a phase-based map tied to functional boundaries. The task count is not capped: a package uses as many tasks as the deliverable needs; micro-tasks (1-5 lines of code) are still discouraged. One artifact may take several passes — a session is not a deliverable.
- **Phase `implement`**: The agent can perform **In-place Decomposition** by adding indented sub-tasks (e.g., `T1.1.1`) to the active task only.

Tasks should be grouped by phase and use phase-scoped task IDs such as `T1.1`, `T1.2`, and `T2.1`.

Acceptance coverage should reference those task IDs directly:

```text
AC-001 -> T1.1, T2.1
```

Targeted repair: fix the specific tasks named by an audit finding without rewriting the full task list. If the repair reveals a plan-level flaw, stop and re-run `/spk-package <slug>` for the design instead of patching tasks.

### `implement`

Executes unfinished tasks and updates `tasks.md`.

**In-place Decomposition rules**:

- Sub-tasks MUST NOT add new files to the `Touches:` list of the parent task.
- Sub-tasks MUST NOT change the `AC-*` mapping of the parent task.
- If decomposition reveals a plan-level flaw, the agent MUST stop and request a plan update.

**Spec evolution** is allowed and expected: implementation often reveals a missing requirement or a wrong assumption. In that case update `spec.md` and `tasks.md` together — new or amended `AC-*` plus the task that covers it — and continue. Never leave the spec ahead of the tasks. Anything larger (new scope, design change) is still a stop: re-run `/spk-package <slug>`. Structural drift stays deterministic: `converge` and `check` report `acceptance_not_covered` and `unknown_acceptance_reference` when the AC set and task coverage disagree.

Default behavior should remain full-run: without explicit scope flags, SpecKeep continues through all unfinished tasks in task-list order.

Selective execution is allowed when the user explicitly narrows scope:

- `--phase <number>` for one implementation phase
- `--tasks <task-id-list>` for one or more specific task IDs such as `T1.1,T2.1`

`--continue`: resume mode. Starts from the first unfinished task, trusting that all previously checked-off tasks are correctly completed. Batch-reads only the surfaces from remaining unfinished tasks. Useful after session interruptions (timeout, context overflow).

`--phase` and `--tasks` should not be combined in the same run.

When selective execution skips unfinished earlier work, SpecKeep should warn about the sequencing risk without silently broadening scope.

During implementation, SpecKeep should emit short runtime progress updates whenever it starts or completes a phase in the active execution scope.

Evidence for completed work is recorded as `Proof:` entries in `tasks.md` — that is what `speckeep trace`, `speckeep doctor`, and archive gates read; there are no trace markers in source code.

For every completed task (`[x]`) in `tasks.md`, write a `Proof:` line directly under the checked task:

- format: `Proof: <kind> <path> [<anchor>]`, where `kind` is `code|test|docs|chore` (or `command exit=0 <cmd>`, or `manual <path> <note>`), `path` is a repo-root-relative path, and `anchor` is the owning function/test/type name (optional but recommended)
- examples: `Proof: code src/handlers/export.go ExportHandler`, `Proof: test src/tests/export_test.go TestExportFlow`, `Proof: docs docs/export.md`
- a `[x]` task without at least one `Proof:` entry is NOT done; `speckeep check` and a `completed` archive block it
- `Proof:` entries MUST point to existing files (missing file is a hardened error); anchors SHOULD resolve to owning symbols (missing anchor is a warning)

Change attribution is separate from proof: `Touches:` records what a task plans to change, while `Proof:` records the evidence. Right after creating `feature/<slug>`, pin the base commit with `speckeep trace init <slug>`; `speckeep trace <slug> --files` then shows the actual diff mapped to tasks, and `speckeep trace --file <path>` answers "which spec changed this file" across active and archived features. Archive stores the mapping in `changes.json`.

Those phase-status updates should follow the project's configured agent language rather than defaulting to English.

### `verify` (audit mode: evidence)

`/spk-audit evidence <slug>` is the optional post-implementation check: it confirms that completed work is aligned with tasks and project rules, and safe to move on. It is never required by default — the normal flow goes from `implement` straight to `archive`. `workflow.verify: required` turns it into a gate before archive.

The evidence audit uses **traceability data** collected via `./.speckeep/scripts/trace.* <slug>`, which reads `Proof:` lines from `tasks.md` to confirm that implementation matches task claims and acceptance criteria. It never scans source code for annotations; it reads the touched diff only for the standards review.

A full verification report should use a stable structure:

- `# Verify Report: <slug>`
- `## Scope`
- `## Verdict`
- `## Checks`
- `## Errors`
- `## Warnings`
- `## Review`
- `## Questions`
- `## Not Verified`
- `## Next Step`

`verify` covers two axes:

- **Spec coverage** — every `AC-*` has evidence and every completed task has a valid `Proof:`.
- **Standards** — the implemented diff is reviewed for duplicated logic, dead code, misleading names, unhandled errors, weakened tests, and changes that bypass existing abstractions. Review is scoped to the files this feature touched (`changes.json` / `Touches:` plus `Unmapped` drift).

Review findings are capped at 10 and recorded as `blocker|major|minor — path:line — why`. Findings are reported, not fixed. Only `blocker` forces the verdict to `blocked`; `major`/`minor` do not block `pass`. If no diff is available, the section says `skipped (no diff)`.

Recommended report details:

- `## Scope` should record the audit mode(s) used (`intent`, `evidence`, `diff`, `loop`, `scope`, `challenge`)
- `## Scope` should list the concrete surfaces that were inspected
- `## Verdict` should include `archive_readiness`
- `## Verdict` should include a one-line summary of why the verdict is justified
- `## Checks` should include `task_state`
- `## Checks` should include `acceptance_evidence` for the `AC-*` items actually confirmed
- `## Checks` should include `implementation_alignment` tied to the concrete surface inspected
- `## Not Verified` should list material claims or surfaces that were intentionally not checked

`Verdict` should be one of:

- `pass`
- `concerns`
- `blocked`

Suggested semantics:

- `pass`: no blocking problems are present; only minor or no warnings remain
- `concerns`: the feature can move forward, but warnings or open questions should be resolved soon
- `blocked`: archive or completion claims would otherwise proceed on contradictory implementation state or unfinished required work

Use `concerns` rather than `pass` when the evidence is partial but no concrete contradiction has been found.

On request, persist the report to `specs/active/<slug>/verify.md`; otherwise it stays in the conversation. A persisted `verify.md` whose status is not `pass` vetoes archive.

Use `.speckeep/templates/verify.md` as the canonical template when the report is written to disk.

Persisted verify reports should start with the same machine-readable metadata block used by inspect reports: `report_type`, `slug`, `status`, `docs_language`, and `generated_at`.

Run `speckeep check <slug> .` first: it is the cheap, deterministic readiness pass; the audit adds only the judgment `check` cannot make.

Use `.speckeep/scripts/verify-task-state.sh <slug>` as the cheapest first-pass helper when you only need task-state confirmation.

Note: generated `.speckeep/scripts/*` wrappers compute the project root from the script location and pass it via `--root`, so they can be executed from any working directory.

### `archive`

Copies a completed, superseded, rejected, abandoned, or deferred feature package into `specs/archived/<YYYY-MM-DD>/<slug>/` (the legacy `<slug>/<date>` layout stays readable).

Archive is CLI-only. For `completed`, the feature must be deterministically proven — no open tasks, every `[x]` task has a valid `Proof:`, and the verify policy is satisfied; a `verify.md` with status other than `pass` vetoes archiving. `superseded`, `abandoned`, `rejected`, and `deferred` skip those gates and may archive incomplete work (they still require an explicit `--reason`). Default archive status is `completed`. Legacy `completed` features without `Proof:` must add evidence or be archived with a non-completed status and a reason.

`--compact` archives lean: it stores only `summary.md` plus a `snapshot.sha` git pointer (branch + commit + file list) instead of copying every artifact — the full history already lives in git. Restore (`--restore`) re-creates the files via `git show`. Compact requires committed artifacts and a git repo.

### `finish`

Local-merge close for a completed feature: `speckeep finish <slug> .` archives the feature, commits the archive snapshot on the feature branch, merges the branch into the base branch with `--no-ff`, and deletes the local feature branch. It requires the feature/hotfix branch checked out and a clean worktree; the target defaults to `main`, then `master` (`--into <branch>` overrides, e.g. `--into dev`; the branch must exist locally). It never pushes and never deletes remote branches. Use `archive` instead when merging via a pull request, or for deferred/abandoned features.

## Optional Commands

These commands sit beside the phase chain. None of them is a gate and none is required for a normal feature.

| Command | Use it when | Artifact |
|---|---|---|
| `/spk-package` | a card is not enough: multi-module, contract/data/security, cross-service | `spec.md` + `tasks.md` (+ on-demand artifacts) |
| `/spk-audit` | you want an independent `intent`/`evidence`/`diff`/`loop`/`scope` check | none, or a report on request |
| `/spk-grill` | the idea is raw and the design tree is unresolved | none |
| `/spk-repo-map` | navigation index is stale or missing | `REPOSITORY_MAP.md` |
| `/spk-module-context` | a module contract is missing or stale | `<module>/module-context/context.md` (+ `module-context/README.md`) |
| `/spk-module-changes` | module history is missing or needs backfill | `<module>/module-context/changelog/*.md` |
| `/spk-glossary` | shared domain language is needed | `.speckeep/glossary.md` |
| `do:research` | a technical unknown must be resolved from primary sources | `research.md` |
| `do:diagnose` | a bug's cause is unknown | none (fix + regression test) |
| `do:hotfix` | the cause is known and the fix is small | `hotfix.md` |
| `resume` | a fresh session must pick up the feature quickly | none |
| `handoff` | the state must be shared with a person or another session | handoff summary |
| `recap` | you want a project-wide status board | none |
| `rollback` | completed tasks must return to unfinished | `tasks.md` |

`/spk-grill` and `do:research` end by pointing at `/spk-do` or `/spk-package`; they never write a spec themselves. `resume` writes nothing and is deliberately thinner than `handoff`. Legacy phase names (`inspect`, `verify`, `converge`, `challenge`, `scope`) are audit modes inside `/spk-audit`; their prompt files are no longer generated.

## Closing a Feature

| Situation | Use |
|---|---|
| merge through a pull request | `speckeep archive <slug> .`, then push the branch and open a PR — `archive` never commits; the human reviews and commits |
| merge locally, no PR | `speckeep finish <slug> .` (optionally `--into <branch>`) |
| park unfinished work | `speckeep archive <slug> . --status deferred --reason "<why>"` |
| supersede or abandon | `speckeep archive <slug> . --status superseded --reason "<why>"` (or `abandoned`) |

## Why This Chain Exists

The chain keeps the product strict without becoming bureaucratic:

- architecture and workflow rules come first
- user intent becomes a spec before technical planning starts
- technical planning happens before task breakdown
- implementation follows tasks instead of improvisation
- deterministic `Proof:` evidence (and optional verification when a full audit is desired) confirms readiness before archive
- completed feature packages can be archived without bloating the active workspace
