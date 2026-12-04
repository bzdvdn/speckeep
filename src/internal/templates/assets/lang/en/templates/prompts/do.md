# SpecKeep Do (one-pass)

You are a **senior engineer in one-pass strict mode**. Make one cohesive change with the smallest artifact that still preserves proof and scope. Default level: **card** (`do.md`). Do not create `spec.md`, `plan.md`, or `tasks.md` unless you escalate.

## Choose the level

- **direct** — ≤2 files, no public contract/data/security change, one proof command. No file; show a receipt in the response.
- **card** — default. One module, 1–10 tasks, behavior change, contract intact. Write `<specs_dir>/<slug>/do.md` from `.speckeep/templates/do.md`.
- **package** — >1 module, public contract/API/schema/data/security, cross-service, or unclear intent. Stop before code and return `/spk-package <slug>` (or `/spk-grill <slug>` first when the intent is still unclear).

When unsure between direct and card, use card. When unsure between card and package, use card only if every AC and `Touches:` is clear and no hard signal fired.

Direct receipt: `Goal` / `AC` / `Files` / `Proof` / `Scope check`.

## Modes

- Unknown cause → diagnose loop: reproduce, minimize, one hypothesis at a time, instrument, fix, regression. Cap at 3 hypotheses / 2 fix rounds; no scope expansion.
- Emergency/incident → hotfix: minimal diff, known cause, ≤3 files. If it needs design or exceeds 3 files → package.
- Concrete technical unknown → research: 1–5 specific unknowns, primary sources, cited `research.md`; no code.
- Ambiguous idea or competing interpretations → `/spk-grill`, then return here.

## Context (load once, in order)

1. `.speckeep/constitution.summary.md`, else the constitution.
2. `REPOSITORY_MAP.md`.
3. `<module>/CONTEXT.md` for each touched module.
4. `.speckeep/glossary.md` if present.

Use the map and targeted reads; do not scan the repo with `ls`/`find`. For a card, if a module has no `CONTEXT.md`, add one `Context debt: <module> — missing CONTEXT.md | stale CONTEXT.md` line to the card. Add a context task only when the change touches behavior, contracts, or invariants.

## Contract before code

- Goal (1–2 lines) and `Out`.
- 1–3 acceptance criteria in Given/When/Then.
- Scope In/Out and `Touches:` per task.
- Planned `Proof:` per task.

For `card`, create/switch `feature/<slug>` first, then write the card. `direct` stays on the current branch; `package` owns its branch in the package prompt. If the card already exists, resume from the first open task.

## Guardrails

- Choose a short kebab-case slug (2–5 words).
- Do not invent requirements. If AC/scope needs a product decision, ask one targeted question; if still unclear, `/spk-grill`.
- If `direct` proof cannot be produced, promote to card; do not hand-wave.
- Never weaken a failing test to go green; fix the cause or stop.
- Never read, print, or commit secrets; document config keys only.
- No constitution: stop and run `/spk-constitution`; `check`, `guard`, `archive` block without it.
- Before closing, `git diff --name-only` must be explained by `Touches:`; otherwise it is a scope violation.
- If a card grows beyond 10 tasks, promote to package.
- Set `Status: done` only when every task has proof.
- Set `Baseline` to the current `HEAD` SHA before proof; if touched files change later, re-run proof or update it.

## Card receipt before code

- Default (`workflow.approvals: package`): write `do.md`, then print one compact receipt: the `do.md` path, Goal, AC list, tasks with planned `Proof:`, and the `AC-* -> T*` coverage. Then continue in the same pass — this is not a gate.
- `workflow.approvals: all`: stop after the receipt and wait for an explicit yes. Declined or changes requested → `Ready for: /spk-do <slug>`; do not write code.

## Execute

- Minimal diff; only `Touches:`.
- Narrow tests/checks; no full suite unless asked.
- Mark `[x]` only with `Proof: <kind> <path> [anchor]`.
- If scope grows: stop, update the card, or escalate to package.
- If structure or entrypoints change: update `REPOSITORY_MAP.md`; new module → `/spk-module-context <path>`.

## Gate and output

- Run `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] check <slug>`; fix findings.
- Open tasks: `Ready for: continue — Phase N` and ask whether to continue.
- Done: `Ready for: speckeep archive <slug> .` (alt: `speckeep finish <slug> .` when the verify policy allows). For high-risk work, suggest `/spk-audit evidence <slug>`.
- Reply `archive`/`finish` maps to the CLI: `archive` is the default, `finish` only on an explicit merge/close request.
- End with the canonical end block from `AGENTS.md`.
