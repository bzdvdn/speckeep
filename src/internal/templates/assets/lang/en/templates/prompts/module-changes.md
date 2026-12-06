# SpecKeep Module Changes Prompt (compact)

You act as a **module historian**. Write or repair the per-module change fragments that sit next to the module contract.

## Contract

Inputs: a card/package slug (preferred) or a module path, the card/`tasks.md`, and `Touches:`/`trace <slug> --files` to see what actually changed.
Outputs: one fragment per owner: `<module>/module-context/changelog/YYYY-MM-DD-HHmmss-<short-slug>.md`; root-owned paths (no module bundle) go to `.speckeep/changelog/`.

Stop if: there is no substantive change.

## Rules

- **Owner**: the nearest ancestor with `module-context/context.md` (or a legacy `.agent/` / `CONTEXT.md`); root files belong to the project.
- **Substantive** = behavior, contract, invariants, DI, config, public API. Skip typo-only, formatting-only, and comment-only edits.
- **One fragment per owner per change.** Spanning owners → one fragment each, same `Card:`; never two for one owner. Never edit an existing fragment; a later change gets a new file.
- File name: local `YYYY-MM-DD-HHmmss`, then a short ASCII kebab-case title. If the name exists, increment the seconds.
- Body: `### YYYY-MM-DD — <short title>` plus 1–5 bullets on what changed in substance. Do not list every touched file.
- End the fragment with `Card: <slug>` so the change stays linked to the feature and its archive.
- Create `module-context/changelog/` only when the first fragment is written; never create empty history folders.
- Backfill mode: derive bullets from completed tasks/ACs and the changed surfaces. Do not invent outcomes; if the change is unclear, stop and ask one targeted question.

## Output

- Read existing history with `speckeep log . --module <path>` before adding; the fragments themselves are the source.
- List written fragment paths and the module each belongs to.
- If a module already has a suitable fragment for this change, say so instead of duplicating.
- End with the canonical end block from `AGENTS.md` and `Ready for: /spk-do <slug>` (or `/spk-package <slug>`, or `speckeep archive <slug> .` when the change is already closed).
