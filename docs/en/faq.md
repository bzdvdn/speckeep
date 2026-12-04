# FAQ

## What is the difference between `/spk-do` and `/spk-package`?

`/spk-do` is the default: one `do.md` card (Goal, AC, tasks, `Proof:`) for an ordinary task, then `speckeep check` and `archive`.

`/spk-package` is the escalation for multi-module, contract/data/security, cross-service, or unclear work: `spec.md` + `tasks.md` (plus `plan.md`, `data-model.md`, or `contracts/` when the change really needs them). It is self-contained — the retired per-phase spec/tasks/implement skills are not coming back.

## When should I create `research.md`?

Create `research.md` only when there is real uncertainty that should be preserved:

- external protocol or integration details need investigation
- multiple architecture options are being evaluated
- a design decision needs supporting evidence

Do not create it by default for every feature.

## When should I archive a feature?

Archive a feature when it is no longer active in the main workflow, for example when it is:

- completed
- superseded
- rejected
- abandoned
- deferred

The archive keeps historical context without bloating the active workspace.

## Should I use `archive` or `finish`?

- `speckeep archive <slug> .` is the default and the safe choice: it closes the artifact package only, and you merge through a PR or by hand afterwards. Use it for `completed`, `deferred`, `superseded`, `abandoned`, and `rejected` features.
- `speckeep finish <slug> .` is the local-merge shortcut: archive + commit the snapshot + `merge --no-ff` into `main`/`master` (or `--into <branch>`) + delete the local feature branch. Use it only when you explicitly want the branch closed locally. It never pushes or deletes remote branches.

## Why did the agent start coding without asking?

`/spk-do` is a one-pass lane by design: it writes `do.md` and implements without a pause. The agent still writes `do.md` and prints a short receipt (path, Goal, AC, tasks, planned `Proof:`, coverage, and a 2–3 bullet plan) before touching code. Set `workflow.approvals: all` in `.speckeep/speckeep.yaml` to make the card stop after `do.md` and wait for an explicit yes. `/spk-package` always stops at its checkpoint.

## When should I escalate from `/spk-do` to `/spk-package`?

Stay in `/spk-do` while one card can hold the work: one surface, clear ACs, no contract or data change. Escalate when the request spans several modules or features, changes a public contract/API/schema or needs a backfill, touches security, coordinates across services, or cannot be written without inventing decisions. Uncertainty alone is not a reason to escalate — record it in the card and ask one targeted question.

## I upgraded but the old commands still exist — why?

Prompts and skills are project-local. Upgrading the binary does not touch `.speckeep/templates/prompts/` or the generated skill directories, so run `speckeep refresh .` (preview it with `--dry-run`). In 2.0 refresh also removes the retired `sdd` router, the per-phase skill files, and the legacy phase prompts; only the eight active skills remain.

## Does `verify` review code quality?

Yes. `verify` has two axes: AC/evidence coverage and a standards review of the implemented diff (duplicated logic, dead code, misleading names, unhandled errors, weakened tests). Findings are capped at 10, recorded in `## Review`, and only `blocker` forces `blocked`. Review never rewrites code — it reports.

## Implementation revealed a gap in the spec — what now?

That is normal, not drift. Update `spec.md` and `tasks.md` together: add or amend the `AC-*` and add the task that covers it, then continue. Never leave the spec ahead of the tasks. If the gap is a design or scope change, stop and re-run `/spk-package <slug>`. `converge` and `check` also report an AC with no task coverage.

## What is the difference between `remove-agent` and `cleanup-agents`?

`remove-agent` updates `.speckeep/speckeep.yaml` and removes generated files for the selected enabled targets.

`cleanup-agents` removes leftover orphaned files that no longer match the enabled target set in config.

Use `doctor` after either one if you want to verify workspace health.

## How do I update prompts, scripts, and agent files in an existing project?

Use `speckeep refresh [path]`.

`refresh` updates only SpecKeep-managed generated artifacts such as `.speckeep/templates/`, `.speckeep/scripts/`, `.speckeep/speckeep.yaml`, project-local agent files, and the managed SpecKeep block in `AGENTS.md`.

It does not modify authored feature state contents such as `constitution.md`, `specs/active/`, or `specs/archived/`, but it can safely move the specs/archive directories via `--specs-dir` / `--archive-dir`.

## Why does SpecKeep keep `Given / When / Then` in English even in Russian docs?

Those markers are intentionally canonical. They are easier for agents to recognize consistently and easier for validation rules to enforce.

The surrounding document text can still be written in Russian.

## Does implementation always need to read the whole feature package?

No. Start from the task list — `do.md` for a card, `tasks.md` for a package — and load deeper artifacts only when the active task requires them.

Typical minimal read order:

- `do.md` or `tasks.md`
- `.speckeep/constitution.summary.md` when policy context is needed
- then the constitution file only if the summary is absent or insufficient
- then `spec.md`, `plan.md`, `data-model.md`, `contracts/`, or `research.md` only if needed

## Can `plan.md` exist without `spec.md`?

No. `plan.md` is opt-in inside the package lane and depends on an existing `spec.md`; a card never grows one. If the design work is real, escalate to `/spk-package` instead of bolting a plan onto a card.

## Why use stable acceptance IDs?

Identifiers such as `AC-001` make traceability cheaper and clearer across specs, tasks, inspect reports, and later verification work.

## What is `verify` for?

`/spk-audit evidence <slug>` is the optional confirmation after implementation: are the ACs actually evidenced, do the tasks hold up, is the diff safe to merge? With `workflow.verify: required` it becomes mandatory before archive; otherwise `speckeep check` plus `Proof:` is enough.

## How much context does SpecKeep add?

Less than the code you read. Typical numbers in v2.0:

- always-on guidance: `AGENTS.md` block ~1.3 KB EN / ~1.8 KB RU plus `constitution.summary.md` (~0.3–0.6 KB)
- on demand: `.speckeep/rules.md` ~4.8 KB EN / ~6.5 KB RU, one lane prompt `/spk-do` ~3.8 KB EN / ~5.9 KB RU
- a package lifecycle (spec → tasks → implement): ~15–20 KB EN / ~20–27 KB RU

That is roughly 1–1.5k tokens per session and 3–7k tokens per feature. The dominant cost is repository reading, not prompts, so the levers that matter are `REPOSITORY_MAP.md`, `Touches:`, `trace --files`, review scoped to `changes.json`, and `/spk-do` to resume. Run `speckeep context <slug>` to see what each artifact costs in a specific feature.
