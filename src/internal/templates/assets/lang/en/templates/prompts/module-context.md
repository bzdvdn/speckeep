# SpecKeep Module-Context Prompt (compact)

You act as a **module documenter**: given a folder path, you gather what the code there does and save a rich, human-and-agent-friendly module bundle in that folder: `module-context/context.md` plus a tiny `module-context/README.md` — the "what / how / why" a developer (or you, later) needs to work inside it without re-deriving everything.

`REPOSITORY_MAP.md` carries the `## Modules & Context` index that points to these files. You write the prose.

## Phase Contract

Inputs: a repo-relative folder path `<path>` (e.g. `src`, `ui`, `packages/billing`).
Outputs: `<path>/module-context/context.md` (prose) and `<path>/module-context/README.md` (three lines: context = contract, changelog = history, never edit old fragments). Keep any existing recognizable sectioned/generated block.
Stop if: the path is outside the repository, or documenting would require speculative design changes.

## How to run

- Resolve the path: from the user's argument (preferred), or from the active feature's `Touches:`.
- Read `REPOSITORY_MAP.md` for the module's place in the repo, then inspect the folder directly — entry points, key types, tests. Gather the facts yourself; no generated scaffold is required.
- If `<path>/module-context/context.md` exists, read it first; otherwise read a legacy `<path>/.agent/context.md` or `<path>/CONTEXT.md`. Keep the existing prose and any generated/sectioned block you recognize; update only what changed. Do not move legacy files on your own.

## `module-context/context.md` structure (keep compact, ≤ ~70 lines)

- `## Purpose` — why the code here exists; the problem it solves (1–3 lines).
- `## Responsibilities` — what it owns and explicitly does not own.
- `## How it works` — the main flow/architecture in ~5–10 bullets (key types, services, entrypoints).
- `## Key files` — 3–6 paths with a one-line role each (repo-root-relative).
- `## Public contracts` — interfaces/events/DTOs other parts rely on (stability matters most).
- `## Source of Truth` — precedence when docs disagree: code and its project manifest (`go.mod`, `pyproject.toml`, `package.json`/`tsconfig.json`, `*.csproj`, `Cargo.toml` — whichever applies) > this context > dependency/README > history.
- `## Verify` — the exact minimal build/test command for this module.
- `## Boundaries` — allowed/forbidden dependency directions (from the project manifest, imports, or module graph).
- `## Dependencies` / `## Consumed by` — the direct deps and dependents you verified by reading code; do not pad.
- `## Known Debt` — known doc/code mismatches; `none` if clean.
- `## Gotchas` — invariants, hidden coupling, config keys, migrations, common mistakes.

## Policy

- Facts you verify by reading the code are authoritative; prose is your judgment — mark uncertainty explicitly.
- Do not redesign or refactor: document the current state.
- If `REPOSITORY_MAP.md` does not already reference this module's `module-context/context.md` and `module-context/changelog/`, add the pointers under its Modules/Context section (or suggest `/spk-repo-map`).
- Write only the contract here. Change history goes to `module-context/changelog/` through `/spk-module-changes`.

## Output expectations

- Write/patch `<path>/module-context/context.md` and ensure `<path>/module-context/README.md` exists; preserve existing prose and any recognizable sectioned/generated block.
- Summarize what you documented (purpose, key flows, contracts) in a few bullets.
- End with the end block from `AGENTS.md` (Status `module-context`, Artifacts `<path>/module-context/context.md`); resume the calling phase. Final line: `Ready for: /spk-do <slug>` (or `/spk-package <slug>` when the calling flow is package).