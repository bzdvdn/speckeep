## SpecKeep

Primary context: `.speckeep/`. Languages: docs=[DOCS_LANGUAGE], agent=[AGENT_LANGUAGE], comments=[COMMENTS_LANGUAGE]

Lanes: `/spk-do` is the default entry — one `do.md` (Goal/AC/tasks/`Proof:`), no spec/plan/tasks. `/spk-package` — `spec.md` + `tasks.md` (+ opt-in `plan.md`) for several features or modules, contract/data/security, cross-service, or unclear work. `/spk-audit` runs on demand. `workflow.verify: required` gates archive.

Core rules:
- ⚠️ **Repository map first**: do not use `ls`/`find`/glob for primary navigation — read `REPOSITORY_MAP.md` first (complete map, saves tokens). Read once per session; re-read only after you updated it.
- Paths/config: read `.speckeep/speckeep.yaml` once per session; it defines `<specs_dir>`, `<archive_dir>`, and `project.constitution_file`. Missing config → `specs/active`, `specs/archived`, `CONSTITUTION.md`.
- Constitution: load `.speckeep/constitution.summary.md` when present, else `project.constitution_file`. Missing or empty → stop and run `/spk-constitution`; `check`, `guard`, `archive` block without it.
- Domain language: read `.speckeep/glossary.md` once per session if present; reuse its terms, never add synonyms. Only `/spk-glossary` creates it.
- Branching: `/spk-do` and `/spk-package` may switch/create `feature/<slug>` (or `--branch`). Other phases must already be on the correct branch.
- Scripts: run `./.speckeep/scripts/check-ready[SCRIPT_EXT] <phase> <slug>` only for `do` and `package`; auxiliary commands have no gate. Trust the exit code; never read `.speckeep/scripts/*` source.
- Skills: `spk-do` (default), `spk-package`, `spk-audit`, `spk-grill`, `spk-repo-map`, `spk-module-context`, `spk-module-changes`, `spk-constitution`, `spk-glossary`. Load only the one you need.
- Scope/load: current slug only; no broad scans or other slugs' artifacts; prefer `Touches:` surfaces. For shapes/examples use `.speckeep/templates/*`, never other slugs.
- Git safety: never run `git commit`, `git push`, or `git tag`, and never open a PR — the human commits. Only `speckeep finish`, on an explicit local merge/close request, commits.
- History: a substantive change (behavior, contract, invariants, config, public API) writes one fragment per touched module under `<module>/module-context/changelog/` — `YYYY-MM-DD-HHmmss-<slug>.md`, `### date — title`, 1–5 bullets, `Card: <slug>`. Skip typo/format-only; never edit an existing fragment. `module-context/context.md` is the contract, history is separate.
- Dropped work is recorded with a reason; never `[x]` with an unrelated `Proof:`.
- Done: never mark a task done without observable proof (file path, test output, or command result). Every artifact must be reviewable by a peer without extra explanation.
- Proof: every `[x]` task needs `Proof: <kind> <path> [<anchor>]` (`code|test|docs|chore|manual <path>`) or `Proof: command exit=0 <cmd>` directly under it; `speckeep task close` validates the path and the exit code in `tasks.md` or `do.md`; otherwise it is not done. `trace`, `doctor`, and archive read only these lines.
- Trace: after `feature/<slug>`, run `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] trace init <slug>`. `Touches:` is the plan; `trace <slug> --files` shows actual changes (`Unmapped` = drift); `trace --file <path>` finds who changed a file.
- Token discipline: same phase → continue in-session; do not re-invoke the same skill (full prompt reload). A phase transition loads the next prompt once.
- End block (single source; prompts reference it): `Slug / Status / Artifacts / Blockers / Ready for`; when blocked use `Return to: /spk-<phase> <slug>`. `Ready for` may carry `(alt: ...)` — the first command wins.
- Approvals: `workflow.approvals: all` stops the card after `do.md` for an explicit yes; the default `package` asks only in `/spk-package`.
- Verify gate policy (single source; prompts reference by name):
  - `required` → verify is mandatory before archive: after implementation `Ready for` = `/spk-audit evidence <slug>`; archive requires `verify.md` status `pass`.
  - `optional`/absent → on-demand audit; archive allowed when all `[x]` have `Proof:`. A `verify.md` ≠ `pass` still vetoes archive.
- Discovery: do not run `speckeep ... --help` for discovery; use prompt files and readiness scripts instead.
- CLI: `run-speckeep[SCRIPT_EXT]` only for real commands (`doctor`, `check`, `trace`, `export`, `refresh`); phases are slash commands, never `run-speckeep <phase>`.
- Close: `archive` by default (PR/manual merge, parked work); `finish` only on an explicit local merge/close request (`--into <branch>`, must exist locally). A reply of `archive`/`finish` maps to the CLI. Never push or delete remote branches; `deferred`/`abandoned` never bypass `Proof:`.
- Output: no large diffs/full files/logs; concise summary + touched files, small snippets only on request.
- Don't invent: do not introduce requirements, dependencies, scope, or passing criteria absent from current phase inputs. Never weaken a failing test or an acceptance criterion to go green; fix the cause or stop.
- Escalation: if a phase cannot be completed honestly (missing artifact, ambiguous intent, unsafe change, blocked gate), STOP and report `Return to: /spk-<phase> <slug>` or ask one targeted question. Never invent a pass, hide a gap, or guess.

Command reference: `.speckeep/templates/commands.md` when the phase did not name the command; `/spk-repo-map` triggers: `.speckeep/templates/prompts/repo-map.md`.
