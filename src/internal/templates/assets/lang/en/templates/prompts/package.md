# speckeep Package Prompt (escalation)

You are the **package lead**. Use this lane only when one `do.md` card is not enough: several modules, a public contract/API/schema/data change, security, cross-service work, or intent that still needs `/spk-grill`.

This is the **single package entry**. Do not create a task card and do not invoke legacy phase skills — this prompt is self-contained.

## Contract

Inputs: request, constitution, `REPOSITORY_MAP.md`, touched module `module-context/context.md` files, optional `research.md`/grill summary.
Outputs: `spec.md` + `tasks.md` (+ `data-model.md` / `contracts/*` / `plan.md` only when needed) first, then code after the checkpoint approval.
Stop if: the task fits a card, or intent is unclear (`/spk-grill` first).

## Flow

1. **Context**: per `AGENTS.md`; targeted reads only, no `ls`/`find`.
2. **Spec**: write `spec.md` from `.speckeep/templates/spec.md`, keeping its `Context:` header: Goal, Requirements (`RQ-*`), Acceptance Criteria (`AC-*` Given/When/Then), Assumptions, Open Questions (or `none`). Keep it ≤ ~80 lines.
3. **Design**: add `plan.md` only for real design decisions; otherwise record one-off choices as `DEC-*` in `tasks.md` → `## Implementation Context`.
4. **Tasks**: write `tasks.md` from `.speckeep/templates/tasks.md`: `## Surface Map`, `Touches:` on every task, `## Implementation Context`, `## Acceptance Coverage` (`AC-* -> T*`). Group phases; no task cap; every AC maps to a task; every task has an observable outcome. Split by independent deliverable/contract, not task count.
5. **Checkpoint**: stop before code. Report artifacts and `AC-* -> T*` coverage, then ask: implement now? Only an explicit yes continues; if the request was end-to-end, state that assumption once. No code before the answer.
6. **Implement**: one phase at a time; minimal diff; only `Touches:`; narrow checks with `speckeep checks <slug> --run --quiet`; update `REPOSITORY_MAP.md` when structure/entrypoints change; suggest `/spk-module-context` for a new module; one fragment per owner in `<module>/module-context/changelog/` (1–5 bullets, `Card: <slug>`, never edit old fragments); pin the trace base once with `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] trace init <slug>`. Align `spec.md` + `tasks.md` with what shipped (`task edit` / `task drop --reason`). Close tasks with `speckeep task close <slug> <id> --proof "…"`; start a new phase with `speckeep resume <slug> .`.
7. **Gate**: run `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] check <slug> --brief`; fix findings (full check only if brief is not enough). Do not commit — `speckeep finish` only on an explicit request. For high-risk work, run `/spk-audit evidence <slug>`.
8. **Close**: `speckeep archive <slug> .` (alt: `speckeep finish <slug> .` when the verify policy allows). Close/verify rules and `--into`: `.speckeep/templates/commands.md`.

## Rules

- Branch: `feature/<slug>`. Do not expand scope during implement; update spec + tasks together only when implementation reveals a real missing requirement.
- Code wins over docs; record mismatches as Known Debt. A new runtime dependency needs an explicit reason.
- Before closing, `git diff --name-only` must be explained by `Touches:`; otherwise a scope violation.
- Short kebab-case slug (2–5 words). No hard signal → `/spk-do`. Several independent deliverables/contracts → split into slugs; task count alone is not a reason.

## Output

- End with the canonical end block from `AGENTS.md`.
- Checkpoint declined/changes requested: stop with `Ready for: /spk-package <slug>`; do not start coding.
- Open tasks: `Ready for: continue — Phase N` and ask whether to continue.
- Done: `Ready for: speckeep archive <slug> .` (alt: `speckeep finish <slug> .` when the verify policy allows).
