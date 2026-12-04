# SpecKeep Command Reference

Load this file only when the current phase did not name the command you need. Phase prompts live in `.speckeep/templates/prompts/`; each `/spk-<phase>` skill is self-contained.

Default for a task: `/spk-do` — one `task.md`, one pass, proof and gate. `/spk-package` is the package lane for multi-surface/risky work (spec + tasks + implement); `/spk-spec` remains the internal full-spec reference for several features, a breaking change or schema migration, cross-service work. `plan.md` is opt-in.

`Ready for` may include an `(alt: ...)` parenthetical; the first command is the primary/safe default.

## Phases (readiness-gated)

- `/spk-do` — default: one task → `task.md` (Goal/AC/tasks/proof), no spec/plan/tasks; package only on a hard signal
- `/spk-package` — package lane: multi-surface/risky → spec + tasks + implement; optional `/spk-audit`
- `/spk-constitution` — create/update the project constitution

Run `./.speckeep/scripts/check-ready[SCRIPT_EXT] <phase> <slug>` before a gated phase. Auxiliary commands have no readiness gate.

## Audit (optional, no readiness gate)

- `/spk-audit` — one independent audit: `intent`, `evidence`, `diff`, `loop`, `scope`, `challenge`. This is the only audit skill; `inspect`/`verify`/`converge`/`challenge`/`scope` are prompt references, not generated commands.

## Package internals (prompt references, not generated skills)

- `prompts/propose.md`, `spec.md`, `plan.md`, `tasks.md`, `implement.md` are used by `/spk-package` as internal references. Call `/spk-package`, not these names.

## Auxiliary skills (no readiness gate)

- `/spk-repo-map` — update `REPOSITORY_MAP.md` (triggers: see `.speckeep/templates/prompts/repo-map.md`)
- `/spk-module-context <path>` — write/refresh `<path>/CONTEXT.md`
- `/spk-glossary` — create/update `.speckeep/glossary.md`
- `/spk-grill` — optional pre-flight: resolve the design tree and recommend `do` or `package`

`research`, `diagnose`, and `hotfix` are `/spk-do` modes (their prompt files stay as references). `handoff`, `resume`, `recap`, and `rollback` are prompt/CLI references, not generated slash skills.

## Close (CLI-only)

- `speckeep archive <slug> .` — default: archive artifacts only (PR/manual merge, deferred/abandoned). Completed archives require closed tasks, `Proof:` on every `[x]` task, and `verify: pass` when `workflow.verify: required`; non-completed statuses may park incomplete work. Legacy completed features without `Proof:` must add evidence or be archived with a non-completed status and a reason.
- `speckeep finish <slug> .` — local close: archive + commit the snapshot + merge `--no-ff` into the base branch + delete the local feature branch. Use only when the user explicitly asks to merge/close. If the user names a target branch, pass `--into <branch>` (e.g. `--into dev`); it must exist locally. Never pushes or deletes remote branches.
