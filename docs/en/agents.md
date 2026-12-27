# Agents

> **2.0 surface:** the generated pack is `spk-do`, `spk-package`, `spk-audit`, `spk-grill`, `spk-repo-map`, `spk-module-context`, `spk-module-changes`, `spk-constitution`, `spk-glossary`. The `sdd` router and per-phase skills were removed; `speckeep refresh` removes leftovers from existing workspaces.

## Supported Agent Targets

speckeep can generate project-local command or prompt files for:

- `claude`
- `codex`
- `copilot`
- `cursor`
- `kilocode`
- `opencode`
- `trae`
- `windsurf`
- `roocode`
- `aider`
- `amazonq`
- `gemini`
- `jules`
- `cline`
- `devin`
- `goose`
- `refact`
- `codiumate`
- `qwen-code`
- `all`

### Maintenance Tiers

All targets share the same generator (`agents/skill_pack.go`) and get the identical eight-skill pack, so every target is functionally complete. The tiers below only describe how actively each target's ecosystem-specific integration (skills directory conventions, loader quirks) is verified against real tool behavior:

- **Tier 1 — maintained-first**: `claude`, `cursor`, `codex`, `copilot`, `windsurf`, `opencode`. These get priority attention when an agent-ecosystem change (skills loader behavior, directory conventions) needs adapting.
- **Tier 2 — best-effort / community**: every other target (`kilocode`, `trae`, `roocode`, `aider`, `amazonq`, `gemini`, `jules`, `cline`, `devin`, `goose`, `refact`, `codiumate`, `qwen-code`). These are generated the same way and expected to work, but ecosystem-specific quirks are fixed on report rather than proactively tracked.

If you rely on a Tier 2 target and hit a mismatch with how its tool actually loads skills, please open an issue — that's the signal that moves a target up a tier.

### Slash-Invocation: What's Actually Verified

Every target gets the same nine skills (`spk-do`, `spk-package`, `spk-audit`, `spk-grill`, `spk-repo-map`, `spk-module-context`, `spk-module-changes`, `spk-constitution`, `spk-glossary`) in that tool's own `skills/`-equivalent directory. Whether typing `/spk-do` (or `@spk-do`) actually works, though, depends on how that specific tool's runtime treats a Skills directory — that's runtime behavior, not something speckeep controls, and it differs per tool. All 19 targets have now been individually checked against official docs:

| Target | Invocable by name? | Notes |
| --- | --- | --- |
| `claude` | Yes, `/name` | Confirmed against official Claude Code docs. |
| `cursor` | Yes, `/name` | Confirmed against official Cursor docs. |
| `qwen-code` | Yes, `/name` | Confirmed — Skills are genuinely slash-invocable, matching speckeep's `.qwen/skills/` output exactly. |
| `codex` | Likely, `/name` | Skills are slash-invocable per OpenAI's docs, but the *canonical* documented path is `.agents/skills/`, not `.codex/skills/` — `.codex/skills/` is community-documented and not independently confirmed as read by Codex CLI. |
| `copilot` | Yes (CLI), `/name` | Confirmed for Copilot **CLI** against official docs. VS Code Copilot Chat has its own separate "Agent Skills" documentation not yet cross-checked for parity. |
| `windsurf` | No via Skills — **yes via generated Workflow** | Windsurf Skills load automatically or via `@mention`, never `/`. speckeep also generates `.windsurf/workflows/spk-*.md` (Windsurf's real slash-command mechanism), so `/spk-do` genuinely works there. |
| `opencode` | No via `/` — reach phases via `/skills` | OpenCode Skills are loaded by the agent calling a `skill()` tool, never `/`; the `/` palette is built from `.opencode/commands/*` and explicitly skips `source === "skill"`. speckeep **ships OpenCode skills-only**: the duplicate `.opencode/commands/spk-*.md` set was removed, so skills are picked through `/skills` rather than typed as `/spk-do`. |
| `cline` | No via Skills (`.clinerules/` is context, not commands) — **yes via generated Workflow** | speckeep also generates `.clinerules/workflows/spk-*.md` (Cline's real slash-command mechanism, invoked as `/spk-*.md`). |
| `amazonq` | No via `/`, but **yes via generated Prompt with `@name`** | Amazon Q Developer has no confirmed native Skills reader at all (the only official "Skills" doc found belongs to an unrelated "Agent Toolkit for AWS" plugin). speckeep now writes to the real dotfile root `.amazonq/` (not `.q/` — the old path was likely never read) and generates `.amazonq/prompts/spk-*.md`, invoked with `@spk-do`, not a slash. |
| `gemini` | No via Skills — **yes via generated TOML command** | Gemini CLI Skills are model-invoked only. speckeep also generates `.gemini/commands/spk-*.toml` (Gemini's real command format — TOML, not markdown), so `/spk-do` genuinely works there. |
| `devin` | No, `@skills:name` only | Skills load automatically or via explicit `@skills:name` mention, never `/`. `.agents/skills/` is the documented canonical path; speckeep's `.devin/skills/` is a confirmed-valid fallback path, just not the primary one. |
| `goose` | No, `/skills <name>` meta-command only | Not directly `/name`-invocable — reach it via `/skills <name>` or auto-trigger. Goose's own real slash commands are a separate "recipes" system (user-aliased parameterized YAML tasks), which speckeep does not generate. `.agents/skills/` is canonical; `.goose/skills/` is a confirmed-valid fallback. |
| `kilocode` | Unverified / likely no via Skills | Community docs describe Skills as model-invoked only, with real slash commands at a **`.kilo/commands/`** path — but those same docs also suggest the product's dotfile root may have moved from `.kilocode/` to `.kilo/`, which is not independently confirmed. speckeep has **not** changed `.kilocode/skills/` on the strength of a single source; treat this row as open until verified. |
| `roocode` | No, and no flat-command fallback exists | Skills are model-invoked only. Unlike Windsurf/Cline, Roo Code has no documented one-file-per-command mechanism — its only project-local convention (`.roo/rules/*.md`) is concatenated free-form context, not individually invocable. There is currently no way for speckeep to give Roo Code a real `/spk-do`. |
| `trae` | Unverified, likely not | Trae's own docs describe natural-language/auto-selection triggering, not `/name`. An open upstream issue also suggests drop-in `SKILL.md` files may not be auto-discovered without registering through Trae's own UI/CLI. |
| `aider` | N/A — no Skills loader | Confirmed: Aider has no Skills or custom-slash-command mechanism. It only reads `CONVENTIONS.md` when explicitly told to (`/read`, `--read`, or `.aider.conf.yml`) — the existing `.aider/CONVENTIONS.md` pointer is the correct approach. |
| `jules` | N/A — no mechanism at all | Jules is an async/non-interactive agent; it only reads `AGENTS.md` (falling back to `README.md`) for context. Neither Skills nor slash commands apply — speckeep's `.jules/skills/` output is currently unread but harmless. |
| `refact` | Unverified, likely no | No Skills, SKILL.md, or project-local command convention found anywhere in Refact.ai's docs or GitHub. Its customization is UI-driven ("AI Toolbox", `Alt+T`), not a repo-local file. speckeep's `.refact/skills/` output is unconfirmed to be read at all. |
| `codiumate` | Unverified | **Product renamed**: CodiumAI → Qodo → "Codiumate" is now "Qodo Gen". Qodo does document an Agent-Skills-compatible system, but no official source confirms the installed project path or slash-invocability — treat as unconfirmed rather than assume parity. |

If you hit a target where the documented command doesn't appear, please open an issue with what you see — that's exactly the signal that moves a row from "unverified" to confirmed (or, like windsurf/cline/amazonq/gemini, a target-specific fix).

**`continue` was removed as a supported target.** Multiple secondary sources reported Continue.dev was acquired by Cursor and discontinued around mid-2026 (its GitHub repo made read-only); not worth maintaining generation for. `speckeep doctor` flags any leftover `.continue/skills/` output from before the removal, and `speckeep refresh`/`cleanup-agents` remove it; a `continue` entry lingering in an existing `speckeep.yaml` is dropped silently on the next refresh rather than erroring.

## Generated Locations

Every target receives the same nine self-contained skills at `<target-skills-dir>/`: `spk-do/`, `spk-package/`, `spk-audit/`, `spk-grill/`, `spk-repo-map/`, `spk-module-context/`, `spk-module-changes/`, `spk-constitution/`, `spk-glossary/`, designed to be directly slash-invocable — see the verification table above for which targets that's actually confirmed on:

- Claude: `.claude/skills/spk-*/`
- Codex: `.codex/skills/spk-*/`
- Copilot: `.github/skills/spk-*/`
- Cursor: `.cursor/skills/spk-*/`
- Kilo Code: `.kilocode/skills/spk-*/`
- OpenCode: `.opencode/skills/spk-*/` (skills-only; no generated slash commands)
- Trae: `.trae/skills/spk-*/`
- Windsurf: `.windsurf/skills/spk-*/` + `.windsurf/workflows/spk-*.md` (real slash mechanism)
- Roo Code: `.roo/skills/spk-*/`
- Aider: `.aider/skills/spk-*/` (plus `.aider/CONVENTIONS.md` pointer)
- Amazon Q: `.amazonq/skills/spk-*/` + `.amazonq/prompts/spk-*.md` (real mechanism, invoked with `@name`)
- Gemini: `.gemini/skills/spk-*/` + `.gemini/commands/spk-*.toml` (real slash mechanism)
- Jules: `.jules/skills/spk-*/`
- Cline: `.clinerules/skills/spk-*/` + `.clinerules/workflows/spk-*.md` (real slash mechanism)
- Devin: `.devin/skills/spk-*/`
- Goose: `.goose/skills/spk-*/`
- Refact: `.refact/skills/spk-*/`
- Codiumate: `.codiumate/skills/spk-*/`
- Qwen Code: `.qwen/skills/spk-*/`

There is no router skill: each `<target>/spk-*/SKILL.md` is its own top-level skill — directly slash-invocable (e.g. `/spk-do`) rather than only reachable through the model opening a linked file — inlining the canonical prompt body from `.speckeep/templates/prompts/` plus only a one-line `AGENTS.md` pointer, readiness line, and source reference. The full command reference lives in `.speckeep/templates/commands.md` and is loaded only when a prompt did not name the command. The CLI remains the deterministic verification spine — a skill alone never replaces `check`/`guard` verdicts. Tools that do not auto-index a skills directory (e.g. Aider) get a single loader pointer; the managed `AGENTS.md` block always points at the skills as well.

## Always-on vs on-demand

The managed `AGENTS.md` block is deliberately short (~1.9 KB EN): lanes, the read order, the non-negotiables, and a pointer. Everything else — verify-gate policy, close rules, scripts, trace, escalation, end-block details — lives in `.speckeep/rules.md` and is read only when the work needs it. `speckeep context --project .` reports both footprints in bytes and rough tokens.

## Agent Discipline

The generated surface is nine skills:

- `/spk-do` — the default one-pass card: one `do.md` (Goal/AC/tasks/`Proof:`), no `spec.md`/`plan.md`/`tasks.md`.
- `/spk-package` — the escalation lane: `spec.md` + `tasks.md`, plus opt-in `plan.md`, `data-model.md`, or `contracts/` when the change really needs them.
- `/spk-audit` — one independent checker covering `intent`, `evidence`, `diff`, `loop`, `scope`, and `challenge`; it reports and never rewrites.
- `/spk-grill` — optional pre-work interview: resolves the design tree before anything is written (no artifacts by default, capped at 3 rounds / 12 questions).
- `/spk-repo-map` — maintains `REPOSITORY_MAP.md` as topology only: modules with a one-line role and pointers, entrypoints, cross-cutting files. Per-file details stay in the module's `Key files`; the map targets ≤60 lines when bundles exist. Read it once per session; re-read only after you changed it with `/spk-repo-map`.
- `/spk-module-context <path>` — the agent reads a folder and writes/refreshes `<path>/module-context/context.md` plus `module-context/README.md` (purpose, how it works, contracts, gotchas); legacy `.agent/context.md` and `CONTEXT.md` stay readable. `REPOSITORY_MAP.md` points to the bundle so agents onboarding into a module/app start from its context instead of re-deriving the architecture.
- `/spk-module-changes <slug>` — writes or repairs one change fragment per touched module in `<module>/module-context/changelog/`; history is separate from the contract, and fragments are never edited.
- `/spk-constitution` — writes and maintains the project constitution; `check`, `guard`, and `archive` block without a non-empty one.
- `/spk-glossary` — maintains `.speckeep/glossary.md`, the shared domain language.

The retired phase commands (spec, inspect, plan, tasks, implement, verify, propose, resume, handoff, recap, rollback, research, diagnose, hotfix) are not generated as skills. Authoring and implementation now live inside `spk-package`; checking lives inside `spk-audit`.

Each prompt is designed to:

- read only the minimum required context
- stop when prerequisites are missing
- respect the configured reply and documentation languages: reply in the `agent` language, write project artifacts in the `docs` language using template headings
- preserve constitutional authority over specs, plans, tasks, and implementation

Generated skills include:

- **Workflow chain hint**: `context → do (card) → archive` by default; `package` (`spec → [plan, optional] → tasks → implement`) only on hard signals, then `archive`. The hint keeps agents from skipping gates or jumping ahead. Ambiguity is not an escalation trigger — ask one targeted question and stay in the card.
- **Script execution discipline**: explicit instruction to execute scripts as shell commands, trust stdout/exit code, and never read or inspect script source
- **Lean skills**: each skill inlines its prompt plus a one-line `AGENTS.md` pointer, readiness line, and source reference. Canonical cross-skill rules (scope, git safety, `Proof:`, escalation) live in the managed `AGENTS.md` block instead of being duplicated per skill.
- **New-work routing**: an ordinary request with no named phase goes to `/spk-do`. Escalate to `/spk-package` only for several modules or features, a breaking change or schema migration with backfill, cross-service coordination or a security boundary, or ACs that cannot be written without inventing decisions. In slash-command tools (Claude Code) invoke the skill explicitly; in skill tools (OpenCode, Cursor, Codex) the agent selects it from its description.

`/spk-do` and `/spk-package` should stay branch-first:

- create or switch to `feature/<slug>` before writing the card or `specs/active/<slug>/spec.md` when the environment allows it
- a branch named by the user becomes the working branch without changing the slug; the artifact itself stays branch-agnostic
- if the request is ambiguous, multi-feature, URL-like, or tries to derive one feature from multiple constitutional changes, stop and ask for one concrete feature

`/spk-audit evidence` is intentionally lightweight but two-axis:

- it starts from the card or `tasks.md`
- it can use `.speckeep/scripts/verify-task-state.sh <slug>` as a cheap first-pass helper
- `.speckeep/scripts/*` wrappers compute the project root and pass it via `--root`, so they can be executed from any working directory
- it reads deeper artifacts only when needed to confirm a concrete claim
- besides AC/evidence coverage, it reviews the implemented diff for standards (duplication, dead code, unclear names, unhandled errors, weakened tests), capped at 10 findings and written to `## Review`; only `blocker` findings force `blocked`
- it is meant to confirm readiness for archive or follow-up refinement, not to become a heavy review engine

After an audit `pass`, prefer the explicit CLI follow-up `speckeep archive <slug> .` so archiving stays outside the agent reasoning loop. Default archive status is `completed`; non-`completed` statuses require an explicit `--reason`. For `completed`, it is fine (and cheap) to reuse `verify-task-state.sh` before creating the snapshot.

For local merge workflows, `speckeep finish <slug> .` wraps archive with a `--no-ff` merge into the base branch and deletes the local feature branch. It requires the feature/hotfix branch checked out and either a clean worktree or `--commit` for a scoped commit; it never pushes or deletes remote branches. Prompts offer `archive` as the primary close and `finish` as the explicit alt for a merge/close request.

## Maintenance Commands

Use the public CLI to manage agent targets safely:

```bash
speckeep add-agent my-project --agents claude --agents cursor
speckeep list-agents my-project
speckeep remove-agent my-project --agents cursor
speckeep cleanup-agents my-project
speckeep doctor my-project
```
