# speckeep MVP

## Product statement

`speckeep` provides a minimal, file-based context system for software projects.

It helps development agents and humans work from the same project context:

- what the project is trying to do
- what a feature should do
- how the feature will be implemented
- what contracts and data models are required
- what rules are non-negotiable
- how development must be conducted
- what decisions are currently in effect
- which language generated docs and agent prompts should use

The product should feel lightweight, editable, and resilient.

SpecKeep should preserve traceability through compact, stable IDs instead of broader default context or extra summary layers.

## Non-goals

- no mandatory checkpoint flow
- no quickstart wizard
- no built-in approval process
- no AI orchestration embedded into the CLI

Managed generated artifacts should remain refreshable without touching authored feature state. `refresh` should update templates, scripts, config-derived values, project-local agent files, and the managed SpecKeep block in `AGENTS.md` while leaving `constitution`, `specs`, `plans`, and `archive` untouched.

## Workspace layout

```text
.speckeep/
  speckeep.yaml
  constitution.md
  constitution.summary.md  (generated, optional)
  glossary.md  (optional, created on demand via /spk-glossary)
  specs/
    <slug>/
      spec.md
      inspect.md
      summary.md
      hotfix.md
      plan/
        plan.md
        tasks.md
        data-model.md
        research.md
        contracts/
          api.md
          events.md
  archive/
    <slug>/
      <YYYY-MM-DD>/
      summary.md
      spec.md
      plan.md
      tasks.md
      data-model.md
      research.md
      contracts/
  templates/
    constitution.md
    spec.md
    plan.md
    tasks.md
    data-model.md
    inspect-report.md
    verify-report.md
    contracts/
      api.md
      events.md
    archive/
      summary.md
    agents-snippet.md
    prompts/
      constitution.md
      spec.md
      inspect.md
      plan.md
      tasks.md
      implement.md
      verify.md
      archive.md
      challenge.md
      handoff.md
      hotfix.md
      recap.md
      scope.md
      glossary.md
  scripts/
    run-speckeep.sh
    inspect-spec.sh
    trace.sh
    check-*.sh
AGENTS.md
.kilocode/
  workflows/
    speckeep-*.md
```

## Phase model

The intended agent workflow is strict:

1. `constitution`
2. `spec`
3. `inspect` (optional)
4. `plan` (opt-in for design-heavy work)
5. `tasks`
6. `implement`
7. `archive`

`inspect` and `verify` are optional on-demand audits (always available, skipped by default). `plan` is opt-in. The default lane is `/spk-do`: one `task.md` (Goal/AC/tasks/proof) and one pass, no `spec.md`/`plan.md`/`tasks.md`. `/spk-propose` is the package lane for multi-surface/risky work (spec + tasks, plus `data-model.md`/contracts when needed) and never writes `plan.md`.

Dependency rules:

- `constitution` can be created first
- `spec` depends on the constitution
- `inspect` depends on the constitution and one spec
- `plan` depends on the constitution and one spec; the persisted inspect report is optional
- `tasks` depends on the constitution and one spec (plus the plan when present)
- `implement` depends on the constitution and one task list
- `verify` (optional audit) depends on the constitution and one task list
- `archive` depends on one existing spec and archives the related feature artifacts; `completed` requires all `[x]` tasks to carry `Proof:` and the verify policy to pass, while non-completed statuses may archive incomplete work with an explicit reason

## Optional workflow commands

Available at any phase:

- `/spk-grill`: optional pre-flight — resolve the design tree and recommend `do` or `package`
- `/spk-research`: optional technical research — investigate a concrete unknown and write a cited `research.md`
- `/spk-diagnose`: optional bug diagnosis loop — reproduce, minimize, hypothesize, fix, regression-test
- `/spk-do`: default one-pass lane — one `task.md` (Goal/AC/tasks/proof) and one pass; package is only an escalation for multi-module, contract/data/security, cross-service, or unclear work
- `/spk-package`: package lane — multi-surface/risky idea → `spec.md` + `tasks.md` + implement (+ `data-model.md`/contracts when needed); `/spk-propose` and `/spk-spec` remain internal references
- `/spk-audit`: one independent audit skill — `intent`, `evidence`, `diff`, `loop`, `scope`, `challenge`; `inspect`/`verify`/`converge`/`challenge`/`scope` remain legacy aliases
- `/spk-handoff`: compact session handoff document for new sessions
- `/spk-hotfix`: emergency fix outside standard chain (≤3 files, known root cause)
- `/spk-recap`: project-level overview of all active features
- `/spk-module-context <path>`: document a module/app — the agent writes/refreshes `<path>/CONTEXT.md` (purpose, how it works, contracts, gotchas); `REPOSITORY_MAP.md` carries the `## Modules & Context` pointer index

## Language model

`speckeep init` supports compact language configuration:

Defaults:

- `default language`: `en`
- supported values: `en`, `ru`

Controls:

- `docs language`: generated project docs and templates
- `agent language`: generated prompts and inserted `AGENTS.md` guidance
- `comments language`: preferred code comment language
- `shell`: generated workflow script family (`sh` or `powershell`)

Language settings stored in `.speckeep/speckeep.yaml`.

## Token efficiency goals

SpecKeep should stay meaningfully lighter than SpecKit by default.

Design constraints for low token usage:

- phase prompts should be short and explicit
- each phase should read only one feature package at a time
- targeted code reading allowed when it removes downstream guesswork
- optional artifacts should stay optional
- readiness scripts enforce prerequisites instead of pushing work into model context
- patch existing files instead of regenerating large documents
- avoid loading unrelated feature plans, tasks, or contracts
- use `plan.md` (when present) or `spec.md` as tasks entrypoint
- use `tasks.md` as implement entrypoint

Lightweight guardrails:

- each phase defines `always load`, `load if needed`, `never load by default`
- `implement` stays task-scoped by default
- `verify` stays cheap by default, deepens only when explicitly requested
- helper scripts preferred over repeated prompt-time reasoning
- traceability through stable IDs instead of shared summary artifacts
- always-on context stays minimal: the full command reference and repo-map triggers are on-demand files, not part of `AGENTS.md`
- generated artifact sizes have enforced budgets (snippet, root router, per-phase skill scaffolding)

Recommended stable ID scheme:

- `RQ-*` for spec requirements
- `AC-*` for acceptance criteria
- `DEC-*` for plan decisions
- `DM-*` for data-model entities
- `API-*` for API contracts
- `EVT-*` for event contracts
- `T<phase>.<index>` for tasks

## Feature artifacts

Each feature keeps its phase artifacts under `specs/<slug>/`.

Required artifacts:

- `spec.md` — always
- `tasks.md` — for any feature that reaches implementation (or a `hotfix.md` for emergency fixes)
- `plan.md` — **opt-in**: write it only for real design work (architectural choices, migration/rollout, cross-service); small/medium low-risk features close from `spec.md` + `tasks.md`
- `data-model.md` — optional on-demand: create only when the feature actually changes data model/state/persistence; otherwise a `Data model: no change` note inside `plan.md` is enough
- `verify.md` (when verify is persisted)

Optional artifacts:

- `contracts/api.md` — when feature touches API boundaries
- `contracts/events.md` — when feature produces/consumes events
- `research.md` — only when genuine uncertainty exists

## Constitution workflow

`constitution` is agent-driven and strict.

Mandatory sections:

- `Purpose`
- `Core Principles`
- `Constraints`
- `Language Policy`
- `Development Workflow`
- `Governance`
- `Last Updated`

The constitution is authoritative over specs, plans, tasks, and implementation.

## Inspect workflow

`inspect` is agent-driven.

Inputs:

- `CONSTITUTION.md`
- `specs/<slug>/spec.md`
- optional feature artifacts when they exist (cheapest scope first)

Outputs:

- focused inspection report for one feature
- persisted inspect report at `specs/<slug>/inspect.md`
- explicit Given/When/Then acceptance criteria
- cheap checks for constitution↔spec, spec↔plan, plan↔tasks

## Verify workflow

`verify` is an **optional on-demand audit** (agent-driven).

Inputs:

- `CONSTITUTION.md`
- `specs/<slug>/tasks.md`
- optional spec, plan, data-model, contracts, targeted code

Outputs:

- verdict: `pass`, `concerns`, `blocked`
- compact by default, persisted when explicitly requested
- supports `--deep` mode for full implementation validation

The verify phase must:

- treat task list as entrypoint
- confirm completed task state against implementation evidence (`Proof:` entries in `tasks.md`)
- use `speckeep trace` as primary evidence (reads `Proof:` from `tasks.md`)
- prefer `concerns` over `pass` when evidence is partial
- a persisted `verify.md` with status ≠ `pass` vetoes `archive`

## Archive workflow

Archive is CLI-only. For local merge workflows, `speckeep finish <slug>` wraps the same archive with a `--no-ff` merge into the base branch and deletion of the local feature branch; `archive` remains the default for PR/manual merge and for deferred/abandoned features.

Inputs:

- `specs/<slug>/spec.md`
- optional feature artifacts

Outputs:

- `archive/<slug>/<YYYY-MM-DD>/summary.md`
- archived copies of spec and feature artifacts (default, move-based)
- `--compact`: only `summary.md` + `snapshot.sha` git pointer (branch, commit, file list) — the rest lives in git; restore uses `git show`
- both modes always write `changes.json` (file → task/AC attribution) and `trace-meta.json` (base pin) next to the snapshot
- supports `--restore` to reverse archive

## Traceability

`speckeep trace <slug> [path]` reads `Proof:` entries from `tasks.md` (no source-code scan; evidence is never recorded as inline source markers).

Provides verifiable traceability between:

- requirements (AC-*)
- tasks (T*)
- implementation (Proof entries in `tasks.md` — code/test/docs paths)
- actual change footprint (`Touches:` vs `git diff`), pinned by `trace init` and persisted as `changes.json` on archive

Change attribution is declarative rather than marker-based:

- `speckeep trace init <slug>` pins the branch base commit (`trace-meta.json`)
- `speckeep trace <slug> --files` maps changed files to tasks/ACs and reports drift (`Unmapped`, `Declared but not changed`)
- `speckeep trace --file <path>` answers "which spec/task changed this file" across active and archived features
- `speckeep trace rebuild --all` backfills `changes.json` for legacy archives

## CLI entrypoint contract

Generated workspaces include launcher script under `.speckeep/scripts/`:

- `run-speckeep.sh` for `sh`
- `run-speckeep.ps1` for `powershell`

Resolution order:

1. `SPECKEEP_BIN`
2. `speckeep` from `PATH`

## Spec workflow

`spec` is agent-driven.

Inputs:

- `CONSTITUTION.md`
- user request
- minimal repository context when needed

Supports:

- `--name <feature name>`
- `--slug <feature-slug>`
- `--branch <branch-name>`
- `--amend`: targeted edit mode

Output:

- `specs/<slug>/spec.md`
- work from `feature/<slug>` branch

Spec includes:

- `RQ-*` IDs for requirements
- `AC-*` IDs for acceptance criteria (Given/When/Then)
- `## Assumptions` section (mandatory)
- `## Success Criteria` with `SC-*` IDs (optional)
- `[NEEDS CLARIFICATION: ...]` inline markers

## Plan workflow

`plan` translates spec into technical design. It is opt-in: use it only when the feature needs design work; small/low-risk features skip it and go straight to `tasks`.

Inputs:

- `CONSTITUTION.md`
- `specs/<slug>/spec.md`
- `specs/<slug>/inspect.md` (optional)

Outputs:

- `specs/<slug>/plan.md`
- `specs/<slug>/data-model.md`
- optional contracts and research

Plan includes:

- `DEC-*` IDs for implementation decisions
- `## Constitution Compliance` section (mandatory)
- `## Incremental Delivery` with MVP and iterative expansion
- References to `AC-*` for acceptance-critical behavior

Supports `--update` for targeted edits without rewriting entire plan.

## Tasks workflow

`tasks` reads:

- `CONSTITUTION.md`
- `specs/<slug>/spec.md`
- `specs/<slug>/plan.md` when present (opt-in for design-heavy work)
- reads data-model/contracts only as needed

Must:

- produce concrete executable tasks
- group by implementation phase
- assign phase-scoped IDs (T1.1, T1.2, etc.)
- map each `AC-*` to at least one task
- include `## Surface Map` (MUST)
- include `Touches:` in each task (MUST)

## Implement workflow

`implement` reads:

- `CONSTITUTION.md`
- `specs/<slug>/tasks.md`
- reads spec/plan/data-model/contracts only as needed

Must:

- execute only unfinished tasks
- respect task order and phase structure
- update `tasks.md`
- emit progress updates
- report coverage in terms of completed task IDs and AC-* IDs
- allow in-place decomposition for active task only

## Converge workflow

`converge` is the **fast closing loop** (agent-driven + CLI):

- `speckeep converge <slug>` re-checks tasks, `Proof:` entries, touched surfaces, and `AC-*` coverage cheaply
- when gaps remain it exits with code 1; the agent appends `## Converge Follow-ups` tasks to `tasks.md` and re-runs until `converged` (hard stop after 2 fix rounds)
- lighter than verify: no report file, no verify template requirement

## Guard workflow

`speckeep guard` is the deterministic CI gate:

- exit 0 only when every active feature (or `--slug <slug>`) is archive-ready
- fails on open tasks, missing Proof, blocked inspect/verify, or branch mismatch
- `--json` for CI logs

## Module context workflow

`/spk-module-context` (companion to `/spk-repo-map`) keeps agents oriented in large multi-project repos without any machine-generated graphs:

- `/spk-repo-map` maintains `REPOSITORY_MAP.md`, including a `## Modules & Context` section: each top-level module/app → path, role, and its `CONTEXT.md` (or `(no context — run /spk-module-context <path>)`).
- `/spk-module-context <path>` has the agent read the folder and write/refresh `<path>/CONTEXT.md` with prose — Purpose, Responsibilities, How it works, Key files, Public contracts, Gotchas.
- Agents enter modules via their `CONTEXT.md` (and the repo map for the wider picture) instead of re-deriving architecture; `implement` suggests `/spk-module-context <path>` when a module is created or restructured.
- Anti-bloat: no auto-parsing, no generated index files; the agent gathers facts, `repo-map` carries the pointers.

## Status and dashboard

`speckeep check <slug>` shows:

- artifact presence
- inspect and verify verdict
- task progress
- next slash command
- readiness summary

`speckeep check --all` shows readiness table across all features.

`speckeep dashboard` provides visual dashboard of all active features.

## Repair and migration

`feature repair` and `migrate` are CLI-driven.

Safe repair scope:

- migrate legacy flat spec artifacts to `specs/<slug>/`
- migrate legacy inspect reports to `specs/<slug>/inspect.md`
- remove duplicate legacy copies when byte-identical
- stop with warning when canonical and legacy copies differ

`speckeep import <openspec|speckit>` migrates feature packages **from other spec
systems**:

- reads `openspec/changes/<slug>/` for OpenSpec (rebuilds `spec.md` RQ-*/AC-* from
  Requirement/Scenario blocks, `plan.md` from design.md, copies tasks.md best-effort)
- reads `specs/<slug>/` for Spec Kit (copies spec/plan/tasks)
- never overwrites existing speckeep features (reported as skipped)
- imported `tasks.md` should be regenerated via `/spk-tasks` to add `Touches:`,
  Surface Map, and Acceptance Coverage

## Doctor checks

`doctor` reports:

- missing required files (error)
- orphaned agent artifacts (warning)
- cross-spec ID collisions (warning)
- unfilled constitution placeholders (warning)
- branch name mismatches (warning)
- invalid `AC-*` references (warning)

## Configuration file

```yaml
version: 1

project:
  name: my-project
  constitution_file: CONSTITUTION.md

runtime:
  shell: sh

paths:
  specs_dir: specs
  archive_dir: archive
  templates_dir: .speckeep/templates
  scripts_dir: .speckeep/scripts

language:
  default: en
  docs: en
  agent: en
  comments: en

agents:
  update_agents_md: true
  agents_file: AGENTS.md
  targets: []

templates:
  spec: spec.md
  plan: plan.md
  tasks: tasks.md
  data_model: data-model.md
  contracts_api: contracts/api.md
  contracts_events: contracts/events.md
  archive_summary: archive/summary.md
  inspect_report: inspect.md
  verify_report: verify.md
  constitution: constitution.md
  agents_snippet: agents-snippet.md
  constitution_prompt: prompts/constitution.md
  spec_prompt: prompts/spec.md
  inspect_prompt: prompts/inspect.md
  plan_prompt: prompts/plan.md
  tasks_prompt: prompts/tasks.md
  implement_prompt: prompts/implement.md
  verify_prompt: prompts/verify.md
  archive_prompt: prompts/archive.md
  challenge_prompt: prompts/challenge.md
  handoff_prompt: prompts/handoff.md
  hotfix_prompt: prompts/hotfix.md
  recap_prompt: prompts/recap.md
  scope_prompt: prompts/scope.md

scripts:
  run_speckeep: run-speckeep.sh
  inspect_spec: inspect-spec.sh
  trace: trace.sh
  check_constitution: check-constitution.sh
  check_spec_ready: check-spec-ready.sh
  check_inspect_ready: check-inspect-ready.sh
  check_plan_ready: check-plan-ready.sh
  check_tasks_ready: check-tasks-ready.sh
  check_implement_ready: check-implement-ready.sh
  check_verify_ready: check-verify-ready.sh
  check_archive_ready: check-archive-ready.sh
  verify_task_state: verify-task-state.sh
  list_open_tasks: list-open-tasks.sh
  link_agents: link-agents.sh
  list_specs: list-specs.sh
  show_spec: show-spec.sh
```

`cleanup-agents` removes orphaned agent artifacts for disabled targets.

For PowerShell projects, use `.ps1` extensions instead of `.sh`.
