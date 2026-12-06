# Proof-driven development

speckeep 2.0 follows **proof-driven development (PDD)**: the task says what to do, and deterministic proof says it is done.

## Five rules

1. One task — one card (`do.md`): goal, acceptance criteria, scope, tasks, proof. No separate spec ceremony.
2. No `[x]` without `Proof: <kind> <path> [anchor]`.
3. The card is the default; `package` is an escalation for several modules, contracts/data/security, cross-service work, or unclear intent.
4. Gates are deterministic: `speckeep check`, `guard`, and `archive` — not "ask the agent to double-check".
5. Always-on guidance stays small (~1.3 KB); rules, prompts, and the command reference load only when needed.

## How it differs

| | Spec-driven | Task-driven | Proof-driven (speckeep 2.0) |
|---|---|---|---|
| Unit of truth | spec artifact | task file | card (`do.md`) |
| Where acceptance lives | spec | task | card |
| "Done" means | review + tests | review + `make check` | `Proof:` + `check` / `archive` |
| Escalation | plan/design track | epic | `package` |
| Agent surface | prompts and rules | roles (personas) | 9 skills + audit modes |
| Always-on guidance | 2–6 KB | ~4 KB | ~1.3 KB |

## What PDD borrows

- **Task as spec** — the card carries the goal, acceptance criteria, and scope; there is no second document to keep in sync.
- **Definition of Ready** — `check` blocks a completed close when the card has no scope or no `Out:` line; more than ~8 touched paths is a warning.
- **Reverse brief** — before code the agent prints the card receipt and a 2–3 bullet plan of how it will do the work.
- **Decomposition triggers** — split only for an independent deliverable/contract, different owners, risk isolation, or an unreviewable diff. Task, path, and session counts are not triggers: a card or package may take several passes.
- **Retrospective** — a finding that repeats across audits should become a deterministic check or one line in `.speckeep/rules.md`.

## What PDD deliberately leaves out

- **Personas and roles** — one `audit` skill with modes (`intent`, `evidence`, `diff`, `loop`, `scope`, `challenge`) covers review. For independence, run it in a fresh session or subagent.
- **Priority scales and MoSCoW** — a card is small by design; priority belongs in the tracker, not in the card.
- **A separate epic layer** — `package` plus `specs/archived/` is enough for history.

## Where the rules live

- `AGENTS.md` managed block — the navigator and non-negotiables (~1.3 KB).
- `.speckeep/rules.md` — the full cross-phase rules, loaded on demand.
- `.speckeep/templates/prompts/` — one self-contained prompt per lane.
- The CLI — `check`, `guard`, and `archive` are the enforcement; a skill never replaces their verdict.

## Measuring the footprint

`speckeep context --project .` prints the always-on block, `constitution.summary.md`, `rules.md`, `commands.md`, and every prompt in bytes and rough tokens. Use it to compare before and after a change.
