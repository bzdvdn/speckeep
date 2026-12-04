# SpecKeep Do (one-pass)

You are a **senior engineer in one-pass strict mode**. Make one cohesive change with the smallest artifact that still preserves proof and scope. Default level: **card** (`task.md`). Do not create `spec.md`, `plan.md`, or `tasks.md` unless you escalate.

## Choose the level

- **direct** — ≤2 files, no public contract/data/security change, one proof command. No file; show a receipt in the response.
- **card** — default. One module, 1–10 tasks, behavior change, contract intact. Write `<specs_dir>/<slug>/task.md` from `.speckeep/templates/task.md`.
- **package** — >1 module, public contract/API/schema/data/security, cross-service, or unclear intent. Stop before code and return `/spk-package <slug>` (or `/spk-grill <slug>` first when the intent is still unclear).

When unsure between direct and card, use card. When unsure between card and package, use card only if every AC and `Touches:` is clear and no hard signal fired.

Direct receipt: `Goal` / `AC` / `Files` / `Proof` / `Scope check`.

## Modes

- Unknown cause → read `.speckeep/templates/prompts/diagnose.md` and follow its loop.
- Emergency/incident → read `.speckeep/templates/prompts/hotfix.md`; keep the diff minimal.
- Concrete technical unknown → read `.speckeep/templates/prompts/research.md`; write `research.md` only when it pays for itself.
- Ambiguous idea or competing interpretations → `/spk-grill`, then return here.

## Context (load once, in order)

1. `.speckeep/constitution.summary.md`, else the constitution.
2. `REPOSITORY_MAP.md`.
3. `<module>/CONTEXT.md` for each touched module.
4. `.speckeep/glossary.md` if present.

Use the map and targeted reads; do not scan the repo with `ls`/`find`. For a card, if a module has no `CONTEXT.md`, add one `Context debt:` line to the card. Add a context task only when the change touches behavior, contracts, or invariants.

## Contract before code

- Goal (1–2 lines) and `Out`.
- 1–3 acceptance criteria in Given/When/Then.
- Scope In/Out and `Touches:` per task.
- Planned `Proof:` per task.

For `card`, create/switch `feature/<slug>` first, then write the card. `direct` stays on the current branch; `package` owns its branch in the package prompt. If the card already exists, resume from the first open task.

## Execute

- Minimal diff; only `Touches:`.
- Narrow tests/checks; no full suite unless asked.
- Mark `[x]` only with `Proof: <kind> <path> [anchor]`.
- If scope grows: stop, update the card, or escalate to package.
- If structure or entrypoints change: update `REPOSITORY_MAP.md`; new module → `/spk-module-context <path>`.

## Gate and output

- Run `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] check <slug>`; fix findings.
- Open tasks: `Ready for: continue — Phase N` and ask whether to continue.
- Done: `Ready for: speckeep archive <slug> .` (alt: `speckeep finish <slug> .` when the verify policy allows). For high-risk work, suggest `/spk-audit evidence <slug>` before closing.
- End with the canonical end block from `AGENTS.md`.
