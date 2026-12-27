# CLI Reference

## Install

**npm is the recommended install path** — it ships the matching native binary for your OS/arch and avoids PATH surprises:

```bash
# Global install (current release: v2.2.0)
npm install -g speckeep@2.2.0

# Or run without a global install
npx speckeep@2.2.0 init my-project --lang en --agents claude
```

Linux/macOS via the native installer:

```bash
VERSION=v2.2.0
curl -fsSL "https://raw.githubusercontent.com/bzdvdn/speckeep/${VERSION}/scripts/install.sh" | bash -s -- --version "${VERSION}"
```

Windows (PowerShell):

```powershell
npm install -g speckeep@2.2.0

# Native alternative
$version="v2.2.0"
$env:SPECKEEP_VERSION=$version
powershell -ExecutionPolicy Bypass -c "iwr -useb https://raw.githubusercontent.com/bzdvdn/speckeep/$version/scripts/install.ps1 | iex"
```

To also add the native install directory to `PATH`:

- Linux: add `--add-to-path` or set `SPECKEEP_ADD_TO_PATH=1`
- Windows: set `$env:SPECKEEP_ADD_TO_PATH=1` or run the script with `-AddToPath`

**Updates:** `speckeep self upgrade` upgrades a native install in place. If you installed via npm, use `npm install -g speckeep@latest` instead.

## Upgrading

`speckeep self upgrade` (or `npm install -g speckeep@latest`) replaces the binary only. Phase prompts, templates, and generated skills live inside the project, so run `speckeep refresh .` after upgrading — otherwise the project keeps the old behavior.

This matters for **2.0**: the skill pack and prompt set changed (9 active skills, no legacy phase prompts). A project initialized with 1.x keeps the old prompts until refreshed. After `speckeep refresh .`, verify with:

```bash
ls .speckeep/templates/prompts
# audit.md constitution.md do.md glossary.md grill.md module-changes.md module-context.md package.md repo-map.md
```

`refresh` overwrites managed templates, so back up any local prompt edits first.

## Exit Codes

speckeep uses two exit codes:

| Code | Meaning |
|---|---|
| `0` | success; for a gate command, the check passed |
| `1` | error, invalid usage, or a failed gate |

Commands that work as CI gates:

| Command | Exits `1` when |
|---|---|
| `speckeep check <slug>` | the feature is blocked (missing artifacts or failed readiness checks) |
| `speckeep check --all` | any feature is blocked |
| `speckeep guard` | any active feature is not closeable (not archive-ready) |
| `speckeep converge <slug>` | gaps remain (open tasks, invalid `Proof:`, uncovered AC) |
| `speckeep archive` / `speckeep finish` | preconditions fail (open tasks, missing `Proof:`, verify veto, dirty worktree, merge conflict) |

Notes:

- `speckeep doctor` reports problems but exits `0`; act on its findings, not on the exit code.
- `speckeep self check` is read-only and exits `0`.
- Every other command exits `1` only on an actual error or invalid usage.
- With `--json`, gate commands keep the same exit codes and print the payload first, so CI can parse output and still rely on the status.

## Common Flags

- `--json` — machine-readable payload, compact by default (cheaper for agents).
- `--pretty` — indent that JSON for human reading; pipes to `jq` and CI are unaffected.

## Commands

### `speckeep init [path]`

Initializes a speckeep workspace in the target project.

Examples:

```bash
speckeep init
speckeep init my-project --lang en --shell sh
speckeep init my-project --lang en --shell sh --specs-root docs/specs
speckeep init my-project --lang en --shell sh --specs-dir .speckeep/specifications --archive-dir .speckeep/artifacts/archive --constitution-file docs/constitution.md
speckeep init my-project --docs-lang ru --agent-lang en --comments-lang en --shell powershell --agents claude --agents cursor
```

Important flags:

- `--git` initializes a Git repository when true; default is enabled
- `--lang` sets the base language; default is `en`
- `--shell` selects the generated workflow script family; required: `sh` or `powershell`
- `--specs-root` sets the specs root: `<root>/active` for features and `<root>/archived` for the archive (recommended for custom layouts)
- `--specs-dir` overrides the **exact** active specs directory (advanced)
- `--archive-dir` overrides the **exact** archive directory (advanced)
- `--constitution-file` overrides the constitution file path (advanced)
- `--docs-lang` sets the generated documentation language
- `--agent-lang` sets the agent reply language (prompts, rules and generated skills stay English)
- `--comments-lang` records the preferred code comment language
- `--agents` generates project-local agent command files

When the target directory already contains modules (a folder with `go.mod`, `package.json`, `pyproject.toml`, `Cargo.toml`, `pom.xml`, `build.gradle` or `*.csproj`), `init` suggests `/spk-module-context <path>` for up to three of them.

### `speckeep refresh [path]`

Refreshes only speckeep-managed generated artifacts in an existing project.

This command updates:

- `.speckeep/speckeep.yaml`
- `.speckeep/templates/**`
- `.speckeep/scripts/**`
- project-local agent skill packs
- the managed speckeep guidance block inside `AGENTS.md`

This command does not update:

- the constitution file (`project.constitution_file`, default: `CONSTITUTION.md`)
- contents under `specs_dir/**` (but it can safely move the directory with `--specs-root` or exact `--specs-dir`)
- contents under `specs_dir/<slug>/plan/**`
- contents under `archive_dir/**` (but it can safely move the directory with `--specs-root` or exact `--archive-dir`)

Lean artifact layout is now the default for generated guidance and readiness checks. Existing feature packages may still contain legacy `summary.md`, `spec.digest.md`, or `plan.digest.md`, but refresh no longer requires them and new workspaces do not depend on them.

Examples:

```bash
speckeep refresh my-project
speckeep refresh my-project --shell powershell --agents claude --dry-run
speckeep refresh my-project --agent-lang ru --json
```

Important flags:

- `--lang`, `--docs-lang`, `--agent-lang`, `--comments-lang` override the existing configured languages
- `--shell` overrides the generated workflow script family
- `--constitution-file` overrides the configured constitution file path (and safely moves the existing file when possible)
- `--specs-root` sets `<root>/active` + `<root>/archived` and safely moves the existing directories when possible
- `--specs-dir` overrides `paths.specs_dir` exactly (and safely moves the existing specs directory when possible)
- `--archive-dir` overrides `paths.archive_dir` exactly (and safely moves the existing archive directory when possible)
- `--agents` overrides enabled project-local agent targets
- `--dry-run` reports pending managed changes without writing them
- `--json` outputs the refresh result as JSON

### `speckeep add-agent [path]`

Adds one or more agent targets to an existing speckeep project.

```bash
speckeep add-agent my-project --agents claude --agents codex
```

### `speckeep list-agents [path]`

Lists enabled agent targets from `.speckeep/speckeep.yaml`.

### `speckeep remove-agent [path]`

Disables one or more agent targets and removes their generated files.

### `speckeep cleanup-agents [path]`

Removes orphaned agent artifacts that no longer match enabled targets in config.

## Migrating Existing Feature Packages

If your active feature folders still contain `summary.md`, `spec.digest.md`, or `plan.digest.md`:

- you can keep them temporarily; current prompts and checks ignore them by default
- treat the card (`do.md`) as the default unit; `spec.md` + `tasks.md` belong to the package lane
- move the important recap material into `tasks.md` `## Implementation Context`
- keep `.speckeep/constitution.summary.md` as the compact policy layer
- run `speckeep refresh . --dry-run` first to preview managed guidance changes before normalizing older feature packages

### Completed archives now require proof

Since 1.4.1 a `completed` archive is strictly gated: no open tasks, a valid `Proof:` on every `[x]` task, and the verify policy. A `Proof:` that points to a missing file is rejected. If an older feature has no usable evidence, either add `Proof:` lines or park it with a non-completed status and a reason:

```bash
speckeep archive legacy-feature . --status deferred --reason "pre-1.4 work without proof"
```

### `speckeep doctor [path]`

Checks workspace health.

`doctor` reports a project-pinned `.speckeep/bin/speckeep` but does not execute it (a health check must not run repository code). Absence is not a finding; only the **global** binary's version is read, and a global 1.x is a warning because it shadows v2.

`doctor` reports:

- `error` for missing required files or invalid config values
- `warning` for orphaned agent artifacts still present on disk
- `warning` for non-standard Git branch names
- `ok` when the workspace is healthy

Use `--json` for machine-readable output in automation and CI.

`doctor` warns when an archived `summary.md` has no `goal:` (the close becomes unreadable), and reports bundle inconsistencies: a module with `module-context/changelog/` but no `module-context/context.md` (including a legacy `CONTEXT.md` kept next to new history), and a `changelogs/` directory, which `speckeep log` does not read.

### `speckeep dashboard [path]`

Displays a visual dashboard of all active features in the project.

The dashboard includes:

- Feature slug
- Current workflow phase
- Implementation progress percentage
- Status (READY/BLOCKED)
- Current Git branch (with `!!` warning if there is a mismatch with the feature slug)

Options:

- `--all` — include archived features
- `--archived` — show only archived features
- `--json` — machine-readable output

```bash
speckeep dashboard
speckeep dashboard --all
speckeep dashboard --archived --json
```

### `speckeep feature <slug> [path]`

Shows a detailed workflow view for one feature.

The text view includes:

- current phase and `ready_for`
- card presence alongside the package artifacts
- inspect and verify status when reports exist
- task progress when `tasks.md` exists
- grouped workflow findings
- a short `focus` hint for the next likely action

`ready_for` is the internal next step (`implement`, `verify`, `archive`); `speckeep check` maps it to the command to run (`/spk-do`, `/spk-audit evidence`, `speckeep archive`).

Use `--json` to return structured state plus feature-local findings.

### `speckeep feature repair <slug> [path]`

Repairs safe feature-local speckeep issues.

Current repair scope includes:

- migrating flat spec artifacts (`specs/<slug>.md`) to the canonical directory layout (`specs/active/<slug>/spec.md`)
- migrating plan artifacts from the old `plans/<slug>/` layout to `specs/active/<slug>/`

Use `--dry-run` to preview changes and `--json` for structured output.

### `speckeep status <slug> [path]`

Compact state for one feature: current phase, `ready_for`, blocked flag, artifact presence, task counts, and the next slash command. This is the cheapest way to resume a session: the card or `tasks.md` tells you where to continue, and `/spk-do` picks up from the first open task.

`--next` prints one JSON line for scripts and agents: `{"slug","phase","open","next","blocked","blockers"}`. `blockers` holds `check` error messages and the branch mismatch; on `blocked` the command exits 1 but still prints the line. `--brief` prints one human line instead of panels: `slug  phase  done/total  next: …`.

```bash
speckeep status export-report
speckeep status export-report --brief
speckeep status export-report --json
speckeep status export-report --next --json
```

### `speckeep features [path]`

Lists workflow status across all discovered features.

The text view summarizes:

- phase and `ready_for`
- card presence alongside package artifacts
- inspect and verify verdicts
- task progress
- grouped issue counts
- artifact presence

Use `--json` for machine-readable output.

### `speckeep migrate [archive-layout|module-layout] [path]`

Runs safe project-wide speckeep migrations.

Current migration scope focuses on canonicalizing legacy inspect report paths across the project. `--module-layout` moves legacy `.agent/` module bundles to `module-context/` and never merges into an existing `module-context/` (it reports the conflict). `--archive-layout` switches to a single-purpose migration: every legacy `<slug>/<date>` snapshot moves to `<date>/<slug>`, an existing canonical snapshot is never overwritten (a collision gets a `-HHMMSS` directory), and empty slug directories are removed. `--dry-run` prints the moves without touching files.

```bash
speckeep migrate archive-layout --dry-run
speckeep migrate archive-layout
speckeep migrate module-layout --dry-run
```

### `speckeep list-specs [path]`

Lists spec slugs from `specs_dir/` (default: `specs/active/`).

### `speckeep show-spec <name> [path]`

Prints one spec file by slug.

### `speckeep check <slug> [path]`

Shows feature readiness and the exact next action for one feature.

Output includes artifact presence, inspect and verify verdict, task progress, the exact next slash command, and a compact structured-check summary when phase-specific readiness checks produce categorized findings. A package spec with no `Context:` header gets `context_manifest_missing`; a header that names a `module-context/context.md` (or legacy `.agent/context.md` / `CONTEXT.md`) that no longer exists gets `context_reference_missing`. A `docs_sync_missing` warning appears when `Touches:` covers entrypoints (`cmd/`, `migrations/`, `deploy/`, `main.py`, `Dockerfile`, `package.json`, ...) but neither `README.md`, `REPOSITORY_MAP.md`, nor `docs/` is touched.

For a package the progress shows phases (`0/20 done (20 open) · 4 phases`), and at 10+ tasks a hint states that the task count is not a limit and splitting is only about independent deliverables.

Use `--all` to check every feature in one table. Exits with code 1 when any feature is blocked.
Use `--json` for machine-readable output suitable for CI, including `check_summary` and `check_findings` when available.

```bash
speckeep check export-report
speckeep check export-report my-project --json
speckeep check my-project --all
speckeep check my-project --all --json
```

### `speckeep context <slug> [path]`

Shows the estimated context budget for one feature: how many tokens each artifact contributes (constitution summary, spec, card, inspect, plan, tasks, data model, verify), the total, and a warning above the 16000-token budget. A card feature reports its tasks once, through the card row. Use it to catch an oversized spec or an over-detailed plan before it costs tokens in every session.

`--session` estimates what one agent session loads: the always-on `AGENTS.md` block, `constitution.summary.md`, `rules.md` reference, the lane prompt, `REPOSITORY_MAP.md`, glossary, touched module contexts and newest history fragments, and the feature card/spec. `--check` exits 1 when the estimate exceeds `--max-tokens` (default 16000), so CI can enforce a token budget.

```bash
speckeep context export-report
speckeep context export-report --session
speckeep context export-report --session --check
speckeep context export-report --json
speckeep context --project .            # always-on block + startup pack + prompt footprint
speckeep context --project . --json
```

`--project` is the comparison view: it reports the managed `AGENTS.md` block, `constitution.summary.md`, the startup pack per lane (always-on + lane prompt; rules load on demand), `.speckeep/rules.md`, `commands.md`, and every prompt, in bytes and rough tokens. Use it to prove the workspace footprint before and after a change.

### `speckeep trace [slug] [path]`

Parses `Proof:` entries from `tasks.md` to map completed tasks to implementation evidence. It does not scan source code.

The `Proof:` line directly under each completed `[x]` task follows the format:
- `Proof: <kind> <path> [<anchor>]`, where `kind` is `code|test|docs|chore|command` (and `manual <path> <note>`), `path` is a repo-root-relative path, and `anchor` is the owning function/test/type name (optional but recommended). For gates use `Proof: command exit=0 <command>`; the `exit=` token is mandatory and `command` needs no file or anchor.
- examples: `Proof: code src/handlers/export.go ExportHandler`, `Proof: test src/tests/export_test.go TestExportFlow`, `Proof: docs docs/export.md`.

This command reports orphaned/duplicate/missing proof, missing files, and warns on missing anchors.

Use `slug` to filter findings for a specific feature.
Use `--tests` to show only `test`-kind proof entries.
Use `--json` for machine-readable output.

```bash
speckeep trace
speckeep trace export-report
speckeep trace export-report --tests
speckeep trace export-report my-project --json
```

### `speckeep trace <slug> --files [path]`

Shows what a feature actually changed and maps every changed file to the tasks and `AC-*` that declared it via `Touches:`/`Proof:`.

- works for an active feature (computed from git, including uncommitted tracked and untracked changes) and for an archived one (read from `changes.json`; committed history only)
- reports files changed outside declared `Touches:` (`Unmapped`) and declared surfaces that were never changed (`Declared but not changed`)
- excludes feature artifacts and common vendored directories
- use `--json` for the full change set

```bash
speckeep trace export-report . --files
speckeep trace export-report my-project --files --json
```

### `speckeep trace --file <path> [path]`

Reverse lookup: which specs and tasks changed a file. Searches active features (git + `tasks.md`) and archived features (`changes.json`) and reports the task IDs, `AC-*` and change status.

```bash
speckeep trace --file src/handlers/export.go .
speckeep trace --file src/handlers/export.go my-project --json
```

### `speckeep trace init <slug> [path]`

Pins the commit a feature branched from in `<specs_dir>/<slug>/trace-meta.json`. This keeps change attribution correct after merges and deletions of the feature branch.

- call it right after creating `feature/<slug>` (the spec/propose prompts do this)
- default base is the merge-base with `main`/`master`; override with `--base <ref>`
- idempotent: an existing pin is kept unless `--force` is passed

```bash
speckeep trace init export-report .
```

### `speckeep trace rebuild [slug] [path] --all`

Backfills `changes.json` for archived snapshots created before change attribution existed. Uses the compact `snapshot.sha` pointer or the archived `trace-meta.json`; snapshots without a commit pointer are reported as skipped.

```bash
speckeep trace rebuild export-report .
speckeep trace rebuild --all .
```

### `speckeep converge <slug> [path]`

The cheap closing loop for "almost done" features: confirms every completed task carries a valid `Proof:` entry (existing file, resolvable anchor), every touched surface exists, and `AC-*` coverage holds.

It is **lighter than `/spk-audit evidence`** — no report file is produced. When gaps remain it lists them as structured findings and exits with code 1; the agent appends follow-up tasks (`## Converge Follow-ups` in `tasks.md` or `do.md`) and re-runs until `converged`, with a hard stop after 2 fix rounds.

Use `--json` for machine-readable output. Exits with code 1 when the feature is not converged.

```bash
speckeep converge export-report
speckeep converge export-report my-project --json
```

### `speckeep guard [path]`

The deterministic CI gate for closing features: fails (exit 1) when at least one active feature is not archive-ready — open tasks, missing `Proof:`, blocked inspect/verify state, or a branch mismatch.

Pass `--slug <slug>` to limit the check to one feature. Use `--json` for CI logs.

```bash
speckeep guard my-project
speckeep guard my-project --slug export-report
speckeep guard my-project --json
```

### `speckeep import <openspec|speckit> [path]`

Migrates feature packages from another spec system into the current speckeep workspace.

- **openspec**: reads `openspec/changes/<slug>/` and rebuilds `spec.md` (`RQ-*`/`AC-*` from `### Requirement:` and `#### Scenario:` blocks), `plan.md` from `design.md`, and copies `tasks.md` best-effort (with a note to regenerate it through `/spk-package <slug>`).
- **speckit**: reads `specs/<slug>/` and copies `spec.md` / `plan.md` / `tasks.md`.

Existing speckeep feature directories are never overwritten — they are reported as skipped. Use `--json` for machine-readable output.

```bash
speckeep import openspec ./
speckeep import speckit ./spec-kit-project
speckeep import openspec . --json
```

### `speckeep risk <slug> [path]`

Assesses feature risk from the spec when a package exists, otherwise from the card, and recommends the lane: `card` or `package`. `--json` emits the factors and the score. Read-only heuristic, not a gate.

### `speckeep explore [path]`

Creates a lightweight exploration workspace for unstructured investigation before a card exists. Flags: `--slug`, `--branch`, `--name`; the slug defaults to the current branch. Use it when requirements are unclear, then continue with `/spk-grill`, `/spk-do`, or `/spk-package`.

### `speckeep schema`

Shows the 2.0 lanes and the artifact set of the current `workflow.schema` preset. `--show` accepts the same request explicitly.

`--set <preset>` switches the project schema:

- `default` — card lane + package escalation, audit on demand
- `research-first` — the same with `research` before package `tasks`
- `lite` — card lane only

```bash
speckeep schema
speckeep schema --show
speckeep schema --set research-first
```

### `speckeep self check` / `speckeep self upgrade`

Manages the installed binary.

- `speckeep self check`: reports the installed version vs the latest GitHub release (`--json` for machine output). Read-only — exits 0.
- `speckeep self upgrade`: downloads the latest release archive, verifies its sha256 checksum against `sha256sum.txt`, and replaces the running binary in place. On Windows or when the install directory is not writable it prints a manual-install hint instead of failing silently.

```bash
speckeep self check
speckeep self check --json
speckeep self upgrade
```

### `speckeep demo [path]`

Creates a demo workspace at the given path (default: `./speckeep-demo`).

The workspace contains a worked 2.0 card (`export-report`): Goal, acceptance criteria, tasks, and `Proof:` entries on the closed tasks, with two tasks left open on purpose. `speckeep check export-report .` shows the card readiness and points at `/spk-do`, `speckeep trace export-report .` (and `--files`) works in declared mode, and `speckeep doctor .` reports a healthy workspace.

```bash
speckeep demo
speckeep demo ./my-demo --agents claude
```

Flags: `--agents <targets>` selects generated agent artifacts, `--shell sh|powershell` selects the script family.

### `speckeep export <slug> [path]`

Bundles all artifacts for one feature into a single markdown document.

Reads and concatenates: spec, inspect report, plan, tasks, data model, research, challenge report, and verify report (skips missing files). Useful for sharing full feature context with a reviewer or a new agent session.

Use `--output <file>` to write to a file instead of stdout.

```bash
speckeep export export-report
speckeep export export-report my-project --output export-report-bundle.md
```

### `speckeep baseline <slug> [path]`

Records the current contents of the card's (`do.md`) `Touches:` paths as `Baseline: worktree:<digest>`.

Agents do not commit, so a commit-SHA baseline goes stale in the do-lane. A worktree snapshot makes `stale_evidence` honest: `check` warns only when a touched file really changed since the snapshot. Re-run `baseline` after re-running proof. A commit SHA, `HEAD`, or a branch name in `Baseline:` keeps the commit comparison; only an unresolvable ref produces a `baseline_unsupported` warning.

```bash
speckeep baseline export-report .
speckeep baseline export-report . --json
```

### `speckeep changes new <slug> [path]`

Reads the card or `tasks.md`, resolves each `Touches:` path to its owning module, and writes one scaffold fragment per owner that has no `Card: <slug>` entry yet. A change that touches no module uses `.speckeep/changelog/`; root/docs files touched alongside a module are bullets in that module's fragment. Legacy `.agent/` bundles keep their history there. The scaffold is a heading, a TODO bullet and the `Card:` link — fill the bullets with substance. Existing fragments are never touched.

```bash
speckeep changes new export-report . --dry-run
speckeep changes new export-report .
```

When a feature reaches its close, `check` warns `module_history_missing` for touched modules that still lack a fragment.

### `speckeep log [path]`

Read-only chronological history: per-module `module-context/changelog/*.md` fragments plus archived feature summaries, newest first. Nothing is written, so parallel branches never conflict on a shared changelog.

Fragments of one change carry the same `Card:` and are shown as one line — `2 fragments (server/export, root)` — because a change may span several owners. `--verbose` expands each fragment with its path; `--json` stays a flat entry list.

```bash
speckeep log .
speckeep log . --since 2026-11-01 --module server/report_export
speckeep log . --slug export-report --json
```

### `speckeep task <list|next|show|add|edit|drop|close|reopen> <slug> [path]`

Deterministic edits to a card or `tasks.md`, so an agent never hand-writes the task markdown. Each call changes one task and preserves the rest of the file: line endings (LF or CRLF), a UTF-8 BOM, indentation and unrelated sections.

```bash
speckeep task list export-report .
speckeep task close export-report T1.1 --proof "code server/report_export/handler.go ExportHandler"
speckeep task close export-report T1.4 --proof "command exit=0 go test ./tests/report_export/..."
speckeep task add export-report "Cover the empty state" --touches tests/report_export/
speckeep task reopen export-report T1.3
speckeep task next export-report .            # one line: T1.3 Add the toolbar button
speckeep task show export-report T1.3         # only that task block
speckeep task edit export-report T1.2 --title "Wire endpoint and validate the filter"
speckeep task drop export-report T1.4 --reason "covered by T1.1"
```

`close` validates the proof first: `code`/`test`/`docs`/`chore`/`manual` need an existing file (a directory is rejected, because `trace` resolves proofs to files), and `command` must state `exit=0`. `add` continues the numbering of the last phase and appends before the next section.

`edit` and `drop` are the reconciliation pair. `edit --title/--touches` rewrites the task line without touching its checkbox, id or `Proof:`. `drop --reason` removes the task, clears its id from `## Acceptance Coverage`, and records it under `## Dropped` — a dropped task is never `[x]` with a borrowed proof. If an acceptance criterion loses its last task, `drop` warns and `check` keeps failing (`acceptance_without_task`) until the AC is updated or replaced. A `## Dropped` entry without a reason is reported as `dropped_without_reason`. All subcommands accept `--json` and `--dry-run`.

### `speckeep resume <slug> [path]`

Read-only packet for the next pass: the first open task, only its `Touches:`, the module contract and newest history fragment, the checks to run, and the blockers. It replaces re-reading the card, map and spec at the start of every pass.

```bash
speckeep resume export-report .
speckeep resume export-report . --json
```

### `speckeep where <path> [root]`

Explains a path: the module that owns it (`module-context/context.md` or a legacy `CONTEXT.md`), history fragments, the active and archived features whose `Touches:` cover it (with task ids), the map pointer, its `## Verify` commands, and a test-location guess. Both `/` and `\` separators are accepted.

```bash
speckeep where server/report_export/handler.go
speckeep where src\export . --json
speckeep where server/report_export --brief   # one line: module, owners, check count
```

### `speckeep checks <slug> [path]`

Merges the command proofs on the card, each touched module's `## Verify` commands, and `workflow.checks` from `.speckeep/speckeep.yaml`. Without `--run` it only prints them; with `--run` it executes each directly (`exec`, no shell) so the same list works on Linux, macOS and Windows. `--quiet` keeps the `ok`/`fail` lines and drops the output tail, so a red test suite does not flood an agent's context.

`--log <dir>` writes a reproducible record per check: `command.txt`, `stdout.log`, `stderr.log`, `exit.txt` and `meta.json` (cwd, start time, duration, timeout, env keys — never env values). `--timeout` bounds each check, `--env KEY=VALUE` adds variables. Reference the saved log with `Proof: manual <path>`: a command proof is only for checks that can be re-run locally. Commands that need shell syntax are reported, not guessed. Exit code is non-zero when a check fails.

```bash
speckeep checks export-report .
speckeep checks export-report . --run
```

### `speckeep fix <slug> [path]`

Read-only drift diagnosis with an explicit repair mode. It reports `Touches:` paths missing from `Scope In:`, a missing or stale `worktree:` baseline, touched modules without an `module-context/changelog/` fragment for this card, `Proof:` entries whose file or anchor disappeared, a branch mismatch, and missing card sections.

Only the first two are written, and only with `--apply`: the scope list gains the already-declared path, and the baseline is recomputed. Everything else prints the command that fixes it — evidence and history are never invented.

```bash
speckeep fix export-report .
speckeep fix export-report . --apply
speckeep fix export-report . --json
speckeep fix export-report . --brief          # one line: N auto, M manual
```

### `speckeep archive <slug> [path]`

On success it prints at most two follow-up hints: a module that keeps history without `module-context/context.md` (`/spk-module-context <path>`) and a close with no `module-context/changelog` fragment (`/spk-module-changes <slug>`). Hints never block the close.

Moves a feature package into `<archive_dir>/<YYYY-MM-DD>/<slug>/` (default `specs/archived/`). If the same slug was already archived that day, the snapshot goes to `<YYYY-MM-DD>-<HHMMSS>/<slug>/` so earlier history is never overwritten; the legacy `<slug>/<date>` layout stays readable. Archive is the default close: it does not merge, commit, or push.

Each snapshot gets a human-readable `summary.md` (goal, `## What shipped` with the acceptance criteria). There is deliberately no shared archive `CHANGELOG.md`: parallel branches would conflict on it. Read the history with `speckeep log`, which merges archived summaries and module fragments.

Statuses:

| Status | Gates |
|---|---|
| `completed` (default) | no open tasks, valid `Proof:` on every `[x]` task, verify policy satisfied; a `verify.md` with status other than `pass` vetoes |
| `superseded`, `abandoned`, `rejected`, `deferred` | skip those gates; require an explicit `--reason` |

Flags:

- `--status <status>` — archive status (default `completed`)
- `--reason "<text>"` — required for non-completed statuses
- `--compact` — store `summary.md` + a git pointer (`snapshot.sha`) instead of copying artifacts; requires a git repository and a **clean worktree** (the pointer cannot capture uncommitted artifacts)
- `--committed-only` — record only committed history in `changes.json` (archive includes uncommitted worktree changes by default)
- `--copy` — keep the originals in place (copy-only mode)
- `--restore` — restore an archived feature instead of archiving
- `--json` — machine-readable output

```bash
speckeep archive export-report .
speckeep archive export-report . --status deferred --reason "waiting for API v2"
speckeep archive export-report . --compact
speckeep archive export-report . --restore
```

### `speckeep finish <slug> [path]`

Local-merge close: archives the completed feature, commits the archive snapshot on the feature branch, merges the branch into the base branch with `--no-ff`, and deletes the local feature branch. With `--commit`, code and archive land in one feature commit (plus the merge commit); `--squash` turns the whole feature into one commit on the target branch.

Preconditions: archive-ready (`Proof:` on every `[x]` task, verify policy met), the feature/hotfix branch checked out, a clean worktree (or `--commit`), and an existing **local** target branch (default: `main`, then `master`; override with `--into`, e.g. `--into dev`).

Flags:

- `--into <branch>` — target branch
- `--branch <name>` — feature/hotfix branch (default: `feature/<slug>` or `hotfix/<slug>`)
- `--keep-branch` — keep the local feature branch after merging
- `--stack` — merge into the nearest ancestor branch (stacked features) instead of `main`/`master`; suggests the parent's next `finish` command
- `--commit` — commit the feature scope before archiving: expanded `Touches:`, the feature artifacts, and `module-context/` bundles. Every other change is refused, so an agent can close without a manual commit
- `--allow-unmapped` — with `--commit`, also commit changes outside the scope (tooling files are labelled)
- `--squash` — squash the feature into one commit on the target branch (no merge commit); the feature branch is deleted
- `--dry-run` — validate and print the plan without changing anything
- `--json` — machine-readable output

Never pushes and never deletes a remote branch. Use `speckeep archive` when merging via a pull request, or for deferred/abandoned features.

```bash
speckeep finish export-report .
speckeep finish export-report . --into main
speckeep finish export-report . --into dev
speckeep finish export-report . --stack
speckeep finish export-report . --commit --dry-run
speckeep finish export-report . --commit
```

### `speckeep list-archive [path]`

Lists archived features from `archive_dir/` (default: `specs/archived/`). `--verbose` adds the archived goal; the newest snapshot per slug is shown.

Shows one entry per slug (most recent snapshot) with status, archived date, and reason. Entries are sorted by date descending. Status values are color-coded: `completed` in green, `deferred` in yellow, `abandoned` and `rejected` in red.

Flags:

- `--status` — filter by archive status: `completed`, `superseded`, `abandoned`, `rejected`, `deferred`
- `--since <YYYY-MM-DD>` — filter to archives on or after this date
- `--json` — output as JSON for automation and CI

```bash
speckeep list-archive
speckeep list-archive my-project --status deferred
speckeep list-archive my-project --since 2026-01-01
speckeep list-archive my-project --json
```
