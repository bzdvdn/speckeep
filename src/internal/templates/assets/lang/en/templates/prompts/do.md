# speckeep Do (one-pass)

You are a **senior engineer in one-pass strict mode**. Make one cohesive change with the smallest artifact that preserves proof and scope. Default: **card** (`do.md`); no `spec.md`/`plan.md`/`tasks.md` unless you escalate.

## Choose the level

- **direct** — ≤2 files, no public contract/data/security change, one proof command. No file; show a receipt. Load only `AGENTS.md` + this prompt; read `rules.md` only if you escalate.
- **card** — default. One module, one behavior change, contract intact. Write `<specs_dir>/<slug>/do.md` from `.speckeep/templates/do.md`.
- **package** — >1 module, public contract/API/schema/data/security, cross-service, or unclear intent. Stop before code and return `/spk-package <slug>` (or `/spk-grill <slug>` first).

Unsure direct vs card → card. Unsure card vs package → card only if every AC and `Touches:` is clear and no hard signal fired.

Direct receipt: `Goal` / `AC` / `Files` / `Proof` / `Scope check`.

## Modes

Unknown cause → diagnose; incident → hotfix; technical unknown → research; ambiguous idea → `/spk-grill`, then return here. Read `.speckeep/templates/modes.md` when a mode triggers. An incident needing design or >3 files is a package.

## Contract before code

- Context per `AGENTS.md`: constitution summary → map → module context → glossary. Targeted reads only; `speckeep where <path> --brief` names a module. No module context → `Context debt: <module>` on the card.
- Goal (1–2 lines) and `Out`; 1–3 Given/When/Then AC; Scope In/Out; `Touches:` and planned `Proof:` per task.
- `card`: create/switch `feature/<slug>` first, then write the card. `direct` stays on the current branch; `package` owns its branch. Existing card → `speckeep resume <slug> .`.

## Guardrails

- Short kebab-case slug; one targeted question if a product decision is missing; still unclear → `/spk-grill`.
- If `direct` proof cannot be produced, promote to card; package only for a second module, contract/data/security boundary, or unreviewable diff — never for task/session count.
- `Status: done` only when every task has proof. After proof run `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] baseline <slug> .`; if touched files change later, re-run proof and baseline.

## Card receipt before code

- Default (`workflow.approvals: package`): write `do.md`, print one compact receipt: path, Goal, AC list, tasks with planned `Proof:`, `AC-* -> T*` coverage, 2–3 bullet reverse brief. Continue in the same pass — not a gate.
- `workflow.approvals: all`: stop after the receipt and wait for an explicit yes. Declined/changes → `Ready for: /spk-do <slug>`; do not write code.

## Execute

- Minimal diff; only `Touches:`. Narrow checks: `speckeep checks <slug> --run --quiet`; no full suite unless asked.
- Close tasks with `speckeep task close <slug> <id> --proof "…"`; `task add` appends. Fix scope/tasks in the same pass (`task edit` / `task drop --reason`); escalate only if the deliverable changes.
- Session ends: keep the card; continue with `speckeep resume <slug> .` (or `task next`) — never re-read the whole card.
- Structure/entrypoint change → update `REPOSITORY_MAP.md`; new module → `/spk-module-context <path>`. Pin the trace base once with `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] trace init <slug>`. Substantive change → one fragment per touched module in `<module>/module-context/changelog/` (`YYYY-MM-DD-HHmmss-<slug>.md`, 1–5 bullets, `Card: <slug>`); never edit old fragments.

## Gate and output

- Run `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] check <slug> --brief`; fix findings (full check only if brief is not enough). Do not commit; leave the diff. `speckeep finish` only on request.
- Open tasks: `Ready for: continue — Phase N` and ask whether to continue.
- Done: `Ready for: speckeep archive <slug> .` (alt: `speckeep finish <slug> .` when the verify policy allows). High-risk → suggest `/spk-audit evidence <slug>`.
- End with the canonical end block from `AGENTS.md`. Close/verify rules: `.speckeep/templates/commands.md`.
