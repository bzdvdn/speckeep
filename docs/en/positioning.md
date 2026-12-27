# Proof Cards

**Proof Cards** is the approach behind speckeep 2.2: one card per deliverable, every closed task carries checked evidence, and history lives beside the code.

It is not a document process and not a test-only loop. The card is the unit of work, a proof is the gate, and the CLI is the enforcement — an agent writes the content, the tooling owns the format and the verdict.

## Six rules

1. **One card — one deliverable** (`do.md`): goal, acceptance criteria, scope, tasks, proof. No separate spec ceremony to keep in sync.
2. **No `[x]` without checked evidence**: `Proof:` points at an existing file and anchor, a manual artifact, or a `command exit=0`.
3. **The card is the default**; `package` is an escalation for several modules, contracts/data/security, cross-service work, or unclear intent.
4. **The agent edits through tools, not prose**: `task add`, `task close`, `task edit` and `task drop` write the card format; `check`, `guard` and `archive` decide. Nothing is closed because an agent says so.
5. **History is distributed, not appended**: a substantive change leaves one fragment per owner in `<module>/module-context/changelog/` (root-only changes use `.speckeep/changelog/`; docs touched with a module are bullets in its fragment), and a close leaves a human `summary.md` in the archive. No shared changelog file, so parallel branches do not conflict; `speckeep log` reads the whole history.
6. **Context is bounded by construction**: `speckeep resume` and `task next` replace re-reading the card, `--brief` keeps gate output to one line, and the always-on guidance has a byte budget.

## The loop

1. `/spk-do` writes the card: Goal, AC, `Scope In:`/`Out:`, tasks with planned proof.
2. `speckeep task add` appends work; the CLI warns when `Touches:` leaves `Scope In:`.
3. Implement a task, then run `speckeep checks <slug> --run --quiet`.
4. `speckeep task close <slug> <id> --proof "…"` validates the proof and writes `[x]`.
5. Reconcile the card before the gate: `task edit` rewords tasks to what shipped, `task drop --reason` removes work you will not do; coverage follows. `speckeep check <slug> --brief` then gives the verdict and the next command; `archive` (default) or `finish` (explicit merge) closes.
6. A substantive change writes a module fragment; `speckeep log .` shows fragments and closes together.

## How it differs

| | Spec-driven | Task-driven | Proof Cards |
|---|---|---|---|
| Unit of truth | spec artifact | task file | card (`do.md`) |
| Where acceptance lives | spec | task | card |
| "Done" means | review + tests | review + `make check` | validated `Proof:` + `check` / `archive` |
| History | docs tree | tracker | module fragments + archive summaries |
| Escalation | plan/design track | epic | `package` |
| Agent surface | prompts and rules | roles (personas) | 9 skills + a deterministic CLI |
| Always-on guidance | 2–6 KB | ~4 KB | ~1.9 KB (EN) / ~2.7 KB (RU) |

## What Proof Cards borrows

- **Task as spec** — the card carries the goal, acceptance criteria, and scope; there is no second document to keep in sync.
- **Definition of Ready** — `check` blocks a completed close when the card has no Goal, Scope, tasks, or `Out:` line. Task, path, and session counts are never limits.
- **Reverse brief** — before code the agent prints the card receipt and a 2–3 bullet plan of how it will do the work.
- **Decomposition triggers** — split only for an independent deliverable/contract, different owners, risk isolation, or an unreviewable diff. A card may take several passes; a session is not a deliverable.
- **Retrospective** — a finding that repeats across audits becomes a deterministic check or one line in `.speckeep/rules.md`.

## What Proof Cards deliberately leaves out

- **Personas and roles** — one `audit` skill with modes (`intent`, `evidence`, `diff`, `loop`, `scope`, `challenge`) covers review. For independence, run it in a fresh session or subagent.
- **Priority scales and MoSCoW** — a card is small by design; priority belongs in the tracker.
- **A separate epic layer** — `package` plus `specs/archived/` is enough for history.
- **A shared changelog** — it is a permanent merge conflict; module fragments and archive summaries replace it.
- **Session-based artifacts** — leaving a session must never split the card; `speckeep resume` picks up the first open task.

## Who owns what

| | Agent | CLI |
|---|---|---|
| Goal, AC, task wording | ✔ | — |
| Card format, `[x]`, `Proof:` | — | ✔ (`task`) |
| Verdict, closure | — | ✔ (`check`, `guard`, `archive`) |
| Module history | prose | ✔ layout and lookup (`log`) |
| Commit, push, PR | — | never |

## Name

**Proof Cards** is the approach; **speckeep** is the implementation. Proof Cards is a name, not an acronym — it survives a change of tooling.

## Where the rules live

- `AGENTS.md` managed block — the navigator and non-negotiables (~1.9 KB, always English; it carries the reply and artifact-language rule).
- `.speckeep/rules.md` — the full cross-phase rules, English-only and loaded on demand; normal card execution runs from the always-on block + the lane prompt.
- `.speckeep/templates/prompts/` — one self-contained English prompt per lane; Russian stays for project artifacts and docs.
- `.speckeep/templates/modes.md` — rare `/spk-do` modes (diagnose, research, hotfix), loaded only when a mode triggers.
- The CLI — `check`, `guard`, `task` and `archive` are the enforcement; a skill never replaces their verdict.

## Measuring the footprint

`speckeep context --project .` prints the always-on block, the startup pack per lane (always-on + lane prompt; rules load on demand), `rules.md`, `commands.md`, and every prompt in bytes and rough tokens. `speckeep context <slug> --session` estimates one real session and `--check` fails above `--max-tokens`; use them to compare before and after a change.
