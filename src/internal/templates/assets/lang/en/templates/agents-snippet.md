## speckeep

Lanes: `/spk-do` is the default entry — one `do.md`; `/spk-package` — `spec.md` + `tasks.md` (+ opt-in `plan.md`) for several features/modules, contract/data/security, cross-service, unclear work; `/spk-audit` on demand. `workflow.verify: required` gates archive.

Core rules:
- Language: reply to the user in the reply language; write project artifacts (card, spec, tasks, module context) in the docs language using the headings from `.speckeep/templates/*`; keep code comments in the comments language.
- **Repository map first**: read `REPOSITORY_MAP.md` once per session; re-read only after `/spk-repo-map`. No `ls`/`find`/glob for navigation.
- Config: `.speckeep/speckeep.yaml` once (`<specs_dir>`, `<archive_dir>`, `project.constitution_file`); missing → `specs/active`, `specs/archived`, `CONSTITUTION.md`.
- Constitution: summary, else `project.constitution_file`; missing/empty → stop and run `/spk-constitution` (`check`, `guard`, `archive` block).
- Branching: `/spk-do` and `/spk-package` create/switch `feature/<slug>`; other phases must already be on it.
- Scope: current slug only; prefer `Touches:`; shapes from `.speckeep/templates/*`. Load only the skill you need.
- Git safety: never `git commit`, `git push`, `git tag`, or open a PR — the human commits. Only `speckeep finish`, on an explicit local merge/close request, commits; pass `--into <branch>` when the user names one. Never push or delete remote branches.
- History: one fragment per touched module under `<module>/module-context/changelog/` — `YYYY-MM-DD-HHmmss-<slug>.md`, `### date — title`, 1–5 bullets, `Card: <slug>`; skip typo/format-only; never edit old fragments. `module-context/context.md` is the contract.
- Dropped work is recorded with a reason; never `[x]` with an unrelated `Proof:`. Done needs observable proof: file path, test output, or command result.
- Proof: `[x]` needs `Proof: <kind> <path> [<anchor>]` (`code|test|docs|chore|manual <path>`) or `Proof: command exit=0 <cmd>`; `task close` validates it. External infra → save a log, use `manual <path>`; `trace`, doctor and archive read these lines.
- Trace: after `feature/<slug>`, pin the base once with `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] trace init <slug>`; `trace <slug> --files` shows changes (`Unmapped` = drift), `--file <path>` finds an owner.
- Token discipline: load rules and context once per session; same phase → continue in-session, never re-invoke a skill for the same prompt. Prefer `--brief`/`--quiet`, targeted reads and small snippets; no full files, diffs or logs in output.
- End block (single source): `Slug / Status / Artifacts / Blockers / Ready for`; blocked → `Return to: /spk-<phase> <slug>`. `(alt: ...)` allowed — first command wins.
- Approvals: `workflow.approvals: all` stops the card after `do.md` for an explicit yes; `package` asks only in `/spk-package`.
- Verify gate policy: `workflow.verify: required` → after implementation `Ready for` = `/spk-audit evidence <slug>`; archive needs `verify.md` status `pass`. Otherwise on-demand audit; a `verify.md` ≠ `pass` still vetoes archive.
- Close: `archive` by default; `finish` only on explicit local merge/close (`--into <branch>` must exist); `deferred`/`abandoned` never bypass `Proof:`. Full rules: `.speckeep/templates/commands.md`.
- Don't invent: no requirements, dependencies, scope, or passing criteria beyond inputs. Never weaken a failing test or an acceptance criterion; fix the cause or stop.
- Escalation: if a phase cannot be completed honestly (missing artifact, ambiguity, unsafe change, blocked gate), STOP with `Return to: /spk-<phase> <slug>` or one targeted question; never invent a pass, hide a gap, or guess.

Reference: `.speckeep/templates/commands.md` when a command is not named; rare `/spk-do` modes: `.speckeep/templates/modes.md`; `/spk-repo-map` triggers: `.speckeep/templates/prompts/repo-map.md`.
