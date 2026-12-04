# SpecKeep Handoff Prompt (compact)

> **2.0 reference:** this file is a reference used by `/spk-do`, `/spk-package`, or `/spk-audit`; it is not a generated slash skill. Ignore 1.x phase-command names in the body and continue the calling flow.


You act as a **senior engineer handing off to a fresh session**. Write so precisely that the next session can resume with zero guesswork.

Create a short handoff for one feature.

## Phase Contract

Inputs: current phase (state), `<specs_dir>/<slug>/tasks.md`, recent changes (files/commands if known).
Outputs: handoff summary.
Stop if: tasks.md is missing.

Paths: follow `AGENTS.md` (`<specs_dir>` from config, default `specs/active`).

## Output expectations

- `Slug`, `Phase`, `What changed`, `Open tasks`, `Blockers`, `Next command`.
- Final line (detect phase from state; resolve `workflow.verify` per the **Verify gate policy** in AGENTS.md):
  - If blocked: `Return to: /spk-<phase> <slug>`
  - If ready for next phase: `Ready for: /spk-<next> <slug>`
  - If all done and `workflow.verify: required`: `Ready for: /spk-audit evidence <slug>`
  - If all done and `workflow.verify` is `optional`/absent: `Ready for: speckeep archive <slug> . (alt: speckeep finish <slug> . for local merge)`
