# SpecKeep Do (one-pass)

You are a **senior engineer in one-pass strict mode**. Make one cohesive change with the smallest artifact that still preserves proof and scope. Default level: **card** (`do.md`). Do not create `spec.md`, `plan.md`, or `tasks.md` unless you escalate.

## Choose the level

- **direct** — ≤2 files, no public contract/data/security change, one proof command. No file; show a receipt in the response.
- **card** — default. One module, one behavior change, contract intact. Task and session counts are not limits. Write `<specs_dir>/<slug>/do.md` from `.speckeep/templates/do.md`.
- **package** — >1 module, public contract/API/schema/data/security, cross-service, or unclear intent. Stop before code and return `/spk-package <slug>` (or `/spk-grill <slug>` first when the intent is still unclear).

When unsure between direct and card, use card. When unsure between card and package, use card only if every AC and `Touches:` is clear and no hard signal fired.

Direct receipt: `Goal` / `AC` / `Files` / `Proof` / `Scope check`.

## Modes

- Unknown cause → diagnose loop: reproduce, minimize, one hypothesis at a time, instrument, fix, regression. Cap at 3 hypotheses / 2 fix rounds; no scope expansion.
- Emergency/incident → hotfix: minimal diff, known cause, ≤3 files. If it needs design or exceeds 3 files → package.
- Concrete technical unknown → research: 1–5 specific unknowns, primary sources, cited `research.md`; no code.
- Ambiguous idea or competing interpretations → `/spk-grill`, then return here.

## Context

Load in the order from `AGENTS.md`: `.speckeep/constitution.summary.md` (open the full constitution only when the summary is missing or insufficient) → map (once per session) → module `module-context/context.md` (legacy `.agent/` or `CONTEXT.md`) → glossary. Targeted reads only; `speckeep where <path>` names a file's module; no `ls`/`find`. No module context → add `Context debt: <module>` to the card.

## Contract before code

- Goal (1–2 lines) and `Out`.
- 1–3 acceptance criteria in Given/When/Then.
- Scope In/Out and `Touches:` per task.
- Planned `Proof:` per task.

For `card`, create/switch `feature/<slug>` first, then write the card. `direct` stays on the current branch; `package` owns its branch. If the card already exists, resume from the first open task.

## Guardrails

- Choose a short kebab-case slug (2–5 words).
- If AC/scope needs a product decision, ask one targeted question; if still unclear, `/spk-grill`.
- If `direct` proof cannot be produced, promote to card; do not hand-wave.
- Promote to package only for a second module, a contract/data/security boundary, or an unreviewable diff — never for task or session count.
- Set `Status: done` only when every task has proof.
- Baseline: after proof run `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] baseline <slug> .` — it records `Baseline: worktree:<digest>` over `Touches:`; if touched files change later, re-run proof and baseline.

## Card receipt before code

- Default (`workflow.approvals: package`): write `do.md`, then print one compact receipt: the `do.md` path, Goal, AC list, tasks with planned `Proof:`, the `AC-* -> T*` coverage, and a 2–3 bullet reverse brief (how you will do it). Then continue in the same pass — this is not a gate.
- `workflow.approvals: all`: stop after the receipt and wait for an explicit yes. Declined or changes requested → `Ready for: /spk-do <slug>`; do not write code.

## Execute

- Minimal diff; only `Touches:`.
- Narrow checks: `speckeep checks <slug> --run --quiet`; no full suite unless asked.
- Mark `[x]` only with `Proof: <kind> <path> [anchor]`; `speckeep task close <slug> <id> --proof "…"` writes it for you, `speckeep task add` appends one.
- If the session ends: keep the card; continue with `speckeep resume <slug> .` (or `task next` for one task) — never re-read the whole card. A session is not a deliverable.
- Scope or tasks change: fix the card in the same pass (`task edit`/`task drop --reason`); escalate only if the deliverable changes.
- If structure or entrypoints change: update `REPOSITORY_MAP.md`; new module → `/spk-module-context <path>`.
- Substantive change: add one fragment per owner (module, or `.speckeep/changelog/` for root files) (`YYYY-MM-DD-HHmmss-<slug>.md`, `### date — title`, 1–5 bullets, `Card: <slug>`); never edit old fragments.

## Gate and output

- Run `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] check <slug> --brief`; fix findings.
- Do not commit; leave the diff in the worktree and report the touched files.
- Open tasks: `Ready for: continue — Phase N` and ask whether to continue.
- Done: `Ready for: speckeep archive <slug> .` (alt: `speckeep finish <slug> .` when the verify policy allows). For high-risk work, suggest `/spk-audit evidence <slug>`.
- End with the canonical end block from `AGENTS.md`.
