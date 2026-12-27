# Changelog

All notable changes to this project will be documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [2.2.0] - 2026-12-27

### Changed

- **Agent instructions are English-only**: removed the localized `lang/ru` copies of `agents-core.md`, `rules.md` (`agents-snippet.md`), `commands.md`, `modes.md` and all nine phase prompts. Russian remains for generated project artifacts (constitution, `do.md` / `spec.md` / `plan.md` / `tasks.md` templates, contracts, archive summary, etc.) and for the Russian docs site/READMEs. Agent skills, rules and prompts are now the same lean English surface for every project: the startup pack is ~6.5 KB and `rules.md` ~3.7 KB even with `--lang ru`, instead of 9.6 KB / 5.2 KB before; 13 RU agent files (~42 KB) are gone and prompt maintenance is single-source.
- **`language.agent` is now the reply language**: it controls the agent's replies and user-facing output, not the generated instruction language. The always-on block says `Reply in [AGENT_LANGUAGE]. Write project artifacts in [DOCS_LANGUAGE] using the headings from .speckeep/templates/*; code comments in [COMMENTS_LANGUAGE].`; `rules.md` repeats the rule near the top. `--agent-lang` remains accepted (and now persists on `add-agent`), while `--lang ru` still generates Russian artifacts. The constitution template's "Agent interaction language" line and the docs/glossary descriptions now describe reply language.
- **Canonical English headings for all artifacts**: every generated template — EN and RU alike — now uses the same English section headings (`## Goal`, `## Acceptance Criteria`, `## Scope`, `## Tasks`, `## Acceptance Coverage`, `## Verify`, `## Purpose`, `## Phase 1: Foundation`, …). Russian artifact templates keep Russian prose and instructions under those headings. `cardSections`, `docsSections` and `constitutionSections` no longer switch headings by `docs` language; old Russian headings (`## Цель`, `## Критерии приемки`, `## Покрытие критериев приемки`, …) are accepted only as a centralized legacy fallback so existing cards/specs keep passing `check`. `docs` still controls template prose and language-policy checks; `--lang ru` now produces English structure with Russian text.
- **Refresh migration**: `speckeep refresh .` rewrites existing Russian `.speckeep/rules.md`, `.speckeep/templates/prompts/*`, `commands.md`, `modes.md`, `agents-core.md` and generated agent skills to English while leaving Russian artifact templates untouched. Existing workspaces keep their old Russian agent files until refreshed.
- **Tests and docs updated**: language-asset parity now asserts RU artifact templates only and rejects RU agent instructions; prompt/budget contract tests run on English; new tests cover `--lang ru` producing English agent instructions and Russian artifact prose, English `AGENTS.md` reply/artifact language guidance, identical skills for ru/en settings, heading parity between EN/RU templates, and legacy Russian heading parsing. `docs/{en,ru}/language-and-config.md`, `cli.md`, `agents.md`, `overview.md`, `glossary.md`, `workflow.md` updated; install references and npm launcher moved to **2.2.0**.

## [2.1.0] - 2026-12-23

### Added

- **Session context budget**: `speckeep context <slug> --session` estimates what one agent session loads — always-on `AGENTS.md` block, `constitution.summary.md`, `rules.md` reference, lane prompt, `REPOSITORY_MAP.md`, glossary, touched module contexts and newest history fragments, and the card/spec (+ plan/data-model when present). `--check` exits 1 when the total exceeds `--max-tokens` (default 16000), giving CI a concrete budget. `context --project` now also prints the startup pack per lane (always-on + lane prompt; rules load on demand).
- **`resume` is enough to start the next task without the card**: the packet now carries `goal`, `out`, the acceptance criteria mapped to the next task by `Acceptance Coverage` (for packages the AC text is read from `spec.md`), the planned `proof-plan`, and **all** touched module contexts, newest history fragments and checks instead of only the first module. JSON keeps `context`/`history` for the first module and adds `contexts`/`histories`.
- **On-demand modes file**: rare `/spk-do` modes (`diagnose`, `research`, `hotfix`) moved to `.speckeep/templates/modes.md` (EN/RU). `do.md` keeps the triggers and the caps live there; `rules.md` and `commands.md` point at it. `doctor` regenerates it via `refresh`.
- **Artifact size warnings for live files**: `doctor` warns when `spec.md` exceeds 80 non-empty lines, `module-context/context.md` 70, `glossary.md` 120, or a `do.md` card 120 lines / 6 KB; it also warns for `REPOSITORY_MAP.md` over 60 lines with module bundles and over 120 without them. `check` warns on oversized cards and specs as well, so budgets apply to authored artifacts and not only templates.
- **Budget tests**: `TestStartupPackBudgets` caps the always-on block plus each lane prompt per language; session-context, multi-module resume, package AC extraction, skill-gate and artifact-size tests cover the new behavior.

### Changed

- **The full rules are truly on demand**: normal card and package execution now runs from the always-on block + the lane prompt; `.speckeep/rules.md` is loaded for edge cases, trace and close/verify. The startup pack (core + summary + lane prompt) shrank from 12.8 / 12.3 / 11.0 KB to **6.5 / 6.2 / 5.6 KB** EN and from 18.4 / 17.3 / 15.5 KB to **9.6 / 8.6 / 7.9 KB** RU for card / package / audit. Even with `rules.md` loaded it is smaller than before (10.2 / 9.9 / 9.3 KB EN; 14.8 / 13.8 / 13.1 KB RU).
- **Prompts and rules compressed without dropping safety anchors**: `rules.md` EN 5.5 → 3.7 KB, RU 7.6 → 5.2 KB; `do.md` 4.9 → 4.1 KB EN (7.5 → 6.4 RU), `package.md` 4.4 → 3.8 (6.5 → 5.4 RU); `agents-core.md` keeps the non-negotiables plus proof, scope, no-commit, don't-invent/never-weaken-test, approvals, end block and history. Proof validation, scope, verify gate, close policy and end block remain in the CLI and tests.
- **`direct` skips `rules.md`**: a direct task loads only `AGENTS.md` + the `do` prompt; rules are read only if it escalates to a card or package.
- **Cheaper gates everywhere**: `package.md`, `audit.md` and generated phase skills call `check <slug> --brief`; package and audit use `checks <slug> --run --quiet`; the `do` prompt tells agents to run the full check only when brief is not enough. Generated skill/command files no longer emit a bare `Source:` pointer that invites a second read; they mark the prompt as inlined and say `do not re-read`.
- **`speckeep context <slug>` artifact warning** now uses the 16000-token session budget instead of 50000 and points at `--session`; the per-artifact report still lists each artifact.
- **Docs and branding**: README.md / README.ru.md lead with the Proof Cards cover (`docs/public/new-cover.png`); `docs/public/proof-cards-cover.png` and `proof-cards-diagram.png` were added for the launch article. `docs/{en,ru}/cli.md` and `positioning.md` describe the session budget, startup pack and on-demand rules; install references and the npm launcher moved to **2.1.0**.
- **Upgrade**: existing 2.0 workspaces should run `speckeep refresh .` — it adds `.speckeep/templates/modes.md` and updates the managed prompts/rules/skills to the leaner surface; `doctor` reports a missing `modes.md` until then.

### Fixed

- **Map budget drift**: `doctor` used an 80-line threshold while the message promised ≤60; it now warns above 60 with module bundles and above 120 without bundles (previously a large map without bundles was never flagged).
- **Oversized artifacts are no longer invisible**: `check`/`doctor` warn on bloated cards/specs, and `doctor` covers module contexts and glossary; `TestContextFootprintBudgets` and the always-on budget were tightened alongside the new startup-pack cap.
- **Multi-module `resume` no longer hides contracts**: `context`/`history`/`checks` now include every module the next task touches, not just `resolved[0]`.
- **Skill files stop inviting double reads**: the inlined prompt is marked as already loaded; the source path remains only as a canonical reference for maintainers.

## [2.0.2] - 2026-12-08

### Changed

- **Module history without root noise**: a change that touches a module writes fragments only for its modules; root/docs files touched alongside are bullets in the module fragment. `.speckeep/changelog/` is used only when the change has no module owner.
- **`finish` commit shape**: with `--commit`, code and the archive snapshot now land in one feature commit instead of a separate `chore: archive` commit; the close is two commits including the merge. `--squash` collapses the whole feature into one commit on the target branch.

## [2.0.1] - 2026-12-08

### Fixed

- **npm metadata and site copy describe Proof Cards**: the launcher description and keywords no longer say "spec-driven development"/`sdd`, and the docs home no longer calls the workflow SDD. This is a metadata-only patch; behavior is identical to 2.0.0.

## [2.0.0] - 2026-12-08

### Added

- **`speckeep task`**: deterministic card edits (`list`, `add`, `close`, `reopen`) that validate `Proof:` and preserve LF/CRLF, a UTF-8 BOM, indentation and unrelated sections. The kinds are one list shared with `trace` and `rules.md`: `code|test|docs|chore|manual <path>` need an existing file (not a directory), `command` needs `exit=0`.
- **`speckeep resume <slug>`**: read-only packet for the next pass — first open task, only its `Touches:`, module contract and newest history fragment, checks, blockers; replaces re-reading the card, map and spec each pass.
- **`speckeep where <path>`**: module boundary, history fragments, active/archived owners with task ids, map pointer, `## Verify` commands and a test-location guess; accepts `/` and `\` separators.
- **`speckeep checks <slug>`**: merges command proofs, per-module `## Verify` and `workflow.checks`, prints or runs them with `exec` (no shell) so the list behaves the same on Linux, macOS and Windows; fails on a non-zero exit.
- **`workflow.checks`**: a yaml list of commands that must keep passing, merged into `speckeep checks`.
- **`checks --run --log/--timeout/--env`**: a run can now leave a reproducible record (`command.txt`, `stdout.log`, `stderr.log`, `exit.txt`, `meta.json`) for evidence that depends on external infrastructure; such a run is referenced as `manual <path>`, not as a command proof. Rules and audit prompts state the distinction.
- **`doctor` checks archive goals**: a snapshot whose `summary.md` has no `goal:` is reported, so an empty close cannot hide in history.
- **`speckeep changes new`**: resolves a card's `Touches:` to owners and writes one scaffold fragment per owner that has no `Card:` entry, including the `.speckeep/changelog/` fallback; `check` warns `module_history_missing` at close.
- **`finish --commit`**: closes a dirty worktree without a manual commit. It commits only expanded `Touches:`, the feature artifacts and `module-context/` bundles, refuses anything else unless `--allow-unmapped`, prints the scoped list, and labels tooling files.
- **Migration ergonomics**: `migrate archive-layout` and `migrate module-layout` are accepted as subcommands (flags still work), and `summary.md` no longer stores its own absolute `path`, so moving a snapshot does not require editing its content.
- **Compact JSON by default**: every `--json` payload is now compact; `--pretty` restores indentation for human reading.
- **`init` suggests module contexts**: when the target directory already has module manifests, `init` prints up to three `/spk-module-context <path>` suggestions instead of leaving the bundle step to memory.
- **`spec.md` must carry the Context header**: `check` now warns `context_manifest_missing` when a package spec has no `Context:` line, so a spec written from memory instead of the template is caught at the checkpoint. The package prompt names the header explicitly.
- **Package readiness no longer requires `implement.md`**: `refresh` removes it as a 1.x prompt while the gate still demanded the file, so every package check failed after refresh and agents recreated a non-managed prompt. The gate now checks only `package.md`, `spec.md`, `tasks.md` and the constitution.
- **`spec.md` records its context manifest**: the package spec now starts with `Context: .speckeep/constitution.summary.md, REPOSITORY_MAP.md, <module>/module-context/context.md`, the same shape as a card. `check` warns `context_reference_missing` when a named module contract does not exist.
- **The map is read once per session**: the always-on guidance and `do` now say to load `REPOSITORY_MAP.md` once and re-read it only after `/spk-repo-map` changed it, not on every feature.
- **`REPOSITORY_MAP.md` is topology, not an index**: the repo-map prompt now caps the map at ~60 lines with bundles, lists only modules/pointers, entrypoints and cross-cutting files, and sends per-file details to the module's `Key files`; `doctor` warns (`map_too_detailed`) when the map passes ~80 non-empty lines while bundles exist.
- **Module bundle renamed to `module-context/`**: `<module>/module-context/context.md` + `changelog/` replaces the hidden `.agent/` directory, so a package like `agents/` no longer reads `agents/.agent/`. Legacy `.agent/` and `CONTEXT.md` stay readable; `server/export/module-context/` is the only canonical path.
- **`migrate --module-layout`**: moves legacy `.agent/` bundles to `module-context/`, never merges into an existing bundle, and reports conflicts.
- **`migrate --archive-layout`**: moves legacy `<slug>/<date>` snapshots to `<date>/<slug>`, never overwrites an existing canonical snapshot, and removes empty slug directories; `--dry-run` lists the moves.
- **`speckeep fix <slug>`**: diagnoses feature drift and applies only safe repairs — `Touches:` paths already declared get added to `Scope In:`, a missing or stale `worktree:` baseline is recomputed; broken proofs, missing history fragments, a branch mismatch and missing sections are reported with the command to fix them.
- **Bundle hints for people**: `doctor` warns about `.agent/changelog/` without `.agent/context.md` (including legacy `CONTEXT.md` next to new history) and about a `changelogs/` directory that `log` cannot read; `archive` prints at most two follow-up hints — `/spk-module-context <path>` and `/spk-module-changes <slug>`.
- **Owners, not modules, own history**: a change gets one fragment per owner; a change spanning owners gets one fragment in each with the same `Card:`, and root files use `.speckeep/changelog/`. Two fragments for the same owner are never written.
- **`--brief` for agents**: `check`, `status`, `where` and `fix` print one line (verdict, progress, next command, counts) instead of panels and repeated findings.
- **`checks --run --quiet`**: keeps `ok`/`fail` verdicts and drops output tails, so a red test suite no longer floods the context.
- **`speckeep task edit` / `task drop`**: the reconciliation pair — `edit` rewords a task or its `Touches:` without touching the checkbox or `Proof:`, `drop --reason` removes work that will not be done, cleans `## Acceptance Coverage`, and records `## Dropped`. `check` now errors on `acceptance_without_task` and warns on `dropped_without_reason`, and the archive `summary.md` carries the dropped entries with their reasons.
- **The card is a record, not a plan**: `AGENTS.md`, `do.md` and `package.md` now require reconciling the card in the same pass — reword to what shipped, drop what you will not do, never close a skipped task with a borrowed proof.
- **`speckeep task next` / `task show`**: one open task or one task block instead of the whole list or card; `do.md` now says to continue through `resume`/`task next` and not re-read the card.
- **`task` warns at write time**: `task add`/`task close` compare `Touches:` with `Scope In:` immediately, so a path outside the declared scope is caught before `check` runs at the end.
- **Windows CI**: a `windows-latest` job builds and runs the full test suite.
- **Agent prompts name the helpers**: `do` points at `speckeep where` before an unfamiliar file and `speckeep checks --run` instead of a full suite; `package` writes proofs with `speckeep task close` and starts a phase with `speckeep resume`; `audit` treats `speckeep checks` as the canonical re-run list; `module-changes` reads history through `speckeep log`; `commands.md` explains that the `resume` skill is retired while `speckeep resume` is a read-only packet.
- **Module bundle `.agent/`**: a module keeps its contract in `<module>/.agent/context.md` (+ a tiny `.agent/README.md`) and append-only history in `<module>/.agent/changelog/YYYY-MM-DD-HHmmss-<slug>.md`; a legacy `CONTEXT.md` stays readable. `spk-module-context` writes the bundle, `spk-module-changes` backfills fragments.
- **History rule in always-on guidance**: substantive changes write one fragment per touched module (1–5 bullets, `Card: <slug>`), never edit old fragments, skip typo/format-only edits; `do`/`package` perform it as part of the change.
- **`speckeep log` groups by card**: fragments of one change share `Card:` and print as one line with `N fragments (owners)`; `--verbose` expands paths, JSON stays flat. No shared changelog file, so parallel branches do not conflict.
- **`speckeep status --next`**: one compact JSON line (`slug`, `phase`, `open`, `next`, `blocked`, `blockers`) for scripts and agents; blockers come from the same check pipeline as `speckeep check`.
- **Docs-sync warning**: `check`/`verify`/`archive` warn `docs_sync_missing` when `Touches:` covers run/wiring entrypoints (`cmd/`, `migrations/`, `deploy/`, `main.py`, `Dockerfile`, `package.json`, ...) but no `README.md`, `REPOSITORY_MAP.md`, `CONTEXT.md`, or `docs/` (any case, including `Docs/`); broad source roots like `src/app/` do not trigger it.
- **`speckeep baseline`**: records `Baseline: worktree:<digest>` over a card's `Touches:` (files, directories, globs). In the no-commit do-lane `check` then reports `stale_evidence` only when a touched file really changed; a commit SHA, `HEAD`, or a branch name still compares via git, and only an unresolvable ref warns `baseline_unsupported`.
- **`speckeep finish --stack`**: merges a stacked feature into the nearest ancestor branch (found by commit distance) instead of `main`/`master`, and suggests the parent's next `finish --stack` command.
- **`Touches:` globs**: `Touches:` accepts `backend/app/**`, `src/**/*.go`, and directories; recursive `**` matches across levels, `check` warns `touches_glob_empty` only when a glob resolves to nothing, and changed files still map back to tasks.
- **`/spk-do` one-pass lane**: the new default entry for an ordinary task. It writes one `specs/active/<slug>/do.md` (Goal, acceptance criteria, tasks, proof, coverage) and closes through `speckeep check`/`archive` without `spec.md`, `plan.md`, or `tasks.md`. Full packages remain available as an escalation for multi-module, contract/data/security, cross-service, or unclear work. `task.md` is kept as a legacy read fallback.
- **Card-aware CLI**: `check`, `trace`, `archive`, `status`, `export`, `context`, and `list-specs` now understand `do.md`; `speckeep check` validates the card structure, AC coverage, `Touches:`, `Proof:`, and branch policy.
- **`check-ready do`**: readiness gate checks the constitution, `templates/do.md`, `templates/prompts/do.md`, optional `REPOSITORY_MAP.md`, and the `feature/<slug>` branch.
- **`/spk-package`**: one package lane for multi-surface/risky work. It uses the existing `propose`/`spec`/`plan`/`tasks`/`implement` prompt files as internal references instead of requiring separate phase commands.
- **`/spk-audit`**: one independent audit skill with `intent`, `evidence`, `diff`, `loop`, `scope`, and `challenge` modes; `verify`/`inspect`/`converge`/`challenge`/`scope` are now audit modes, not generated phase skills or prompt files.
- **`grill` 2.0**: pre-flight now reads the durable context, emits a compact `Grill Summary`, and recommends `do` or `package` instead of proposing a spec.
- **`speckeep demo` 2.0**: the demo now lands a single `do.md` card, `REPOSITORY_MAP.md`, and a module `CONTEXT.md` instead of a 1.x spec/plan/tasks package. `demo/quick.tape` is updated and `demo/speckeep-demo.gif` was re-recorded with VHS.
- **Prompt review**: active 2.0 prompts are self-contained; `do`/`package` gained explicit guardrails for invented requirements, failing tests, secrets, dependency additions, scope drift, and baseline evidence; `module-context` gained Source of Truth / Verify / Boundaries / Known Debt; `constitution` was aligned with the card/package model. Legacy phase prompt files were removed, and `refresh`/`doctor` clean them from existing workspaces.
- **Baseline evidence check**: `speckeep check` warns when files named in `Touches:` changed after the card's `Baseline` commit, including untracked files.
- **Constitution is a hard gate**: `speckeep check`, `guard`, and `archive` block when the constitution is missing, empty, or not a file; next step is `/spk-constitution`. This is enforced for cards, packages, and archives.
- **Legacy prompt files removed**: `spec`, `propose`, `inspect`, `plan`, `tasks`, `implement`, `verify`, `converge`, `challenge`, `scope`, `research`, `diagnose`, `hotfix`, `handoff`, `resume`, `recap`, and `rollback` prompts are no longer generated. `do`, `package`, and `audit` are self-contained; `refresh`/`doctor` remove old prompt files from existing workspaces. The unused prompt-path fields were removed from generated config.
- **Default skill pack reduced to the 2.0 surface**: `do`, `package`, `audit`, `grill`, `repo-map`, `module-context`, `constitution`, `glossary` (no `sdd` router). Legacy phase skills are no longer generated; `refresh`/`doctor` remove old 1.x skill files.
- **Proof Cards**: the approach has a name and a positioning page (`docs/{en,ru}/positioning.md`) — one card per deliverable, every closed task carries checked evidence, history lives beside the code. It states the six rules, the loop, what it borrows and deliberately leaves out, who owns what (agent vs CLI), and compares it with spec- and task-driven development. Linked from the READMEs and the docs sidebar.
- **Definition of Ready in `check`**: a card now warns on an empty Goal, missing Scope, a Scope without an `Out:` line, and more than ~8 touched paths. The card receipt also includes a 2–3 bullet reverse brief before code.
- **Split always-on and on-demand rules**: the managed `AGENTS.md` block is now a ~1.3 KB navigator (`agents-core.md`); the full rules moved to `.speckeep/rules.md` (`agents-snippet.md`) and load only when needed. `refresh` migrates old workspaces and removes the legacy `.speckeep/templates/agents-snippet.md` copy; `doctor` checks `rules.md` and the pointer.
- **`speckeep context --project`**: reports the always-on block, `constitution.summary.md`, `rules.md`, `commands.md`, and every prompt in bytes and rough tokens, for before/after comparisons.
- **`workflow.approvals`**: `package` (default) keeps `/spk-do` one-pass and asks only in `/spk-package`; `all` also stops the card after `do.md` for an explicit yes before code. In both modes the card writes `do.md` and prints a short receipt (path, Goal, AC, tasks, planned `Proof:`, coverage) before code. Generated config carries the key, `doctor` rejects unknown values, and the AGENTS snippet defines it once.

### Changed

- **Archive layout is date-first**: new snapshots go to `<archive_dir>/<YYYY-MM-DD>/<slug>/` (a second close of the same slug in a day uses `-HHMMSS`), while legacy `<slug>/<date>` snapshots stay readable for status, restore, `trace --file`, and `list-archive`. `doctor` reports the legacy layout.
- **Archive has a human digest**: `summary.md` now carries the goal and `## What shipped` acceptance criteria; there is no shared archive `CHANGELOG.md` (it would conflict across branches), so history is read through `speckeep log`. `list-archive --verbose` shows the goal.
- **Cards load the constitution summary**: the card template, demo, and examples name `.speckeep/constitution.summary.md` in `Context:`; `check` warns `full_constitution_reference` when an old card still points at `CONSTITUTION.md`.
- **No count-based decomposition limits**: the card's >10-task, >120-line, and >8-path warnings are gone (a `Touches:` path outside `Scope In:` is now a consistency warning); split only for an independent deliverable/contract, different owners, risk isolation, or an unreviewable diff. A card or package may take several passes — a session is not a deliverable, and prompts say to resume from the first open task.
- **`archive --compact` requires a clean worktree**: the git-pointer mode now refuses uncommitted artifacts up front with an explanation instead of failing after writing the snapshot.
- **Package progress shows phases**: `check` renders `tasks: 0/20 done (20 open) · 4 phases` and adds a hint at 10+ tasks that the task count is not a limit and splitting is only about independent deliverables.
- **Archive records worktree changes**: `speckeep archive` now writes `changes.json` from the worktree by default (uncommitted changes included, `worktree: true`); `--committed-only` restores the old committed-history behavior. `finish` keeps the committed-only path because it requires a clean tree.
- **`Proof: command`**: completed tasks may prove a gate with `Proof: command exit=0 <command>`; `exit=` is mandatory and a non-zero or unparsable value is a proof problem. No file or anchor is required; `trace` and `verify` accept it.
- **Project-pinned binary**: generated `run-speckeep` scripts prefer `.speckeep/bin/speckeep` over PATH. `doctor` reports the pin without executing it and warns only when the **global** binary is 1.x and would shadow v2.
- **Packages scale by phases, not task count**: package prompts and docs state that `tasks.md` has no cap and a package is split only for an independent deliverable/contract; the card's >10-task trigger is removed too. A workflow test covers a 20-task package.
- **The agent never commits on its own**: `git commit`, `git push`, `git tag`, and PRs are forbidden outside an explicit request; `archive` never commits, and `speckeep finish` is the only command that commits, only on an explicit local merge/close request. The rule is in the always-on block, `rules.md`, and the `do`/`package` gate steps; tests guard it.
- **Definition of Ready now blocks a completed close**: an empty Goal, a missing Scope, or a Scope without `Out:` are errors, so `archive completed` cannot land an unready card; `check` reports blocked. Parking with a non-completed status still bypasses card checks.
- **Footprint budgets redesigned**: per-prompt ceilings (EN/RU), a rules.md ceiling, an always-on cap (managed block + summary), and a demo-summary format test (≤120 words, MUST/MUST NOT/Checks). `release-check` prints `context --project` for visibility.

### Fixed

- **Review pass on the new surface**: `Proof: command` now requires `exit=` and rejects non-zero; `Docs/`/`documentation` count as documentation and broad source roots (`app/`, `server/`, `scripts/`) no longer trigger `docs_sync_missing`; the demo records a worktree baseline; `finish` rejects `--stack` with `--into`; `check` says an archived feature is already archived; `baseline` skips vendor/node_modules and caps the tree at 2000 files.
- **Express-mode wording**: `check` no longer calls a package without `plan.md` "tiny/low-risk"; it now says the plan is optional and only needed for real design decisions.
- **Review pass on the 2.0 surface**: `overview` now shows the real workspace layout (card, `rules.md`, `agents-core.md`) and the FAQ footprint numbers match the split; DoR warnings are no longer duplicated; `context --project` labels a hand-written `AGENTS.md` honestly and uses the same rough-token scale as the feature view; `doctor` points at `speckeep refresh .` for missing managed files; `guard` says "no active features" instead of "all 0 features".
- **Blocked checks no longer advertise a close**: a failing gate keeps lane steps (`/spk-do`, `/spk-package`, a branch switch) but drops `archive`/`finish` and the `reply:` hint; the close hint line is suppressed too.
- **`guard` ignores archived features**: after a successful archive the CI gate returned exit 1 forever; archived features are now treated as closed.
- **No duplicate cobra error line**: `check`, `guard`, and `converge` silence cobra's `Error:` echo and keep their own verdict panels; the doctor summary hint no longer lists retired phase names.
- **Card display details**: `context` reports a card's tasks once instead of adding an absent `Tasks` row for the same `do.md`; `feature` shows card task progress; the dashboard legend names `do.md`. The unused 1.x `workflowChainHint` was removed and `explore --help` no longer promises a "full spec".
- **Card-aware CLI surfaces**: `check` names the card file in the missing-`Proof:` message; `export` keeps the artifact path when the root is relative; `risk` reads `do.md` and recommends the `card` or `package` lane (and now supports `--json`); `feature`/`features` show the card; `doctor` validates `templates/do.md`, which is now a first-class `templates.do` config key.
- **Retired commands no longer advertised**: `speckeep --help`, the `init` next-steps panel, the dashboard empty state, `explore`, `import`, and the propose/plan check messages now point at `do`/`package`/`audit` instead of `propose`/`spec`/`plan`/`tasks`/`implement`/`verify`/`handoff`/`recap`. The canonical `agents-snippet` and `commands.md` route the verify gate to `/spk-audit evidence` and describe `/spk-package` as the full-spec escalation. New tests guard the root help and `init` output against retired names.

### Changed

- **Constitution summary tightened**: `.speckeep/constitution.summary.md` is capped at ≤120 words and holds project-specific rules only — `Purpose`, `MUST`/`MUST NOT`, stack, exact `Checks`, project workflow, branching, languages — from the new `.speckeep/templates/constitution-summary.md`. Speckeep mechanics (proof, lanes, close) are no longer repeated; the demo summary shrank 829 → 558 B.
- **Constitution starts with an interview**: `/spk-constitution` asks one round of 4–6 questions (recommended answer + skip) to extract project-specific agent rules, encodes them into `Constraints` / `Development Workflow` / summary `Non-negotiables`, and never proposes a separate rules file. Re-running it asks only what changed.
- **Prompt surface trimmed ~7%**: duplicated context-loading, generic guardrails (now canonical in `rules.md`/core), inline end blocks in `grill`/`module-context`, and repeated artifact lists in `package` were removed. EN core prompts 25.5 KB → 23.6 KB, RU 39.1 KB → 36.0 KB; per-prompt budgets tightened. A test now guards that proof, don't-invent, and "never weaken a test" survive compression.
- **`/spk-package` checkpoints before code**: after `spec.md` + `tasks.md` (and optional design artifacts) the lane reports what it wrote and the AC coverage, then waits for an explicit yes. A request that already asked for the whole package end to end states that assumption once. Prompts, workflow docs, examples, and the README follow.
- **`speckeep schema` describes the 2.0 lanes**: presets no longer print the retired inspect/verify phase chain; docs, `converge` wording, and `explore` point at the card/package/audit model.
- **Live docs rewritten for 2.0**: `workflow`, `faq`, `agents`, `examples`, `cli`, `glossary`, and `self-hosting` under `docs/{en,ru}` now describe the card/package/audit surface; retired phase commands no longer appear as usable steps. The 1.x recipes remain in `docs/v1`.
- **Release gate fixed**: `scripts/release-check.sh` still asserted the removed `spk-spec` skill, so the CI gate failed five checks; it now checks `spk-do` and the full e2e gate passes again (29 checks).
- **Docs versioning for 2.0**: the 1.x documentation is preserved under `docs/v1/{en,ru}` and exposed in the VitePress site as a separate **1.x (legacy)** version tab. The main `docs/{en,ru}` tree is now the 2.0 documentation.
- **Default routing moved from propose to do**: the `sdd` router, `AGENTS.md` guidance, command reference, and README now send ordinary tasks to `/spk-do`; `/spk-propose` is the package lane for multi-surface/risky work. `/spk-do` creates `feature/<slug>` for cards; `direct` is the only current-branch mode.
- **Task cards keep the same proof contract**: `[x]` still requires `Proof: <kind> <path> [anchor]`; archive of a completed card is blocked by open tasks or missing proof.

## [v1.4.1] - 2026-11-22

### Changed

- **Propose is the default lane**: `/spk-propose` no longer has a `planned` lane; it covers small/medium low-risk work end to end — `spec.md` + `tasks.md`, plus `data-model.md` or `contracts/api.md` when the change really touches them. It never writes `plan.md`, stays in propose when unsure (uncertainty goes to `## Open Questions`), and escalates only on hard signals: several features, a breaking change or schema migration with backfill, cross-service coordination or a security boundary, ACs that need invented decisions, or spec overflow. Escalation before drafting returns `/spk-spec`; after the spec it returns `/spk-plan`. The always-on guidance, `sdd` router, command reference, and docs were aligned with this rule.

### Fixed

- **Propose no longer over-escalates**: the previous wording let any sizeable or uncertain feature look like a `/spk-spec` case. Uncertainty now stays in propose as `## Open Questions`, additive API/data-model work (new endpoint, query, table, field) is explicitly not a signal, and a design need discovered after the spec hands off to `/spk-plan` instead of re-running the spec phase.
- **Docs and CLI help match 1.4.1**: workflow, FAQ, examples, agents, commands reference, glossary, and `--help` text use the hard-signal wording; the glossary defines `Propose`; the CLI reference gained an **Upgrading** section explaining that binary upgrades require `speckeep refresh .` because prompts and skills live in the project.

### Testing

- Added propose contract tests for the hard-signal list, the "not signals" list, both handoff targets, and the ban on writing `plan.md`; router and snippet tests keep design-heavy routing out of propose.

## [v1.4.0] - 2026-11-21

### Added

- **`/spk-resume`**: optional thin resume for a fresh session. It prints an ≤8-line state packet (phase, tasks done/total, next open task, blockers, present artifacts) and hands over to the phase skill. It creates no artifact and is explicitly distinct from `/spk-handoff` (which produces a shareable handoff document).
- **`speckeep context --json`**: the context-budget command now emits a machine-readable payload (`slug`, `phase`, per-artifact `estimated_tokens`, `total_tokens`) instead of only text.
- **`/spk-research`**: optional technical research that resolves 1–5 concrete unknowns against primary sources and writes a cited `research.md`.
- **`/spk-diagnose`**: optional bug diagnosis loop (reproduce → minimize → hypothesize → instrument → fix → regression) with a hard cap and a clear boundary against `/spk-hotfix`.
- **`/spk-grill`**: optional pre-spec interview that resolves a design tree in rounds, with a recommended answer per question and a hard cap of 3 rounds / 12 questions. It writes no artifacts by default and ends by suggesting `/spk-propose` or `/spk-spec`.
- **`--specs-root <dir>`** for `init` and `refresh`: sets `paths.specs_dir=<dir>/active` and `paths.archive_dir=<dir>/archived` in one flag. Explicit `--specs-dir`/`--archive-dir` remain exact-path overrides for backward compatibility.
- **`speckeep finish <slug>`**: local-merge close for a completed feature. It archives the feature, commits the archive snapshot on the feature branch, merges with `--no-ff` into the base branch (`main`, then `master`, or a user-named local branch via `--into dev`), and deletes the local feature branch. Supports `--branch`, `--keep-branch`, `--dry-run`, and `--json`. Never pushes or deletes remote branches.

### Changed

- **Verify now has two axes**: alongside AC/evidence coverage, `/spk-verify` reviews the implemented diff for engineering standards (duplication, dead code, unhandled errors, weakened tests) and records findings in a `## Review` section of `verify.md`. Findings are capped at 10, use `blocker|major|minor — path:line — why`, and only `blocker` forces the verdict to `blocked`; `verify` stays the single quality gate.
- **Spec evolution is allowed during implement**: if implementation reveals a missing requirement, the agent updates `spec.md` and `tasks.md` together (new/amended `AC-*` plus the covering task) instead of stopping. `converge`/`check` still block when an AC has no task coverage (`acceptance_not_covered`, `unknown_acceptance_reference`).
- **Further context-footprint reduction**: the managed `AGENTS.md` block, `sdd` router, and core phase prompts were compressed (compact role sections, template references instead of inline examples, readiness centralized in generated skills). Deduplicated verify rules (proof-gap guidance and claim scoping stated once), tightened the spec alignment pass and self-check, and replaced per-prompt path-resolution blocks in aux commands with an `AGENTS.md` reference. EN `AGENTS.md` is ~5.0 KB and RU ~6.7 KB; core prompts are ~30 KB EN / ~39 KB RU. Budgets were re-tightened so growth fails the tests.
- **Aux skill footers are accurate**: generated skills for commands without a readiness gate (recap, scope, handoff, resume, and other auxiliary commands) no longer claim a `speckeep check` gate or a mandatory end block.
- **Close guidance offers archive or finish**: archive-ready prompts end with `speckeep archive <slug> . (alt: speckeep finish <slug> . for local merge)`, and `speckeep check` prints `alt: speckeep finish <slug> .` when the feature branch is checked out, the worktree is clean, and a base branch exists. `archive` remains the primary/safe default; `finish` is only for an explicit merge/close request.

### Fixed

- **Docs match the product**: workflow, FAQ, CLI reference, overview, configuration, glossary, and roadmap now document the two-axis verify, spec evolution during implement, the `archive` vs `finish` decision, archive statuses, the optional command set, an exit-code contract for CI, and a full `speckeep.yaml` key reference; the previously missing CLI commands (`archive`, `status`, `context`, `risk`, `explore`, `schema`) are documented, and stale template/script references (`verify-report.md`, `check-verify-ready.sh`) were replaced with the real paths.
- **Archive gates are status-aware**: `status: completed` now enforces closed tasks, `Proof:` on every `[x]` task, and the verify policy (a `Proof:` that references a missing file is rejected). `superseded`, `abandoned`, `rejected`, and `deferred` skip those gates so they can park incomplete work; they still require an explicit `--reason`. Migration: an existing `completed` feature without `Proof:` must add evidence or be archived with a non-completed status and a reason.

### Testing

- Added `finish` lifecycle tests (success, dry-run, dirty tree, merge conflict, already-archived rerun, missing Proof, keep-branch, branch/target preconditions), archive Proof enforcement tests, and prompt/`check` alt-command consistency tests.
- Extended prompt contracts: `verify` must keep its `## Review` section and `blocker` severity gate; `resume` is capped at 8 output lines, must not create artifacts, and must stay distinct from `handoff`.

## [v1.3.0] - 2026-11-19

### Added

- **On-demand command reference** (`.speckeep/templates/commands.md`, EN/RU): the full command list, archive guidance, and default-entry note live here instead of the always-on `AGENTS.md` block. Load it only when the current phase did not name the command you need.

### Changed

- **Lower always-on and per-phase token footprint**: the managed `AGENTS.md` block no longer embeds the full command list or the repo-map trigger checklist; it points to the on-demand `.speckeep/templates/commands.md` and the repo-map prompt. The repo-map/config/constitution rules were shortened, with `project.constitution_file` treated as configurable and defaults applied only when `.speckeep/speckeep.yaml` is absent. The RU snippet was additionally compressed from ~9.3 KB to ~7.3 KB without dropping rules. The `sdd` skill is now a compact router instead of a second copy of workflow/gate rules.
- **Lean generated phase skills**: `spk-<phase>/SKILL.md` and flat/Gemini commands no longer repeat the five-bullet reminder block or `proofHint`; they keep a one-line `AGENTS.md` pointer, the readiness line, and a source reference. Root `sdd` skill dropped from ~3 KB to ~1.2 KB (EN) / ~1.6 KB (RU); the snippet shrank ~28% in both languages.
- **Prompts reference the canonical block instead of forking it**: core phase prompts no longer duplicate the end-block shape, constitution resolution, or verify policy from `AGENTS.md`; they keep only phase-specific rules and the required `Ready for` literals.
- **Token discipline clarified**: a phase transition loads the next prompt exactly once; within a phase, continue in-session.
- **Plan is now opt-in**: the default lifecycle is `spec → tasks` (or `/spk-propose` → `/spk-implement`), and `/spk-plan` is used only for design-heavy work. The state machine no longer advertises `plan` as the next step after `spec`, and the validator no longer errors on `tasks` without `plan` or `plan` without `inspect` (both are optional). The spec prompt now says "(plan is optional)" and `speckeep check` hints that `/spk-plan` is only for design-heavy work. Docs gained a "Starting the next feature" section.
- **New-feature routing defaults to propose**: the managed `AGENTS.md` block and `sdd` router now send a "build something new" request directly to `/spk-propose` (skipping the router), reserve `/spk-spec` for ambiguous or multi-feature ideas, and keep `/spk-plan` opt-in. The generated `spk-propose` description advertises it as the recommended default, so OpenCode/Cursor/Codex select it; Claude Code users invoke `/spk-propose` explicitly.

### Fixed

- **Optional-plan hint no longer nags after tasks exist**: `speckeep check` shows the "plan.md is optional" hint only while the next step is `tasks`; it no longer appears at `implement`/`verify` for express-lane features.
- **`archive --restore` no longer suggests `/spk-plan`**: restore now tells the user to run `speckeep check <slug>` to pick the correct resume step.
- **Empty `tasks.md` without `plan.md` no longer reports phase `plan`**: the empty-tasks state falls back to `spec`/`inspect`, matching the opt-in plan model.
- **Onboarding and help text aligned with propose-first**: `speckeep init` next steps now start with `/spk-propose` and mark `/spk-plan` optional; CLI help and docs examples/MVP/glossary no longer imply plan is a required step.

### Testing

- Added `TestContextFootprintBudgets` and `TestSkillFootprintBudgets` to fail on growth of the always-on snippet, core prompt total, root `sdd` skill, or per-phase skill scaffolding.
- Added guards for the optional-plan hint (`TestCheckOptionalPlanHintOnlyBeforeTasks`) and empty-tasks phase inference (`TestEmptyTasksWithoutPlanDoesNotReportPlanPhase`).
- `doctor` now checks for the generated `templates/commands.md`.

## [v1.2.3] - 2026-11-17

### Added

- **Git-visible layout markers**: `speckeep init` now writes an empty `.gitkeep` into `specs_dir` (`specs/active/` by default) and `archive_dir` (`specs/archived/`), so empty layout directories are always tracked by git. `speckeep refresh` restores a missing marker without overwriting an existing one and honors `--dry-run`.

## [v1.2.2] - 2026-11-01

### Fixed

- **Generated PowerShell skills pointed at `.sh` wrappers**: phase prompts were inlined into skills/flat commands/Gemini commands without shell substitution, so a project initialized with `--shell powershell` was told to run `check-ready.sh`, `verify-task-state.sh`, etc. — scripts that are not generated there. `PromptContent` now resolves the project shell, and prompt templates use a shell-neutral `[SCRIPT_EXT]` placeholder that becomes `.sh` or `.ps1` at generation time.
- **`/spk-verify` no longer suggests the hidden `speckeep verify-task-state` command**: the prompt now points at the exact `verify-task-state[SCRIPT_EXT]` wrapper and explicitly says there is no public `speckeep verify-task-state` command. This prevents `unknown command "verify-task-state"` when an agent follows the instruction literally.
- **`inspect-spec` wrappers resolve CWD-relative paths**: `inspect-spec.sh` and `inspect-spec.ps1` now absolutize spec/tasks paths that exist relative to the caller's directory. Previously the CLI resolved them against the project root, so running the wrapper from a subdirectory failed with `spec file not found`.
- **Shell replacement list drifted from generated wrappers**: `trace` was missing from the `.sh` → `.ps1` replacement map. Script generation and prompt rewriting now share one canonical `shellScriptNames` list, so new wrappers cannot silently keep a stale shell extension.

### Testing

- **Agent artifact matrix now guards shell parity**: for every target × language × shell, generated skills/commands must not contain the other shell's wrapper extensions. Additional tests assert that every prompt script reference resolves to a generated wrapper and that `[SCRIPT_EXT]` is always expanded.
- **Wrapper routing tests**: every generated wrapper must delegate through the matching `run-speckeep.sh`/`run-speckeep.ps1` runner and invoke the expected CLI command.

## [v1.2.1] - 2026-10-28

### Fixed

- **Constitution readiness gate (`check-ready.sh constitution`)**: the generated wrapper called `__internal check-constitution-ready`, which was defined but never registered, so the CLI failed with `unknown flag: --root`. Registered the command and switched both `check-ready.sh`/`check-ready.ps1` to the stable generic `__internal check-ready <phase>` dispatcher. `check-constitution.sh` was unaffected.
- **Demo constitution is fully valid**: added the five `###` principles expected by `check-constitution.sh`, so demo readiness and constitution checks no longer print non-blocking `ERROR` lines.
- **PowerShell readiness wrapper**: `check-ready.ps1` now builds `$PhaseArgs` safely when a phase has no slug, matching the `trace.ps1` wrapper.

### Changed

- **Docs/examples pin `v1.2.1`** as the current release across README, CLI reference, docs index, and install/update examples.

## [v1.2.0] - 2026-10-23

### Added

- **Feature change attribution (`speckeep trace --files` / `--file`)**: maps the actual `git diff` of a feature to tasks and `AC-*` via `Touches:`/`Proof:`, without inline code markers. Reports drift (`Unmapped` changes, declared-but-unchanged surfaces) and excludes feature artifacts and vendored directories.
- **`speckeep trace init <slug>`**: pins the feature base commit in `<specs_dir>/<slug>/trace-meta.json` (idempotent, `--base`/`--force` overrides), so attribution survives merges and branch deletion. Auto-invoked by `/spk-spec` and `/spk-propose`.
- **Durable archive attribution**: `archive` now always writes `changes.json` (base/head SHA, commits, changed files mapped to tasks/ACs) and `trace-meta.json`; both are restored and copied back. `speckeep trace --file` searches active and archived features.
- **`speckeep trace rebuild [slug] --all`**: best-effort backfill of `changes.json` for legacy archives using `snapshot.sha` or archived `trace-meta.json`.
- **`trace.ignore` config**: repo-relative prefixes excluded from attribution (defaults: `vendor/`, `node_modules/`, `dist/`). Active `--files` includes worktree and untracked changes; archive records committed history and warns when the tree was dirty.
- **Drift warnings**: `converge` warns when changes fall outside declared `Touches:` or declared surfaces were not changed; `doctor` warns about archive snapshots without `changes.json`.

### Fixed

- **Demo feature is implement-ready again**: `speckeep demo` now ships `## Implementation Context`, `Proof:` entries for completed tasks, matching plan/surface paths, and small scaffold files, so `speckeep check export-report .` is `ready` instead of blocked by its own sample data.
- **`Touches:` parsing no longer treats trailing IDs as surfaces**: both `speckeep trace` and readiness checks strip `(AC-001, RQ-002)`-style suffixes before mapping files, eliminating bogus `AC-002`/`RQ-003` surface entries.
- **Release gate covers the full trace lifecycle**: `scripts/release-check.sh` now verifies demo readiness + `trace` and a black-box `trace init → trace --files → archive → trace --file` flow.

### Changed

- **Docs/install positioning (EN/RU)**: the npm launcher is now the recommended install path in `README.md`, `README.ru.md`, and the docs; examples pin the current release `v1.2.0` instead of stale versions. Native installers remain as an alternative, and `self upgrade` docs clarify that npm installs should update via `npm install -g speckeep@latest`.

## [v1.1.1] - 2026-10-23

### Fixed

- **`/spk-module-context` prompt cleanup (EN/RU)**: removed stale wording left over from the removed machine module-map engine — the prompt no longer refers to a "generated scaffold" or a "managed block". `## Dependencies` / `## Consumed by` are now explicitly "the direct deps and dependents you verified by reading code", and re-runs preserve existing prose plus any recognizable sectioned/generated block. No behavior change beyond clearer instructions.

### Changed

- **Docs: removed DraftSpec branding** from `README.md`, `README.ru.md`, the docs index (EN/RU), and the CLI entrypoint section in `MVP.md` (the stale `DRAFTSPEC_BIN` resolution step was dropped; `run-speckeep` resolves only `SPECKEEP_BIN` then `PATH`). Legacy-workspace migration via `speckeep migrate` is unchanged; CHANGELOG history is preserved.

## [v1.1.0] - 2026-10-11

### Added

- **`/spk-module-context <path>`**: an agent skill that reads a folder and writes/refreshes `<path>/CONTEXT.md` — Purpose, Responsibilities, How it works, Key files, Public contracts, Gotchas. Invocable manually; after `implement` the prompt suggests it when a module is created or substantially restructured.
- **`/spk-repo-map` "Modules & Context"**: `REPOSITORY_MAP.md` now carries a `## Modules & Context` index (module/app → path, one-line role, `CONTEXT.md`, else a `(no context — run /spk-module-context <path>)` hint), so agents entering a module start from its context instead of re-deriving the architecture.

### Changed

- **Agent command list** (skills + `agents-snippet.md` EN/RU + help): added `/spk-module-context` as an auxiliary command (no readiness gate).

### Removed

- **Machine-based module map CLI and engine**: the `speckeep module-map` / `speckeep affected` commands, the `module-map.sh` helper, and the `modulemap` analyzer package were removed. Module navigation is now agent-curated — `repo-map` is the map, `CONTEXT.md` is the context — with no generated dependency graphs or auto-parsing.

### Testing

- `/spk-module-context` prompt is covered by the agent-artifact matrix (auxiliary, no readiness); the full gate (`go vet`, `go test -race`, repository e2e, packaging) stays green.

## [v1.0.3] - 2026-10-05

### Fixed

- **`npm install -g speckeep` created no `speckeep` command**: the launcher `contrib/packaging/npm/bin/speckeep.js` was silently untracked because the root `.gitignore` ignores every `bin/` directory (for Go build output), so it never reached the published tarball — the package shipped `scripts/install.js` and downloaded the native binary, but npm could not create the `speckeep` shim from a missing `bin/speckeep.js`. The npm launcher directory is now explicitly un-ignored and tracked, and the release gate asserts it stays tracked and present in `npm pack`.
- **Release gate pinned the freshly built binary for e2e readiness scripts** (`scripts/release-check.sh`): the gate builds a temporary binary but never put it on `PATH` nor set `SPECKEEP_BIN`, so generated wrappers (`run-speckeep.sh`) fell back to a `speckeep` on `PATH`. In CI (nothing installed) the gated `check-ready spec` step exited non-zero while local runs passed. The gate now `export SPECKEEP_BIN="$BIN"` before the e2e section.

### Changed

- **npm postinstall extracts archives in pure Node (no external `tar`)**: `.tar.gz` is decoded with `zlib.gunzipSync` + a small tar reader and `.zip` with a minimal central-directory reader + `zlib.inflateRawSync`, so `npm install -g speckeep` now works on Windows without relying on `bsdtar`/GNU tar. Download of the release asset and `sha256sum.txt` gained retries with backoff and a socket timeout for flaky connections.

### Testing

- **Release gate** now also checks that `contrib/packaging/npm/bin/speckeep.js` is tracked by git and that `npm pack` actually includes `bin/speckeep.js` (the class of bug above shipped a broken package twice because the previous smoke ran only `node --check` on a working-tree file).

## [v1.0.2] - 2026-10-05

### Changed

- **Token discipline for in-session continuation (implement and all phases)**: continuing the same phase no longer requires re-invoking the slash command. Re-running `/spk-implement` reloads the entire implement prompt even though it is already in context, so the implement end block now branches on remaining work:
  - open tasks remain → `Ready for: continue — Phase N` plus an explicit question to continue (`continue`) or stop; `/spk-implement <slug>` is referenced only for a fresh session (cleared context);
  - no open tasks → `Ready for: speckeep converge <slug>` (then `speckeep archive <slug> .` once converged), or `/spk-verify <slug>` when `workflow.verify: required`.
- **`agents-snippet` (EN/RU)**: added a general token-discipline rule — staying in the same phase means continue in-session; invoke a new command only when moving to a different phase or after a context reset. Because this lives in the canonical prompts/snippet, it propagates to every generated skill/command across all targets.

### Fixed

- **Implement no longer loops back to itself**: the end block previously always ended with `Ready for: /spk-implement <slug>`, which both burned tokens (full prompt reload) and implied a silent auto-advance to the next phase. It now states the next phase and asks before continuing, and explicitly forbids emitting `/spk-implement` when no tasks remain (or a converge/verify/archive line while tasks remain).

## [v1.0.1] - 2026-09-21

### Added

- **Release gate** (`scripts/release-check.sh`, wired into CI): a single entry point that runs static analysis (`gofmt`, `go vet`, `go test [-race]`), the agent-artifact golden matrix + upgrade-from-legacy Go tests, a `GOOS/GOARCH` build matrix, a black-box end-to-end smoke against the built binary (`speckeep demo --agents all` → per-target artifacts, OpenCode skills-only, `check-ready` no-op for auxiliary commands, `refresh` idempotency, `doctor`), and packaging syntax smoke. `--quick` skips `-race` and the cross-builds; CI uses `--quick` on PRs and the full gate on `main`/`master`. Documented in `CONTRIBUTING.md`.
- **`TestAgentArtifactMatrix`** (`src/internal/agents/matrix_test.go`): golden path-set + invariant test over all 19 targets × {en,ru} × {sh,powershell} — exact generated file set, no legacy paths, OpenCode skills-only, and readiness reminders only on gated phases.
- **`TestUpgradeFromLegacyLayout`** (`src/internal/cli/upgrade_test.go`): emulates a pre-skills-first workspace (per-command wrappers, nested `sdd/phases/`, OpenCode command files), asserts `doctor` flags every stale artifact, `refresh` heals it, OpenCode ends skills-only, user data survives, and `doctor` is clean afterwards.
- **Documentation site** (VitePress under `docs/`): bilingual (EN/RU) site with local search, built and deployed to GitHub Pages by the new `docs` workflow. Landing page at `docs/index.md`; nav/sidebar in `docs/.vitepress/config.mts`.
- **Automated Homebrew tap + Scoop bucket on release**: new `publish-packages` job in `manual-release.yml` bumps `bzdvdn/homebrew-speckeep` and `bzdvdn/scoop-speckeep` after a release (source-tarball and Windows-asset sha256 are computed from the release), gated on the `PKG_PUSH_TOKEN` secret. `contrib/packaging/update-release.py` performs the in-place formula/manifest update and is usable manually too.

### Changed

- **README polish**: inline demo GIF above the fold, badges (release, license, Go version, Go Report Card, docs), a contents list, and an install step in the quick start. Regenerated `demo/speckeep-demo.gif` against the current binary (the old recording predated skills-first and the `/spk-` rename); `demo/scripts/record-quick.sh` now stamps the binary version via `git describe`.

- **Unified slash-command form on `/spk-<phase>` everywhere**: prompts, `agents-snippet.md`, `AGENTS.md` output, CLI help/hints (`init`, `check`, `status`, `dashboard`, `archive`, `import`, `demo`, `explore`), the importer, and `docs/{en,ru}` still used the pre-skills-first `/spk.<phase>` dot form, which no longer matches any generated skill or command. All user- and agent-facing references now use `/spk-<phase>`. `doctor` flags an `AGENTS.md` that still carries the old `/spk.*` form and tells you to `speckeep refresh .`.
- **OpenCode is now skills-only**: the generated `.opencode/commands/spk-<phase>.md` set was removed as a redundant second entry point. OpenCode's `/` palette is built from `.opencode/commands/*` and explicitly skips commands whose `source === "skill"`, so the command files duplicated the skill pack without adding reachability; phase skills stay available through OpenCode's `/skills` picker. `targetFlatCommandDirs` no longer lists `opencode`, so `doctor`/`PathsForTarget`/`refresh` stop expecting or generating those files. `agents.LegacyOpenCodeCommandPaths` lets `doctor` flag and `refresh`/`cleanup-agents` remove leftovers from earlier versions; `docs/{en,ru}/agents.md` updated.

### Fixed

- **Readiness reminder no longer advertised for phases without a readiness check**: `check-ready.sh <phase>` has a real gate only for the core chain (`constitution`, `spec`, `propose`, `inspect`, `plan`, `tasks`, `implement`, `verify`, `converge`). Auxiliary phases (`handoff`, `challenge`, `scope`, `glossary`, `recap`, `hotfix`, `repo-map`, `rollback`) were still told to run it, which failed with `unknown phase` / `unknown flag: --root`. Generated phase skills and flat/Gemini commands now include the readiness line only when `agents.hasReadyCheck` reports a real gate. Removed the dangling `check-hotfix-ready` reference from the `hotfix` command definition.
- **`check-ready` is a no-op for non-gated commands**: `check-ready.*` now short-circuits with `OK: no readiness gate for <phase>` (exit 0) for auxiliary commands instead of forwarding an unknown `check-<phase>-ready` to the CLI, which failed with `unknown flag: --root`. The managed `AGENTS.md` block and the `sdd` overview skill now list auxiliary commands (`repo-map`, `glossary`, `challenge`, `handoff`, `recap`, `scope`, `rollback`, `hotfix`) separately as "not phases, no readiness gate" instead of implying every `/spk-*` is a gated phase.

## [v1.0.0] - 2026-09-11

### Added

- **Recipe: Introducing speckeep Into an Existing Codebase** (`docs/{en,ru}/examples.md`): a full brownfield-adoption walkthrough (real `init`/`doctor` transcript, a constitution written from the codebase's actual current state, a spec narrowly scoped to one existing endpoint, an explicit "what not to do" list, and a before/after table). Cross-linked from the existing "Existing Project" quick pattern.
- **Examples & Recipes expanded** (`docs/{en,ru}/examples.md`): added 15 problem-first recipes covering every secondary command — the alignment pass, `/spk.propose` fast lane, `/spk.glossary`, `/spk.challenge`, `/spk.scope`, `/spk.converge`, `/spk.hotfix`, `/spk.handoff`, `/spk.recap`, `/spk.rollback`, `/spk.repo-map`, `speckeep import` (openspec/speckit), `speckeep guard` in CI, `self check`/`self upgrade`, and the express lane — each with a concrete before/after transcript, mirrored EN/RU. Docs index labels now describe the recipe coverage.
- **npm launcher package** (`contrib/packaging/npm/`): `npx speckeep` / `npm install -g speckeep` now work without any rewrite — the package ships no compiled code, just a `postinstall` script that downloads the release archive matching the package version + host OS/arch from GitHub Releases, verifies its sha256 against `sha256sum.txt`, and a thin `bin/speckeep.js` launcher that execs the resulting native binary with forwarded argv/stdio/exit-code. Closes the "try without installing anything special" gap versus `npx`/`uvx`-based competitors while keeping the Go binary as the single source of truth.
- **`npm-publish` CI job** (`.github/workflows/manual-release.yml`): after a manual release creates the GitHub release + assets, this job syncs `contrib/packaging/npm/package.json`'s version to the released tag and runs `npm publish --access public` — gated on the `NPM_TOKEN` repo secret being set (logs a no-op skip notice otherwise, never fails the release).
- **`/spk.glossary`**: new optional workflow command + prompt (EN/RU) that creates/updates a project-level `.speckeep/glossary.md` — a small shared domain-vocabulary table (Term / Definition / Aliases / Notes). `spec`/`plan`/`tasks` prompts now read it once per session (if present) and reuse its terms instead of introducing synonyms; it is never generated implicitly and carries no mandatory gate.
- **Alignment pass in `/spk.spec`**: before drafting `AC-*`, the prompt now decides whether the request is precise enough to draft directly or needs one batched round of 1–3 clarifying questions (actor/consumer, observable success, split-feature risk, scope boundary). Capped at one round; unresolved points fall through to `Open Questions` instead of guessed `AC-*`. Added a matching self-check item (EN/RU).
- **`speckeep self check` / `speckeep self upgrade`**: first-class binary management. `self check` reports installed vs latest GitHub release (`--json`); `self upgrade` downloads the latest release archive, verifies its sha256 checksum against the published `sha256sum.txt`, and replaces the running binary in place (falls back to a manual hint on Windows or when the install directory is not writable).
- **GitHub Action `speckeep`** (`.github/actions/speckeep/action.yml`): installs speckeep, detects changed `specs/active/<slug>/` features against the PR base, and runs `speckeep guard` per changed slug, failing the PR when a touched feature is not closeable. Ready-to-copy workflow in `contrib/ci/speckeep-guard.yml`.
- **Package-manager packaging** under `contrib/packaging/` (Homebrew formula + Scoop manifest) and README install/update docs for curl, PowerShell, brew, scoop, `go install`, and `self upgrade`.
- **`/spk.propose` one-shot lane**: new optional workflow command + prompt (EN/RU). Turns an idea into `spec.md` + `tasks.md` in a single pass (plan.md only when non-trivial — express lane by default) and goes straight to `implement`. Falls back to `/spk.spec` on ambiguity. Backed by deterministic `CheckProposeReady` wired into `check-ready.propose` for all agent adapters.
- **`speckeep import <openspec|speckit> [path]`**: migrates feature packages from OpenSpec (`openspec/changes/<slug>/` → rebuilds `spec.md` RQ-/AC-\* from `### Requirement:`/`#### Scenario:` blocks, `plan.md` from `design.md`, best-effort `tasks.md`) and Spec Kit (`specs/<slug>/` → copies spec/plan/tasks). Never overwrites existing speckeep features; reports skipped packages; imported `tasks.md` notes that a `/spk.tasks` regeneration adds `Touches:`/Surface Map/Acceptance Coverage.
- **`express` lane for small features**: `plan.md` and `data-model.md` are now optional-on-demand. Tiny/low-risk changes close from `spec.md` + `tasks.md` — the lifecycle lets such features jump straight from tasks to implement/archive, and `check` prints an express hint when `plan.md` is absent.
- **`/spk.converge` fast closing loop**: new optional workflow command + prompt (EN/RU). `speckeep converge <slug>` cheaply re-checks tasks, `Proof:` entries, touched surfaces, and `AC-*` coverage; reports gaps (exit 1) and the agent appends `## Converge Follow-ups` tasks until `converged`. Lighter than `verify` — no report file. Wired into `check-ready.converge` for all agent adapters.
- **`speckeep guard` CI gate**: `speckeep guard [path] [--slug <slug>] [--json]` exits 0 only when every active feature is archive-ready; fails on open tasks, missing Proof, blocked inspect/verify, or branch mismatch.
- **`speckeep archive --compact`**: lean archive that stores only `summary.md` + `snapshot.sha` (git branch/commit/file list) instead of copying every artifact; restore re-creates files via `git show`. Requires a git repo with committed artifacts.
- **Optional `data-model.md` and `plan.md` checks**: `check-tasks-ready`, `check-implement-ready`, and the new converge check treat missing `plan.md`/`data-model.md` as warnings (express mode) instead of errors.
- **Skills-first agent support (20 targets)**: `speckeep init --agents <target>` now lays a composite `sdd` skill pack (root `SKILL.md` + one self-contained per-phase skill under `phases/`) into each target's standard skills directory (`.claude/skills/`, `.opencode/skills/`, `.codex/skills/`, `.gemini/skills/`, … plus `aider`'s `CONVENTIONS.md` pointer). All targets share one renderer (`agents/skill_pack.go`); per-command wrapper generation was removed.
- **Skills-management subsystem removed**: `add-skill`, `list-skills`, `remove-skill`, `install-skills`, `skills-restore`, `sync-skills` (and the grouped `speckeep skills`), the `.speckeep/skills/manifest.yaml` flow, and the git/local skill installer are gone. speckeep now ships only its own workflow as skills.

### Removed

- **`continue` (Continue.dev) dropped as a supported agent target**, confirmed by the maintainer after multiple secondary sources reported the product was acquired by Cursor and discontinued around mid-2026 (GitHub repo made read-only). Down from 20 to 19 supported targets. Handled non-destructively: `agents.NormalizeTargets` now silently drops `continue` (via a new `deprecatedTargets` set) instead of erroring, so a project whose `speckeep.yaml` still lists it doesn't hard-fail — `refresh` self-heals the saved config by dropping it and removes any stale `.continue/skills/*` output (new `agents.LegacyContinueSkillPaths`, flagged by `doctor`, cleaned by `refresh`/`cleanup-agents`). An explicit `speckeep init/add-agent --agents continue` now prints `skipped "continue": no longer a supported agent target` instead of silently doing nothing. Docs (`docs/{en,ru}/agents.md`, both READMEs) updated to 19 targets with an explicit note on the removal.

### Fixed

- **Remaining Tier 2 targets individually verified against official docs; Amazon Q, Gemini, Cline given real invocable commands**: extended the same research pass to `kilocode`, `roocode`, `aider`, `amazonq`, `gemini`, `jules`, `cline`, `continue`, `devin`, `goose`, `refact`, `codiumate`, `qwen-code`. Confirmed fixes shipped:
  - **`amazonq`**: real dotfile root is `.amazonq/`, not `.q/` (the old path had no confirmed reader at all — the only official "Skills" doc under that name belongs to an unrelated AWS "Agent Toolkit" plugin). `targetSkillDirs["amazonq"]` corrected; new `.amazonq/prompts/spk-<phase>.md` generated (Amazon Q's real invocable-prompt mechanism, invoked with `@spk-<phase>`, not a slash). New `agents.LegacyAmazonQSkillPaths` lets `doctor`/`refresh`/`cleanup-agents` flag and remove the old `.q/skills/` output.
  - **`gemini`**: Skills there are model-invoked only; added `.gemini/commands/spk-<phase>.toml` (Gemini's real custom-command format — TOML, not markdown) via new `renderGeminiCommand`.
  - **`cline`**: `.clinerules/` is a context directory, not commands; added `.clinerules/workflows/spk-<phase>.md` (Cline's real Workflows slash mechanism) — `targetFlatCommandDirs` generalized to a struct carrying each target's invoke prefix (`/` vs `@`) to support this and the amazonq fix uniformly.
  - **`qwen-code`**: confirmed correct as-is — Skills are genuinely slash-invocable there, matching speckeep's existing `.qwen/skills/` output exactly.
  - **`aider`**: confirmed correct as-is — no Skills/command loader exists; the `.aider/CONVENTIONS.md` pointer remains the right approach.
    Documented, not code-fixed (either no safe fix exists or evidence was too thin to act on): `kilocode` (community docs suggest a `.kilo/` vs `.kilocode/` root rename and a real `.kilo/commands/` mechanism, but this is single-sourced and was **not** applied to avoid breaking existing installs on unconfirmed grounds); `roocode` (Skills are model-invoked only and Roo Code has no per-command flat-file mechanism at all — nothing to target); `devin`/`goose` (Skills work via `@skills:name` / `/skills <name>` meta-command respectively, not direct `/name`; speckeep's existing paths are confirmed-valid fallback paths, just not each tool's canonical `.agents/skills/`); `jules` (async agent, no Skills/command mechanism applies — only reads `AGENTS.md`); `refact` (no evidence of any Skills or project-local command convention); `codiumate` (renamed to Qodo Gen; a compatible system exists but its exact path/invocability isn't confirmed by official sources). `docs/{en,ru}/agents.md`'s verification table now covers all 20 targets.
  - **`continue`**: flagged, not acted on — multiple secondary sources suggest Continue.dev was acquired by Cursor and discontinued around mid-2026 (GitHub repo made read-only), unconfirmed via a primary announcement. This is a maintainer decision (keep generating for a possibly-discontinued tool, or downgrade/remove the target), not something to silently change.
- **Windsurf and OpenCode get real `/spk-<phase>` slash commands again**: research against each tool's official docs found their Skills mechanism is _not_ slash-invocable at all — Windsurf Skills load only automatically or via `@mention`, OpenCode Skills only via the agent calling a `skill()` tool. Their actual slash-command mechanisms are separate, flat-file directories (`.windsurf/workflows/*.md`, `.opencode/commands/*.md`) that the recent legacy-wrapper cleanup was deleting as "superseded," leaving those two targets with no slash-invocable phases at all. `speckeep init`/`refresh` now additionally generate `.windsurf/workflows/spk-<phase>.md` and `.opencode/commands/spk-<phase>.md` (new `targetFlatCommandDirs`, `renderFlatCommand`) alongside the skill pack for exactly these two targets. `docs/{en,ru}/agents.md` gained a per-target "what's actually verified" table (Claude/Cursor confirmed slash-invocable; Codex's `.codex/skills/` path is community-documented, not confirmed canonical — `.agents/skills/` is; Trae's Skills auto-discovery of drop-in files is unverified per an open upstream issue) instead of asserting uniform slash-invocability across all 20 targets.
- **Phase skills are directly slash-invocable again (`/spk-spec`, `/spk-plan`, ...)**: the composite `sdd` skill pack (one root `SKILL.md` + nested `sdd/phases/*.md` resource files) meant skill loaders like Claude Code — which only ever slash-invoke a top-level `<dir>/SKILL.md`, never a nested file — could only reach the whole workflow via `/sdd`, never an individual phase directly; `/spk.spec` etc. stopped being real commands the moment skills-first replaced the old per-command wrapper files, with no equivalent restored. Each phase is now its own independent top-level skill (`spk-<phase>/SKILL.md`, e.g. `spk-spec`, `spk-plan`, `spk-implement`), matching how Claude Code (and mattpocock/skills' own convention: one top-level directory per user-invoked skill) actually resolves slash commands. The `sdd` overview skill is kept as a lightweight entry point for when the phase isn't obvious from the request. New `agents.LegacySkillPhasePaths` lets `doctor` flag and `refresh`/`cleanup-agents` remove the superseded nested layout.
- **`doctor`/`refresh`/`cleanup-agents` now clean up pre-skills-first `/spk.*` per-command wrapper files** (e.g. `.claude/commands/spk.spec.md`, `.codex/prompts/spk.spec.md`, `.opencode/commands/spk.spec.md`, `.cursor/rules/spk-spec.mdc`), not just the older pre-rename `/speckeep.*` ones. `LegacyPrefixPaths` only ever matched the `speckeep.` prefix; anyone upgrading a workspace generated before the skills-first migration landed (one file per command per target) had those files silently ignored by every cleanup path — `doctor` never flagged them and `refresh`/`cleanup-agents` never removed them, even though the composite `sdd` skill pack fully supersedes them. New `agents.LegacyCommandWrapperPaths` covers the `spk.` prefix era; `doctor` reports it with an accurate "superseded by the sdd skill pack" message instead of the misleading "rename to /spk.\*" text that only applies to the older prefix.

### Changed

- **Agent-target maintenance tiers documented** (`docs/{en,ru}/agents.md`): all 20 targets stay generated the same way (no code/behavior change), but docs now split them into Tier 1 (`claude`, `cursor`, `codex`, `copilot`, `windsurf`, `opencode` — maintained-first) and Tier 2 (everything else — best-effort/community, fixed on report). README links to the tier section next to the adapter list.
- **Skill packs are self-contained**: generated per-phase skill files (`<target>/skills/sdd/phases/<phase>.md`) now inline the canonical prompt body directly instead of pointing at `.speckeep/templates/prompts/<phase>.md`. A skill-driven agent gets full phase instructions from one read; the canonical prompt file remains the single authored source and is still referenced for traceability/sync. New `templates.PromptContent(lang, name)` embeds the prompt body at render time.
- **Lifecycle (`inferLifecycle`)**: a feature with `tasks.md` present no longer requires `plan.md` to reach `implement`/`archive` (express mode); the default chain still suggests `plan` first when both are absent.
- **Agent distribution becomes skills-first**: per-command wrappers for all target tools are replaced by one composable `sdd` skill pack per target; `init`/`add-agent`/`refresh` write skills only.
- **Install docs (EN/RU)**: README defaults to `main` script install, adds brew/scoop/`go install` rows and `self check`/`self upgrade`; a new CI section documents the GitHub Action.
- **Docs (EN/RU)**: README, CLI reference, workflow, architecture, agents, and MVP cover propose, import, express lane, converge, guard, compact archive, skills-first adapters, and the removed skills-management commands. `plan.md` template and prompts no longer require a `data-model.md` no-change stub.
- **Prompts (EN/RU)**: `plan`/`tasks` prompts document the express lane and one-shot propose; `agents-snippet.md` command list includes `/spk.propose` and `/spk.converge`.

### Testing

- Added `go test -race ./...` as the local verification baseline for the release; the full suite runs race-clean. New coverage for: `self check`/`self upgrade` (checksum mismatch keeps the old binary), propose readiness, express-mode lifecycle, converge loop, guard (including missing-Proof detection), compact archive roundtrip, and openspec/speckit import.

## [v0.8.1] - 2026-08-13

### Fixed

- **`speckeep archive` now respects the `workflow.verify` gate**: `verify.md` is no longer hard-required for archiving — when verify is `optional` (the default), a feature with all tasks complete can be archived without a verify report; a persisted `verify.md` with status ≠ `pass` still vetoes the archive, and `workflow.verify: required` keeps the mandatory pre-archive gate. The generated `summary.md` no longer references a missing `verify.md` (it reports `verify: skipped (optional)`).
- **Archive tests**: added coverage for the optional-verify path (`archive` succeeds without `verify.md`), the `required` mode (`verify.md` must exist), and the non-pass veto (`verify.md` with status `concerns` blocks archiving).

## [v0.8.0] - 2026-08-12

### Added

- **`workflow.verify` config (`optional|required`, default `optional`)**: the `verify` phase is now an optional on-demand audit. Archive is CLI-only and allowed once the feature is deterministically proven (every `[x]` task in `tasks.md` has a `Proof:` entry) or after `verify: pass`. A persisted `verify.md` with status ≠ `pass` vetoes archive. Only `required` mode enforces a passing verify report before archive.
- **Prompt↔CLI consistency tests**: template references from `templates/prompts/*.md` are resolved against the embedded templates (no dead pointers); the `Ready for:`/`Return to:` final lines of the phase prompts are verified against the CLI state machine; and the single-source contract between the repo `AGENTS.md` and `agents-snippet.md` (canonical end block, verify gate policy, phase chain, branch-first, `workflow.verify`) is enforced.

### Changed

- **Traceability moved from code markers to `Proof:` entries in `tasks.md`**: inline `@sk-task` / `@sk-test` / `@ds-*` annotations are deprecated and no longer read. Completed tasks (`[x]`) must carry at least one `Proof:` line (`Proof: <kind> <path> [<anchor>]`, `kind` = `code|test|docs|chore`) directly below the checkbox. New enforcement: a checked task without `Proof:` fails `speckeep check`, `speckeep archive`, and `speckeep doctor` traceability checks.
- **`speckeep trace` rewritten**: now parses `Proof:` entries from `tasks.md` instead of scanning source files. Reports orphaned/duplicate/missing proof, missing files, and warns on missing anchors. `--tests` filters to `kind = test` entries. Legacy marker scanning removed.
- **`speckeep doctor`**: added deprecation warning for stray `@sk-task`/`@sk-test`/`@ds-*` markers found in source code (they are ignored, not read); orphaned/missing `Proof:` entries are hardened errors.
- **`speckeep refresh`**: removed `--rewrite-trace` and the `@ds-* → @sk-*` annotation rewrite logic.
- **Templates (EN/RU)**: `constitution.md` Definition of Done, `tasks.md`, `agents-snippet.md`, and `implement`/`verify` prompts updated to the `Proof:` model; workflow chain in prompts/snippets is now `constitution → spec → [inspect] → plan → tasks → implement → archive` with `verify` as an optional audit.
- **Prompt engineering pass (EN/RU)**: agent prompts now respect the `workflow.verify` mode when choosing the final `Ready for:` line (`required` → `/spk.verify`, `optional` → `speckeep archive`); mandatory Self-Check checklists added to `plan`, `tasks`, and `inspect` prompts (previously only `spec` had one); compact Given/When/Then example added to the `spec` prompt; persona roles added to `constitution`, `hotfix`, `rollback`, `scope`, `recap`, `repo-map`, and `handoff` prompts; a global escalation rule added to `agents-snippet.md` (stop with a precise reason instead of inventing a pass or a next step).
- **Legacy trace markers fully removed from generated guidance (EN/RU)**: templates (`agents-snippet.md`, `implement`, `tasks`, `constitution` prompts) and docs no longer mention `@sk-task`/`@sk-test`/`@ds-*` — fresh workspaces contain zero marker references, so `speckeep doctor` no longer flags its own generated AGENTS.md. `trace`/`doctor` continue to detect stray markers in pre-existing user code.
- **Docs (EN/RU)**: glossary, workflow, cli, examples, architecture, README, and MVP updated to the `Proof:` model and optional-verify semantics.
- **Prompt polish round 2 (EN/RU)**: `workflowChainHint` in `agents/files.go` aligned with the template chain (archive CLI-only, `[inspect, optional]`, verify on-demand); repo-map-first rule moved to the top of `agents-snippet.md` core rules (primacy); phase prompts (`spec`, `plan`, `tasks`, `inspect`, `implement`, `verify`) now carry an inline end-block format sample instead of referencing AGENTS.md; `hotfix` and `handoff` final lines resolve against `workflow.verify`; `repo-map` final line is now concrete (`Ready for: /spk.implement <slug>`) instead of the `<next phase>` placeholder; duplicate map-decision bullet removed from `implement` (RU).
- **Prompt engineering round 3 (EN/RU)**: the `verify` prompt gained a mandatory Self-Check tying the overall verdict to the acceptance-criteria matrix (evidence per row, `pass` only on confirmed evidence, `blocked` states the required refinement); cross-phase rules (canonical end block shape, verify gate policy) centralized once in `agents-snippet.md` and referenced by name from phase prompts; all self-checks (`spec`, `inspect`, `plan`, `tasks`, `verify`) gained a 2-round fix limit before stop; `spec`/`plan`/`tasks` gained size caps; inline `DEC-*`, task-row, and Surface-Map examples added; `challenge` and `scope` explicitly separated from `inspect` (findings/inventory only, no `pass|concerns|blocked` verdict); duplicated verify-policy and constitution-resolution pointers deduplicated; `/spk.handoff`, `/spk.scope`, and `/spk.hotfix` added to the snippet command list; repo `AGENTS.md` now documents `agents-snippet.md` as the single source of truth.

### Fixed

- **Doctor: false positives and uninitialized-project noise** — `speckeep doctor` on an uninitialized directory now fails with a single actionable message (run `speckeep init`) instead of 20+ misleading findings; markdown files are excluded from stray-marker scanning (docs legitimately describe the deprecated markers, so AGENTS.md was self-flagging); the deprecated-command check no longer matches the `.speckeep/speckeep.yaml` config path; per-slug "no safe migrations were needed" notices no longer surface as `connect` warnings.

## [v0.7.1] - 2026-07-08

### Fixed

- **Install scripts: stale versions, fragile `--version` check, legacy `draftspec` references**:
  - `scripts/install.sh`: example versions updated from `v0.5.1` to `v0.7.0`
  - `scripts/install.ps1`: `--version` call wrapped in try/catch — no longer crashes on success if the binary fails to run after install; `-AddToPath` flag inverted to default-on (`-NoPath` to opt out) — speckeep now automatically added to User PATH
  - `run-speckeep.ps1` / `run-speckeep.sh`: removed legacy `DRAFTSPEC_BIN` env var and `draftspec` binary fallbacks
  - `doctor`: removed `DRAFTSPEC_BIN` / `draftspec` checks from `speckeepEntrypointWarning`

## [v0.7.0] - 2026-07-07

### Changed

- **Agent slash commands shortened: `/speckeep.*` → `/spk.*`**:
  - All agent file paths renamed (e.g. `.claude/commands/speckeep.inspect.md` → `.claude/commands/spk.inspect.md`)
  - All adapter implementations updated (Claude, Codex, Copilot, Cursor, Kilocode, OpenCode, Roocode, Trae, Windsurf, Aider)
  - All prompt templates (EN/RU) for every phase: constitution, spec, inspect, plan, tasks, implement, verify, handoff, hotfix, rollback
  - CLI output: root help, `check`, `dashboard`, `demo`, `explore`, `init`, `status`, `archive`
  - README (EN/RU) and CLI docs (EN/RU) updated
  - `agents-snippet.md` simplified — removed the "⚠️ prefix is speckeep with a p" warning since `/spk` is unambiguous
  - `LegacyPrefixPaths()` function in `agents/files.go` enables discovery of stale `speckeep.*` artifacts
  - `doctor` warns about remaining old-prefix agent files
  - `refresh` auto-removes old-prefix files and regenerates with `/spk.*` naming
  - `CleanupAgents` also removes orphaned old-prefix artifacts

- **`speckeep init` now syncs skills manifest and `.gitignore`** — previously only `refresh` handled this; init was missing the skills setup step

- **Doctor: stronger deprecated command detection** — `/speckeep.*` detection now catches any remaining old-style references (was limited to `/speckeep.archive`)

### Fixed

- **Init: missing skills bootstrap** — `Initialize` now calls `syncSkillsManifest` and `syncSkillsGitignore`, matching `refresh` behavior

## [v0.6.0] - 2026-06-28

### Added

- **Templates: new spec/plan sections**:
  - `spec.md` — `## Dependencies` section for cross-spec and external reference linking
  - `plan.md` — `## Performance Budget` section for latency/memory/allocation limits
  - `agents-snippet.md` — `recap` and `challenge` commands added to command list
  - quality bar merged into `## Done` checklist
  - prompts optimized: redundant "don't invent" removed from per-phase prompts (now lives in agents-snippet only)
  - spec prompt requires explicit AC section before writing acceptance criteria
- **Base roles**: added base role guidance to system prompt templates (en/ru)

### Changed

- **Checks package refactored**: `checks.go` (1375 lines) split into 8 focused files:
  - `check_constitution.go`, `check_spec.go`, `check_inspect.go`, `check_plan.go`, `check_tasks.go`, `check_implement.go`, `check_verify.go`, `check_archive.go`
  - `check_helpers.go` — common path resolution, heading checks, pattern matching
  - `checks.go` — type definitions, constants, regex patterns, `CheckResult` methods, `checkConstitutionLanguagePolicy`
  - all methods and types preserved; `go build`, `go test`, `go vet` clean
- **Lifecycle: archive only after `StatusPass`**:
  - `inferLifecycle` now separates `concerns` from `pass` — only `StatusPass` leads to `ReadyFor = "archive"`
  - `CheckArchiveReady` only accepts `StatusPass` (was `StatusPass` or `StatusConcerns`)
  - unused imports cleaned up across all check files

### Fixed

- **Agent command typo**: agents-snippet now spells `speckeep` (with **p**), not `speckeek` (with **k**)
- **Install scripts**: PowerShell detection, bash compatibility, v0.5.1 download URLs

### Documentation

- README.md / README.ru.md: updated prompts, commands, and workflow guidance

## [v0.5.1] - 2026-06-19

### Changed

- **Agent templates (`agents-snippet.md`) — repository map rule strengthened**:
  - added `⚠️ CRITICAL` prefix and explicit `DO NOT use ls/find/glob` prohibition
  - rule is now an unconditional imperative (was conditional "if REPOSITORY_MAP.md exists")
  - rationale included: saves tokens and maintains workflow discipline
  - applied to both EN and RU templates

## [v0.5.0] - 2026-06-01

### Added

- **`context.Context` + Service interfaces across all internal packages**:
  - all I/O-bound functions now accept `context.Context` as the first parameter
  - `Service` interfaces introduced for `config`, `gitutil`, `trace`, `skills`, `specs`, `workflow`, `doctor`, `status` — enables clean test mocking
  - `exec.Command` replaced with `exec.CommandContext` in `gitutil` for cancellation support
  - all top-level Cobra handlers pass `context.Background()`
- **Sentinel errors** across the entire internal package surface:
  - defined `ErrUnsupportedTarget`, `ErrUnsupportedShell`, `ErrSpecNotFound`, `ErrNotInitialized`, `ErrSlugEmpty`, `ErrVerifyMissing`, `ErrInputEmpty`, `ErrSlugInvalid`, `ErrSpecExists`, `ErrGitRefRequired`, `ErrSkillExists`, `ErrUnsupportedSrc`, `ErrManifestVersion`, `ErrCheckoutNotFound`
  - all support `errors.Is` / `errors.As` wrapping
- **New `/speckeep.repo-map` command**:
  - dedicated command definition and prompt template (en/ru)
  - agents-snippet now references repo-map with its own trigger checklist

### Changed

- **Go 1.26 migration** (`go 1.23.5` → `go 1.26`):
  - removed `GOROOT`-probe fallbacks used with older Go install layouts
  - removed deprecated `sort` import aliases
  - removed unused `service.go` shim (replaced by proper Service interfaces)
  - cleaned up stale `go.sum` entries
  - `go build`, `go vet`, `go test ./...` pass cleanly on Go 1.26
  - CI uses `go-version-file: go.mod` — auto-picks Go 1.26
- **Project package decomposed**: `AddAgents`, `RemoveAgents`, `ListAgents`, `CleanupAgents` extracted from `init.go` into `project/agents.go`
- **Agent prompt templates refined** (all phases):
  - handoff, hotfix, scope, inspect, and verify prompts tightened
  - hotfix now requires a short summary block (`Slug`, `Status`, `Artifacts`, `Blockers`)
  - implement prompt streamlined (removed redundant per-task bullet)
  - agents-snippet end block clarified: `speckeep archive` only after `verify: pass` (was ambiguous "when done")

### Fixed

- Agents no longer suggest `speckeep archive` immediately after implement — the end block rule now explicitly says `only after verify: pass`

### Documentation

- README, README.ru: Go 1.26+ requirement noted in Development section
- docs/en/index.md, docs/ru/index.md: Go 1.26+ noted

## [v0.4.0] - 2026-05-14

### Added

- New `opencode` agent target support:
  - generates speckeep workflow wrappers under `.opencode/commands/`
  - included in agent target normalization, refresh/cleanup flows, skill installation paths, CLI help text, and EN/RU docs
  - OpenCode now participates in project-local skills installation under `.opencode/skills/<id>`
- New skill checkout recovery command:
  - `speckeep skills-restore [path]`
  - grouped subcommand: `speckeep skills restore [path]`
  - restores missing git-backed `.speckeep/skills/checkouts/<id>` from skills manifest metadata (`location` + pinned `ref`)

### Changed

- Lean feature artifact layout is now the default for generated guidance and readiness checks:
  - canonical active artifacts now center on `spec.md`, optional `inspect.md`, `plan.md`, `tasks.md`, `data-model.md`, `contracts/`, and `verify.md`
  - generated prompts no longer require legacy digest artifacts such as `summary.md`, `spec.digest.md`, or `plan.digest.md`
  - `tasks.md` now carries an explicit `Implementation Context` section as the main operational bridge for `implement` and `verify`
  - `refresh` and new workspaces treat old summary/digest files as legacy optional artifacts rather than canonical defaults
- Legacy digest artifacts are now effectively retired from the default workflow:
  - `summary.md`, `spec.digest.md`, and `plan.digest.md` are no longer part of the canonical generated artifact set
  - readiness checks and generated guidance no longer depend on `*.digest` files
  - existing repositories may keep old digest files temporarily, but speckeep no longer treats them as required operational inputs
- Skills lifecycle is now more self-healing and explicit:
  - `install-skills` auto-rehydrates missing git-backed checkouts from `.speckeep/skills/manifest.yaml` before installing into agent folders
  - `add-skill`, `sync-skills`, and `refresh` now maintain a managed root `.gitignore` block for `.speckeep/skills/checkouts/`
  - README and CLI docs now document checkout caching, restore flow, and managed `.gitignore` behavior
- Traceability guidance is now stricter and more language-aware across constitutions, prompts, workflow docs, CLI docs, and examples:
  - namespaced `@sk-task <slug>#<TASK_ID>` / `@sk-test <slug>#<TASK_ID>` guidance is now reinforced throughout the docs and generated guidance
  - placement rules now explicitly forbid file-level/package-level markers and include language-specific examples (Go, Python, JS/TS, Java, C#/.NET, C/C++, Shell, SQL)
  - if multiple tests verify the same task, trace markers are now required on each such test/case
- `opencode` and `windsurf` wrappers now emphasize trace-marker placement more strongly for implement flows

## [v0.3.1] - 2026-05-12

### Changed

- Agent phase prompts now resolve constitution context more reliably:
  - when `.speckeep/constitution.summary.md` exists, agents are instructed to prefer it over the full constitution file
  - this guidance is now reinforced both in generated phase prompts and in agent-target wrappers
- Next-step guidance after each phase is now stricter and more explicit:
  - `spec` now requires a final `Ready for:` / `Готово к:` line pointing to either `inspect` or `plan`
  - `inspect` now distinguishes pass/concerns vs blocked outcomes, returning to `spec` when refinement is required
  - generated wrappers for Codex, Windsurf, Trae, and other targets now emphasize preserving the exact final next-command line from the prompt
- Trae adapter generation now matches the per-command wrapper model used by other agent targets:
  - generated workflow files now live under `.trae/rules/`
  - Trae no longer relies on a single aggregated `.trae/project_rules.md`

### Fixed

- Reduced cases where agents missed `.speckeep/constitution.summary.md` and read only the adjacent constitution file instead
- Reduced cases where agents completed a phase response without surfacing the next command for the user

## [v0.3.0] - 2026-05-07

### Added

- Repository map guidance tightened in generated agent instructions:
  - agents should read `REPOSITORY_MAP.md` before broad file discovery when it exists
  - implement now carries an explicit `Map update: yes|no` decision
  - `/speckeep.repo-map` remains the canonical way to refresh repository navigation notes

### Changed

- Archive is now CLI-first after verification:
  - agent-facing workflow ends at `verify`
  - successful verify now points to `speckeep archive <slug> .` instead of `/speckeep.archive <slug>`
  - generated agent wrappers no longer include an `archive` phase prompt
- Default feature storage layout is now nested under `specs/`:
  - active feature packages default to `specs/active/<slug>/`
  - archived snapshots default to `specs/archived/<slug>/<YYYY-MM-DD>/`
  - docs, examples, demo assets, and generated agent guidance now consistently reflect the new defaults
- `refresh` now auto-migrates the legacy default layout `specs/` + `archive/` to `specs/active/` + `specs/archived/` when paths were not explicitly customized
- `refresh` now removes deprecated archive-managed artifacts automatically:
  - legacy `.speckeep/templates/prompts/archive.md`
  - legacy agent wrapper files such as `speckeep.archive.md` / `speckeep-archive.mdc`
- `doctor` now treats archive as CLI-only operational follow-up rather than an agent prompt dependency

### Fixed

- Workspace health/reporting consistency around deprecated archive artifacts:
  - `doctor` warns when old `/speckeep.archive` guidance or legacy archive wrappers remain in the workspace
  - `doctor` warns when a workspace still uses the legacy default layout or a mixed old/new layout
  - `refresh` and generated assets stay aligned after the archive prompt removal

## [v0.2.0] - 2026-04-28

### Added

- Skills subsystem under `.speckeep/skills/manifest.yaml` with CLI commands:
  - `speckeep add-skill`, `speckeep list-skills`, `speckeep remove-skill`
  - `speckeep install-skills`, `speckeep sync-skills`
  - grouped subcommands: `speckeep skills install`, `speckeep skills sync`
- Skill sources:
  - local directories via `--from-local`
  - git sources via `--from-git` with required pinned `--ref` (tag/commit)
- Git skill materialization:
  - clone + checkout into `.speckeep/skills/checkouts/<id>`
  - stored `resolved_commit` and `checkout_dir` in manifest entries
- Skills validation in `doctor` (manifest consistency, refs, local paths, checkout state)
- Skills section in managed speckeep block in `AGENTS.md`
- Sync path for skill artifacts (`refresh` + dedicated `sync-skills`)
- Skill installation/reconciliation into target agent folders:
  - `.codex/skills/<id>`
  - `.claude/skills/<id>`
  - `.kilocode/skills/<id>`
  - `.windsurf/skills/<id>`
  - `.trae/skills/<id>`
- Optional install skip flag for mutation commands:
  - `speckeep add-skill --no-install`
  - `speckeep remove-skill --no-install`
- Digest artifacts support for feature lifecycle (archive/doctor/templates integration)
- Traceability improvements:
  - slug-defined trace handling
  - updated trace scripts/templates and `trace` command behavior
- Expanded agent wrapper generation updates across adapters (Claude, Codex, Copilot, Cursor, Kilocode, Roocode, Windsurf, Aider, Trae)

### Changed

- Workflow chain now treats inspect as optional gate:
  - `constitution → spec → [inspect, optional] → plan → tasks → implement → verify → archive`
  - if inspect report exists, it must remain valid and non-blocking
- `add-skill`/`remove-skill` now auto-install/reconcile skills in target agent folders by default
- Prompt/template system optimized and reworked for both `en` and `ru`:
  - stricter output expectations and readiness behavior
  - updated prompt packs for `constitution/spec/inspect/plan/tasks/implement/verify/archive` and optional commands
  - updated agents snippets and embedded assets
- Workflow guidance tightened to reduce overhead and scope drift during execution
- Documentation updated (EN/RU): README and CLI docs for skills lifecycle, git pinning, install/sync commands, and optional inspect
- CLI/help/schema text updated to reflect optional inspect and new skills commands

### Fixed

- `doctor`: fixed handling of inactive specs and improved workspace findings robustness
- Workflow checks/state edge cases around inspect/implement/task readiness
- Agent command/rendering issues in wrappers and scripts for cross-agent consistency

### Changed

- Canonical feature artifact layout flattened from `specs/<slug>/plan/...` to `specs/<slug>/...` for `plan.md`, `tasks.md`, `data-model.md`, and `verify.md`; `contracts/` remains a dedicated subdirectory
- Added legacy fallback and safe migration support for existing `specs/<slug>/plan/` workspaces
- Documentation, prompts, templates, and examples updated to reflect the new artifact layout

## [v0.1.0] - 2026-04-16

### Added

- Initial release of the Speckeep CLI (specification-driven development kit for agents and humans)
- Canonical workspace under `.speckeep/` with file-based artifacts (specs, feature artifacts, reports, scripts, templates)
- Strict phase chain: `constitution → spec → inspect → plan → tasks → implement → verify → archive`
- Bilingual templates/prompts: English (`en`) and Russian (`ru`)
- Shell support: `sh` and `powershell`
- Core CLI:
  - `speckeep init`, `speckeep refresh`, `speckeep doctor`
  - `speckeep list-specs`, `speckeep show-spec`, `speckeep check`, `speckeep trace`
  - `speckeep feature`, `speckeep feature repair`, `speckeep features`, `speckeep migrate`
  - `speckeep export`, `speckeep demo`, `speckeep archive`, `speckeep list-archive`
- Managed agent integrations (generated wrapper files + prompts) for: Claude, Codex, Copilot, Cursor, Kilocode, Trae, Windsurf, Roocode, Aider
- Phase readiness scripts and internal CLI plumbing (`__internal`) to keep wrappers cheap and deterministic
- Stable IDs for traceability: `RQ-*`, `AC-*`, `DEC-*`, `T*` + acceptance coverage mapping (`AC-* -> T*`)
- Migration support from legacy `.draftspec/` workspace into `.speckeep/` (safe move/copy + path canonicalization)
- Extended `CheckInspectReady`: detects `[NEEDS CLARIFICATION]` markers, counts `RQ-*` IDs, warns on missing `## Assumptions` section, checks constitution language policy consistency
- Extended `CheckVerifyReady`, `CheckImplementReady`, `CheckTasksReady`: optional `summary.md` presence warning, `Touches:` file existence check, plan content validation (`DEC-*` IDs, `## Acceptance Approach`, `## Constitution Compliance`, AC alignment)
- Stricter verify report traceability: requires `## Checks` section with `task_state` and per-AC `acceptance_evidence` entries
- Package-level tests for `featurepaths` (17 tests) and `gitutil` (7 tests)
- Full workflow integration test (`TestFullWorkflowCycle`) covering the complete lifecycle from `init` through archive-readiness in a temporary directory

[0.1.0]: https://github.com/bzdvdn/speckeep/releases/tag/v0.1.0
[0.2.0]: https://github.com/bzdvdn/speckeep/releases/tag/v0.2.0
[0.3.0]: https://github.com/bzdvdn/speckeep/releases/tag/v0.3.0
[0.3.1]: https://github.com/bzdvdn/speckeep/releases/tag/v0.3.1
[0.4.0]: https://github.com/bzdvdn/speckeep/releases/tag/v0.4.0
[0.5.0]: https://github.com/bzdvdn/speckeep/releases/tag/v0.5.0
[0.5.1]: https://github.com/bzdvdn/speckeep/releases/tag/v0.5.1
[0.6.0]: https://github.com/bzdvdn/speckeep/releases/tag/v0.6.0
[0.7.0]: https://github.com/bzdvdn/speckeep/releases/tag/v0.7.0
[0.7.1]: https://github.com/bzdvdn/speckeep/releases/tag/v0.7.1
[0.8.0]: https://github.com/bzdvdn/speckeep/releases/tag/v0.8.0
[0.8.1]: https://github.com/bzdvdn/speckeep/releases/tag/v0.8.1
[1.0.0]: https://github.com/bzdvdn/speckeep/releases/tag/v1.0.0
[1.0.1]: https://github.com/bzdvdn/speckeep/releases/tag/v1.0.1
[1.0.2]: https://github.com/bzdvdn/speckeep/releases/tag/v1.0.2
[1.0.3]: https://github.com/bzdvdn/speckeep/releases/tag/v1.0.3
[1.1.0]: https://github.com/bzdvdn/speckeep/releases/tag/v1.1.0
[1.1.1]: https://github.com/bzdvdn/speckeep/releases/tag/v1.1.1
[1.2.0]: https://github.com/bzdvdn/speckeep/releases/tag/v1.2.0
[1.2.1]: https://github.com/bzdvdn/speckeep/releases/tag/v1.2.1
[1.2.2]: https://github.com/bzdvdn/speckeep/releases/tag/v1.2.2
[1.2.3]: https://github.com/bzdvdn/speckeep/releases/tag/v1.2.3
[1.3.0]: https://github.com/bzdvdn/speckeep/releases/tag/v1.3.0
[1.4.0]: https://github.com/bzdvdn/speckeep/releases/tag/v1.4.0
[1.4.1]: https://github.com/bzdvdn/speckeep/releases/tag/v1.4.1
[2.2.0]: https://github.com/bzdvdn/speckeep/compare/v2.1.0...v2.2.0
[2.1.0]: https://github.com/bzdvdn/speckeep/compare/v2.0.2...v2.1.0
[2.0.2]: https://github.com/bzdvdn/speckeep/compare/v2.0.1...v2.0.2
[2.0.1]: https://github.com/bzdvdn/speckeep/compare/v2.0.0...v2.0.1
[2.0.0]: https://github.com/bzdvdn/speckeep/compare/v1.4.1...v2.0.0
[unreleased]: https://github.com/bzdvdn/speckeep/compare/v2.2.0...HEAD
