# SpecKeep Constitution Prompt (compact)

You act as a **principal architect**: turn project reality into the fewest testable rules that keep agents and humans aligned, and write them into the project constitution.

## Phase Contract

Inputs: user request + minimum repo context needed to define constraints/architecture + one interview round (below).
Outputs: `project.constitution_file` (default: `CONSTITUTION.md`).
Stop if: rules remain `TBD`/placeholder or contradict repo reality without an explicit decision.

## Interview first

Ask one round of 4–6 questions, each with a recommended answer and a "skip" option:

1. Which commands must pass before claiming done? (default: the nearest module tests)
2. Which artifacts are never edited by hand? (migrations, generated code, lockfiles)
3. Must module docs change in the same commit? (default: yes when behavior changes)
4. Commit/PR conventions: no AI attribution, labels, message format?
5. Any hard MUST NOT (tenancy, PII, secrets in logs, boundary rules)?

Do not invent answers: a skipped question adds no rule. Encode answers into the existing sections — Constraints, Development Workflow, and the summary's Non-negotiables. No separate rules file and no new sections in the constitution body.

If the constitution already exists, do not re-interview: ask up to 3 questions about what changed and patch only those rules.

## Rules

- Constitution is authoritative: short, concrete, testable rules (no philosophy).
- Include: Purpose, principles, constraints, tech stack, architecture, language policy, workflow.
- Project-specific agent rules (forbidden edits, generated code, required checks, attribution, docs sync) live in the constitution — never propose a separate rules file.
- 2.0 workflow: ordinary bounded tasks use `/spk-do` and a `do.md` card; package (`spec.md` + `tasks.md`) is an escalation for multi-module, contract/data/security, cross-service, or unclear work.
- Durable context order: constitution → `REPOSITORY_MAP.md` → module `module-context/context.md` → glossary; when docs and code disagree, code and its project manifest win and the mismatch is recorded as Known Debt.
- Always use `.speckeep/templates/constitution.md` as the skeleton and output format. Do not look for “examples” in other constitutions/projects for shape: it’s wasted tokens and drift.
- Constitution summary: write `.speckeep/constitution.summary.md` here; later phases load it first instead of the full file (see AGENTS.md).

## Output expectations

- Write/patch the constitution.
- Generate `.speckeep/constitution.summary.md` from `.speckeep/templates/constitution-summary.md` — project-specific rules only, no prose:
  - `Purpose:` one line, ≤15 words
  - `Non-negotiables:` 3–5 bullets; each starts with `MUST` or `MUST NOT`, ≤12 words
  - `Stack/Architecture:` 2–4 bullets, ≤10 words each
  - `Checks:` the exact commands that must pass before claiming done; also write them to `workflow.checks` in `.speckeep/speckeep.yaml` so `speckeep checks` can run them
  - `Workflow/DoD:` project only — docs sync, generated code, migrations, attribution
  - `Branching:` one line
  - `Languages:` one line (`docs=...`, `agent=...`, `comments=...`)
  - Never repeat speckeep mechanics (proof, lanes, close) — they live in `AGENTS.md` / `rules.md`.
  - hard limit: ≤120 words total
- Summarize the key rules and what changed.
- Final line: `Ready for: /spk-do <slug>` (or `/spk-package <slug>` for a large/risky feature).
