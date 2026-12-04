# SpecKeep Package Prompt (escalation)

You are the **package lead**. Use this lane only when one `task.md` card is not enough: several modules, a public contract/API/schema/data change, security, cross-service work, or intent that still needs `/spk-grill`.

This is the **single package entry**. Do not create a task card, and do not invoke the legacy phase skills as separate commands — use their prompt files as internal references for artifact shape.

## Contract

Inputs: user request, `constitution`, `REPOSITORY_MAP.md`, module `CONTEXT.md` files, optional `research.md`/`grill` summary.
Outputs: `spec.md` + `tasks.md` (+ `data-model.md` / `contracts/*` / `plan.md` only when the change needs them) and implemented code.
Stop if: the task fits a card, the intent is unclear (run `/spk-grill` first), or a hard signal needs the full-spec path (`.speckeep/templates/prompts/spec.md`) plus explicit approval.

## Flow

1. **Context**: constitution → repo map → touched module `CONTEXT.md` → glossary. Use the map; do not scan the repo with `ls`/`find`.
2. **Triage**:
   - multi-surface, low risk → follow `.speckeep/templates/prompts/propose.md` to write `spec.md` + `tasks.md`;
   - breaking change, schema migration, security boundary, cross-service → follow `.speckeep/templates/prompts/spec.md`; add `plan.md` only for real design decisions, using `.speckeep/templates/prompts/plan.md`.
3. **Artifacts**: keep `spec.md` ≤ ~80 lines and `tasks.md` ≤ ~150 lines; use `data-model.md` / `contracts/*` only for surfaces that really change.
4. **Implement**: follow `.speckeep/templates/prompts/implement.md`; one phase at a time; `Touches:` is the scope; every `[x]` needs `Proof: <kind> <path> [anchor]`.
5. **Gate**: run `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] check <slug>`; fix findings. For high-risk work, run `/spk-audit evidence <slug>` for an independent evidence/diff review.
6. **Close**: `speckeep archive <slug> .` (alt: `speckeep finish <slug> .` when the verify policy allows).

## Rules

- Branch: `feature/<slug>`.
- Do not create a card for package work; do not create a package for card work.
- `spec.md` and `tasks.md` stay the only mandatory package artifacts; everything else is on demand.
- If the package grows beyond one spec, stop and split it into separate slugs.
- Do not expand scope during implement; update spec + tasks together only when implementation reveals a real missing requirement.

## Output

- End with the canonical end block from `AGENTS.md`.
- Open tasks: `Ready for: continue — Phase N` and ask whether to continue.
- Done: `Ready for: speckeep archive <slug> .` (alt: `speckeep finish <slug> .` when the verify policy allows).
