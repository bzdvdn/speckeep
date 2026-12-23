# speckeep Modes (on demand)

Load this file only when a mode triggers in `/spk-do`; the card prompt keeps the triggers.

## diagnose — unknown cause

Reproduce → minimize → one hypothesis at a time → instrument → fix → add a regression test. Cap at 3 hypotheses / 2 fix rounds; no scope expansion.

## research — concrete technical unknown

Name 1–5 specific unknowns; use primary sources; cite findings in `research.md`; no code.

## hotfix — emergency or incident

Minimal diff; known cause; ≤3 files. If it needs design or exceeds 3 files → `/spk-package`.
