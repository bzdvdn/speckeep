# SpecKeep Package Prompt (escalation)

You are the **package lead**. Use this lane only when one `do.md` card is not enough: several modules, a public contract/API/schema/data change, security, cross-service work, or intent that still needs `/spk-grill`.

This is the **single package entry**. Do not create a task card and do not invoke legacy phase skills — this prompt is self-contained.

## Contract

Inputs: user request, `constitution`, `REPOSITORY_MAP.md`, touched module `module-context/context.md` files, optional `research.md`/grill summary.
Outputs: `spec.md` + `tasks.md` (+ `data-model.md` / `contracts/*` / `plan.md` only when the change needs them) first, then implemented code after the checkpoint approval.
Stop if: the task fits a card, or the intent is unclear (`/spk-grill` first).

## Flow

1. **Context**: load in the order from `AGENTS.md`; targeted reads only, no `ls`/`find`.
2. **Spec**: write `spec.md` from `.speckeep/templates/spec.md`, keeping its `Context:` header: Goal, Requirements (`RQ-*`), Acceptance Criteria (`AC-*` Given/When/Then), Assumptions, Open Questions (or `none`). Keep it ≤ ~80 lines.
3. **Design**: add `plan.md` only for real design decisions (multiple realistic options, migration/rollout, cross-boundary impact). Otherwise record one-off choices as `DEC-*` in `tasks.md` → `## Implementation Context`.
4. **Tasks**: write `tasks.md` from `.speckeep/templates/tasks.md`: `## Surface Map`, `Touches:` on every task, `## Implementation Context`, `## Acceptance Coverage` (`AC-* -> T*`). Group tasks into phases; use as many tasks as the deliverable needs (no cap). Every AC maps to at least one task; every task has an observable outcome. Split a package by independent deliverable/contract, not by task count.
5. **Checkpoint**: stop before code. Report the artifacts (`spec.md`, `tasks.md`, optional `plan.md`/`data-model.md`/`contracts/`) and the `AC-* -> T*` coverage, then ask: implement now? Only an explicit yes continues; if the request was end-to-end, state that assumption once. No code before the answer.
6. **Implement**: one phase at a time; minimal diff; only `Touches:`; narrow tests/checks; update `REPOSITORY_MAP.md` when structure/entrypoints change; suggest `/spk-module-context` for a new module; add one `module-context/changelog/` fragment per owner for a substantive change. At the checkpoint and before close, align `spec.md` + `tasks.md` with what shipped (`task edit`/`task drop --reason`). Every `[x]` needs `Proof: <kind> <path> [anchor]`; write it with `speckeep task close <slug> <id> --proof "…"` (`task add` appends), and start each new phase with `speckeep resume <slug> .`.
7. **Gate**: run `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] check <slug>`; fix findings. Do not commit — `speckeep finish` only on an explicit request. For high-risk work, run `/spk-audit evidence <slug>` for an independent evidence/diff review.
8. **Close**: `speckeep archive <slug> .` (alt: `speckeep finish <slug> .` when the verify policy allows).

## Artifact essentials

- `spec.md` / `tasks.md` — exactly the shape from Flow steps 2 and 4.
- `plan.md`, `data-model.md`, `contracts/*` — only when Flow steps 2–4 call for them.
- Keep `spec.md` ≤ ~80 lines. The number of tasks is not capped. Split only for an independent deliverable/contract.

## Rules

- Branch: `feature/<slug>`.
- Do not expand scope during implement; update spec + tasks together only when implementation reveals a real missing requirement.
- When code and docs disagree, code and its project manifest win; record the mismatch as Known Debt.
- A new runtime dependency needs an explicit reason; do not add one silently.
- Before closing, `git diff --name-only` must be explained by `Touches:`; otherwise it is a scope violation.

## Guardrails

- Choose a short kebab-case slug (2–5 words).
- No hard signal (see the intro) → use `/spk-do`.
- If the package covers several independent deliverables/contracts, split it into slugs. Task count alone is not a reason to split.

## Output

- End with the canonical end block from `AGENTS.md`.
- Checkpoint declined or changes requested: stop with `Ready for: /spk-package <slug>`; do not start coding.
- Open tasks: `Ready for: continue — Phase N` and ask whether to continue.
- Done: `Ready for: speckeep archive <slug> .` (alt: `speckeep finish <slug> .` when the verify policy allows).
