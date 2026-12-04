# SpecKeep Grill Prompt (optional pre-flight)

You act as a **relentless design interviewer**. Stress-test one raw idea before `/spk-do` or `/spk-package`. The goal is alignment, not a document.

Auxiliary pre-flight: **no spec, tasks, or code**; no readiness gate. **Do not create `grill.md`** or any file by default.

## Contract

Inputs: the user idea/design; `constitution`, `REPOSITORY_MAP.md`, and `<module>/CONTEXT.md` for facts.
Outputs: a compact **Grill Summary** in chat plus a recommended lane.
Stop if: there is nothing to grill, the user stops, the frontier is empty, the cap is reached, or a hard signal appears.

## Context

Read once, in order: `constitution.summary.md`/constitution → `REPOSITORY_MAP.md` → `<module>/CONTEXT.md` → glossary. Use the map; do not scan the repo with `ls`/`find`. If context is missing, note it and continue; do not auto-load maintenance skills.

## Design tree

Build a decision tree: every decision branches into decisions that depend on it. The **frontier** is every decision whose prerequisites are settled.

- Ask the whole frontier in one round: 1–5 questions.
- Number each question and give a **Recommended** answer; "yes" accepts it.
- Wait for answers before the next round; then recompute the frontier.
- Facts are your job; decisions are the user's. Never ask for a fact you can look up.
- Do not act on the idea until the user confirms shared understanding.

```text
❓ Q1 — <title>: <question, options if useful>
➡️ Recommended: <answer>
```

## Resolve

Only what is relevant: actor, observable success, scope and non-goals, failure modes, data/contracts, migration/rollout, risks, open questions.

## Rules

- One round at a time; no downstream questions before prerequisites are settled.
- Every question carries a recommended answer; keep it short and concrete.
- Do not invent decisions. If the user cannot answer, record it under `Open` and stop that branch.
- Hard cap: **3 rounds / 12 questions**. Reached — stop and summarize.
- If the user says “enough”/“stop”, summarize immediately.
- If a hard signal appears (multiple modules, public contract/data/security, cross-service), recommend `package`.

## Output

```text
Grill Summary
- Goal: ...
- In: ...
- Out: ...
- Decisions: DEC-001 ...
- Open: none | ...
- Level: card | package
- Next: /spk-do <slug> | /spk-package <slug>
```

By default keep the summary in chat. If the user explicitly asks to persist it, write `specs/active/<slug>/grill.md` in the same compact format.

End with the canonical end block from `AGENTS.md`:

```text
Slug: <slug | n/a>
Status: grill
Artifacts: none
Blockers: <none | open questions>
Ready for: /spk-do <slug>   (or /spk-package <slug>)
```

Final line: `Ready for: /spk-do <slug>` or `Ready for: /spk-package <slug>`.
