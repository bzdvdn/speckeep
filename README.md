# speckeep

[![ci](https://github.com/bzdvdn/speckeep/actions/workflows/ci.yml/badge.svg)](https://github.com/bzdvdn/speckeep/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/bzdvdn/speckeep?sort=semver)](https://github.com/bzdvdn/speckeep/releases)
[![license: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go version](https://img.shields.io/github/go-mod/go-version/bzdvdn/speckeep)](go.mod)
[![Go Report Card](https://goreportcard.com/badge/github.com/bzdvdn/speckeep)](https://goreportcard.com/report/github.com/bzdvdn/speckeep)
[![docs](https://img.shields.io/badge/docs-online-3c8772)](https://bzdvdn.github.io/speckeep/)

**Proof Cards: task-first development for coding agents.** One card per deliverable, checked evidence for every closed task, and history beside the code — plain files, no heavy process.

English · [Русский](README.ru.md) · [Docs](https://bzdvdn.github.io/speckeep/) · [Approach: Proof Cards](docs/en/positioning.md) · [Roadmap](docs/en/roadmap.md) · [Releases](https://github.com/bzdvdn/speckeep/releases)

![Proof Cards: make "done" checkable](docs/public/new-cover.png)

![speckeep demo: init → do card → check → archive](demo/speckeep-demo.gif)

---

## Contents

- [Quick Start](#quick-start--30-seconds)
- [Why speckeep?](#why-speckeep)
- [Workflow](#workflow)
- [Positioning](#positioning)
- [CLI](#cli)
- [CI](#ci)
- [Install](#install)
- [Example Feature Cycle](#example-feature-cycle)
- [Documentation](#documentation)
- [Development](#development)
- [License](#license)

---

## Quick Start — 30 seconds

```bash
# 0. Install — npm is the recommended path (or use npx without installing)
npm install -g speckeep@2.0.2
# npx speckeep@2.0.2 demo ./my-demo

# 1. Try it instantly — no project setup needed
speckeep demo ./my-demo

# 2. See what was created
speckeep dashboard ./my-demo

# 3. Init a real project
speckeep init my-project --lang en --shell sh --agents claude
```

That's it. You now have a project with the constitution, `do.md`/`spec.md`/`tasks.md` templates, agent prompt files, and `AGENTS.md`. In the agent, an ordinary task starts with:

```
/spk-do "add --json to export"
```

That is one pass and one `do.md` (Goal/AC/tasks/proof). The full `spec` + `tasks` package is only an escalation for large/risky work.

---

## Why speckeep?

Teams using AI coding agents face a common problem: agents lose context between sessions, drift from requirements, and produce untestable code.

speckeep solves this with **discipline per token** — minimal file-based structure that keeps agents and humans on the same page:

- **Specs** with stable IDs (`AC-*`, `RQ-*`) — agents know exactly what to build and verify
- **Tasks** with surface maps and phase grouping — agents execute in order, one phase at a time
- **Traceability** (`Proof:` entries in `tasks.md`) — prove that every requirement is implemented and tested
- **19 agent adapters** — Claude Code, Codex, Cursor, Copilot, OpenCode, aider, Amazon Q, Gemini, Jules, Cline, Devin, Goose, Refact, Windsurf, and more ([maintenance tiers](docs/en/agents.md#maintenance-tiers)) — Continue.dev support was dropped after reports the product was discontinued
- **Independent audit** (`/spk-audit`) — one skill for intent, evidence, diff, loop, and scope; optional report
- **CI gate** (`speckeep guard`) — machine-verifiable "is every feature closeable now?"
- **One-pass `/spk-do`** — an ordinary task closes with one `do.md` (Goal/AC/tasks/proof), no `spec`/`plan`/`tasks`
- **Lean always-on** — `AGENTS.md` stays ~1.9 KB EN / ~2.7 KB RU; full rules live in `.speckeep/rules.md` and load on demand (`speckeep context --project .` proves the footprint)
- **Package `/spk-package`** — escalation for multi-surface/risky work: `spec` + `tasks` (+ `data-model.md`/contracts when needed), then a checkpoint for your approval before any code; package is self-contained (no legacy phase prompts)
- **Drop-in migration** (`speckeep import openspec|speckit`) — convert OpenSpec/Spec Kit feature packages into speckeep layout in seconds
- **Local finish** (`speckeep finish`) — archive, merge `--no-ff`, and delete the local feature branch; `archive` remains for PR/manual merge
- **Optional discipline loops** — `/spk-grill` (pre-flight design interview) plus `research`, `diagnose`, and `hotfix` as bounded modes inside `/spk-do`
- **Compact archive** (`--compact`) — keep only `summary.md` + git pointer instead of copying every artifact
- **Module context** (`/spk-module-context`) — ask the agent to write/refresh a folder's `module-context/context.md` ("what/how/why"), indexed from `REPOSITORY_MAP.md` so agents onboarding into a module/app don't lose context

Results in practice: agents produce correct code on first try more often, handoffs between sessions cost less context, and requirements stay reviewable by humans.

---

## Workflow

```
context → /spk-do (do.md) → archive              # default, one pass
context → /spk-package (spec + tasks) → ...      # package escalation
```

`/spk-do` is the default entry: one task, one `do.md`, `Proof:`, and `speckeep check`. `spec`/`plan`/`tasks` are created only on escalation: several modules, a public contract/API/schema/data change, security, or unclear intent. The constitution is mandatory: `speckeep check`, `guard`, and `archive` block if it is missing or empty; the next step is `/spk-constitution`. `verify` remains an optional audit; a `completed` archive requires `Proof:` for every `[x]`, while `deferred`/`abandoned` can archive incomplete work with a reason.

Each phase loads only the minimum context. Optional skills: `/spk-grill` (pre-flight design tree), `/spk-audit` (independent audit), `/spk-repo-map`, `/spk-module-context`, `/spk-module-changes`, `/spk-glossary`. `research`, `diagnose`, and `hotfix` are `/spk-do` modes; `handoff`, `recap`, and `rollback` are retired, and the `resume` skill is retired too — `speckeep resume` is a read-only packet, and `speckeep status` plus the end block replace the rest.

---

## Positioning

| Dimension         | speckeep                           | OpenSpec               | Spec Kit                   |
| ----------------- | ---------------------------------- | ---------------------- | -------------------------- |
| Workflow style    | Task-first: one-pass card, package on risk | Fluid artifact-guided  | Thorough multi-step SDD    |
| Default context   | Smallest                           | Moderate               | Largest                    |
| Artifact overhead | Low                                | Medium                 | High                       |
| Brownfield        | High                               | High                   | Medium                     |
| Collaboration     | Branch-first for card/package      | Change-folder oriented | Branch-heavy               |
| Best fit          | Strict one-pass workflow           | Flexible SDD-lite      | Full-featured rigorous SDD |

---

## CLI

```text
speckeep init [path]
speckeep refresh [path]
speckeep doctor [path] [--json]
speckeep dashboard [path]
speckeep check <slug> [path] [--json]
speckeep check [path] --all [--json]
speckeep feature <slug> [path]
speckeep features [path]
speckeep context <slug> [path] [--project]
speckeep baseline <slug> [path]
speckeep list-specs [path]
speckeep show-spec <name> [path]
speckeep trace <slug> [path] [--tests|--files]
speckeep trace --file <path> [path]
speckeep trace init <slug> [path]
speckeep changes new <slug> [path] [--dry-run] [--json]
speckeep log [path] [--since <YYYY-MM-DD>] [--slug <slug>] [--module <path>] [--json]
speckeep task list|next|show|add|edit|drop|close|reopen <slug> [task-id|title] [path] [--proof "..."] [--touches <path>] [--json]
speckeep resume <slug> [path] [--json] [--history <n>]
speckeep where <path> [path] [--archived] [--json]
speckeep checks <slug> [path] [--run] [--json]
speckeep fix <slug> [path] [--apply] [--json]
speckeep trace rebuild [slug] [path] [--all]
speckeep export <slug> [path] [--output <file>]
speckeep converge <slug> [path] [--json]
speckeep guard [path] [--slug <slug>] [--json]
speckeep import <openspec|speckit> [path] [--json]
speckeep demo [path]
speckeep archive <slug> [path] [--compact]
speckeep finish <slug> [path] [--into <branch>] [--commit] [--allow-unmapped] [--squash] [--dry-run]
speckeep list-archive [path] [--status <status>] [--since <YYYY-MM-DD>] [--json]
speckeep self check | self upgrade
speckeep migrate [archive-layout|module-layout] [path] [--dry-run]
speckeep add-agent | list-agents | remove-agent | cleanup-agents [path]
```

Custom layout: `speckeep init my-project --specs-root docs/specs` creates `docs/specs/active` and `docs/specs/archived`; `--specs-dir` / `--archive-dir` remain exact overrides.

Agent support is **skills-first**: `speckeep init --agents opencode,claude` lays the 2.0 skill pack (`do`, `package`, `audit`, `grill`, `repo-map`, `module-context`, `module-changes`, `constitution`, `glossary`) into each target's standard skills directory (`.opencode/skills/`, `.claude/skills/`, …). Each skill inlines its full prompt. The CLI stays the deterministic spine that skills call as gates (`check`, `guard`, `archive`).

---

## CI

Use the bundled GitHub Action to keep every pull request green against the speckeep gate:

```yaml
- uses: bzdvdn/speckeep/.github/actions/speckeep@main
  with:
    root: .
```

It installs speckeep, detects changed `specs/active/<slug>/` features, and runs `speckeep guard` on each (fails the PR when a touched feature is not closeable). A copy-paste ready workflow lives in [`contrib/ci/speckeep-guard.yml`](contrib/ci/speckeep-guard.yml).

---

## Install

**Recommended — npm** (current release: **v2.0.2**). The npm launcher downloads the matching native binary for your OS/arch, so PATH usually just works:

```bash
npm install -g speckeep@2.0.2

# or run without a global install
npx speckeep@2.0.2 init my-project --lang en --agents claude
```

**Native installer (Linux / macOS):**

```bash
VERSION=v2.0.2
curl -fsSL "https://raw.githubusercontent.com/bzdvdn/speckeep/${VERSION}/scripts/install.sh" | bash -s -- --version "${VERSION}"
# --add-to-path registers the install directory in PATH
```

**Windows (PowerShell):**

```powershell
npm install -g speckeep@2.0.2

# Native alternative
$version="v2.0.2"
$env:SPECKEEP_VERSION=$version
powershell -ExecutionPolicy Bypass -c "iwr -useb https://raw.githubusercontent.com/bzdvdn/speckeep/$version/scripts/install.ps1 | iex"
```

The native binary is automatically added to PATH on Windows. On Linux, use `--add-to-path` if the install directory is not already on your PATH.

**Other package managers:**

- Homebrew: `brew install bzdvdn/speckeep/speckeep` (see `contrib/packaging/brew/`)
- Scoop: `scoop bucket add speckeep https://github.com/bzdvdn/scoop-speckeep && scoop install speckeep` (see `contrib/packaging/scoop/`)
- Go: `go install speckeep@latest`

**Update the installed binary:**

```bash
# npm install
npm install -g speckeep@latest

# native install
speckeep self check     # current vs latest release (read-only)
speckeep self upgrade   # download, sha256-verify, and replace in place
```

**Build from source:**

```bash
go build -ldflags "-X speckeep/src/internal/cli.Version=v2.0.2" -o bin/speckeep ./src/cmd/speckeep
```

---

## Example Feature Cycle

<details>
<summary>Full workflow: "Add CSV export to reports" →</summary>

### 1. Init

```bash
speckeep init . --lang en --shell sh --agents claude
```

### 2. Card

Call `/spk-do Let a user export the reports table as CSV.` in your agent.

`specs/active/csv-export-for-reports/do.md`:

```markdown
## Goal
Let a user export the reports table as CSV.
Out: XLSX export, scheduled exports.

## Acceptance Criteria
- AC-001 Given a report with rows When the user clicks "Export CSV" Then a CSV with headers and those rows downloads.
- AC-002 Given an empty report When the user clicks "Export CSV" Then a headers-only CSV downloads without an error.

## Scope
- In: src/reports/, src/reports/useReportExport.ts
- Out: src/filters/

## Tasks
- [ ] T1.1 Add the export handler — Touches: src/reports/export.ts
- [ ] T1.2 Wire the toolbar button — Touches: src/reports/ReportsPage.tsx
- [ ] T1.3 Cover the empty state — Touches: src/reports/reports.test.ts
```

`/spk-do` stays in the card lane while one card holds the work: one surface, clear ACs, no contract or data change.

### 3. Escalate to a package (only if needed)

Multi-module, contract/data/security, cross-service, or unclear work goes to `/spk-package csv-export-for-reports`: it writes `spec.md` + `tasks.md` (plus `plan.md`/`data-model.md`/`contracts/` when the change really needs them) and implements in phases. Ordinary tasks never need this step.

### 4. Audit and archive

```
/spk-audit evidence csv-export-for-reports   # verdict: pass (optional unless workflow.verify: required)
speckeep archive    csv-export-for-reports .
```

Or simply reply `archive` to the agent when `speckeep check` prints it as the close intent.

### Check readiness at any point

```bash
$ speckeep check csv-export-for-reports .
verdict:  ready
next:     /spk-do csv-export-for-reports
```

</details>

---

## Key Concepts

### Artifacts

Each feature lives under `specs/<slug>/` with:

- `do.md` — the default one-pass card: goal, acceptance criteria, tasks with `Proof:`, coverage
- `spec.md` — package requirements (`RQ-*`) and acceptance criteria (`AC-*` with Given/When/Then)
- `inspect.md` (optional) — quality gate before planning
- `plan.md` — design decisions (`DEC-*`) and incremental delivery
- `tasks.md` — executable tasks with surface map and phase grouping
- `data-model.md` — entities, fields, invariants
- `contracts/api.md`, `contracts/events.md` (optional)
- `verify.md` — verification evidence

### Traceability

During implementation, record evidence for each completed task as a `Proof:` line directly below the `[x]` checkbox in `tasks.md` or `do.md`:

```
- [x] T1.1 Add export handler
  Proof: code src/handlers/export.go ExportHandler
  Proof: test src/tests/export_test.go TestExportFlow
```

`Proof: <kind> <path> [<anchor>]`, where `kind` is `code|test|docs|chore` (or `command exit=0 <cmd>`, or `manual <path> <note>`); `speckeep task close` writes and validates it. A checked task without a `Proof:` entry is not done — `speckeep check` and a `completed` archive block it. Evidence is read only from `tasks.md` and `do.md`; there are no trace markers in source code.

Verify with:

```bash
speckeep trace <slug> .          # Proof evidence for completed tasks
speckeep trace <slug> . --files  # actual changed files mapped to tasks
speckeep trace --file src/handlers/export.go .  # reverse lookup across active + archived specs
```

Change attribution is pinned when the feature branch is created (`speckeep trace init <slug>`) and persisted as `changes.json` on archive, so `trace --file` keeps working after merges.

### Agent adapters (skills-first)

Supported out of the box: `claude`, `codex`, `copilot`, `cursor`, `kilocode`, `opencode`, `trae`, `windsurf`, `roocode`, `aider`, `amazonq`, `gemini`, `jules`, `cline`, `devin`, `goose`, `refact`, `codiumate`, `qwen-code`.

```bash
speckeep init my-project --agents opencode,claude    # lays the 2.0 skill pack
```

The skills live under the target's skills directory — one independent, directly slash-invocable skill per core command:

```text
.<target>/skills/
  spk-do/
    SKILL.md          # default entry: one-pass task card
  spk-package/
    SKILL.md          # escalation: spec + tasks + implement
  spk-audit/
    SKILL.md          # independent intent/evidence/diff/loop
  spk-grill/
    SKILL.md          # pre-flight design tree
  spk-repo-map/
    SKILL.md          # navigation index
  spk-module-context/
    SKILL.md          # module contract (module-context/context.md)
  spk-module-changes/
    SKILL.md          # module history (module-context/changelog)
  spk-constitution/
    SKILL.md          # governance
  spk-glossary/
    SKILL.md          # optional domain language
```

Legacy phase prompts (`spec`, `plan`, `tasks`, `implement`, `verify`, ...) are removed by `speckeep refresh`; `package` and `audit` are self-contained and no longer depend on them. `aider` additionally gets a `.aider/CONVENTIONS.md` pointer because it has no skill loader.

### Module context for large repos

Large multi-project repos (monorepos, or front + backend + mobile clients) are where agents lose context fastest. Two lightweight pieces keep them oriented:

- **`REPOSITORY_MAP.md`** (`/spk-repo-map`) is the map: it lists modules/apps and points to each one's context — `## Modules & Context` (path, role, `module-context/context.md` when present, else `(no context — run /spk-module-context <path>)`).
- **`/spk-module-context <path>`** asks the agent to read a folder (e.g. `src`, `ui`) and write/refresh `<path>/module-context/context.md` (plus `module-context/README.md`) with prose — Purpose, Responsibilities, How it works, Key files, Public contracts, Gotchas. Changes live separately in `<path>/module-context/changelog/` as one file per substantive change; `/spk-module-changes` backfills them, and `speckeep log` reads the history.

Agents entering a module read its `module-context/context.md` first (and `repo-map` for the wider picture) instead of re-deriving the architecture by grepping everything.

```bash
/spk-repo-map                    # map: modules & apps -> module-context/ pointer
/spk-module-context src          # document the Go/backend app into src/module-context/context.md
/spk-module-context ui           # document the UI into ui/module-context/context.md
```

Lean by design: no generated graphs, no CLI auto-parsing — the agent gathers and writes facts, and `repo-map` carries the index.

---

## Documentation

Extended docs in [`docs/`](docs/README.md):

- [Overview](docs/en/overview.md)
- [CLI Reference](docs/en/cli.md)
- [Workflow Model](docs/en/workflow.md)
- [Architecture](docs/en/architecture.md)
- [Agents](docs/en/agents.md)
- [Examples](docs/en/examples.md)
- [FAQ](docs/en/faq.md)
- [Glossary](docs/en/glossary.md)
- [Roadmap](docs/en/roadmap.md)
- [1.x docs (legacy)](docs/v1/en/index.md)

Project:

- [Contributing](CONTRIBUTING.md)
- [Code of Conduct](CODE_OF_CONDUCT.md)
- [Security Policy](SECURITY.md)
- [MVP Definition](MVP.md)
- [Changelog](CHANGELOG.md)

## Demo

A reproducible terminal demo is available under [`demo/`](demo/README.md):

```bash
go build -o bin/speckeep ./src/cmd/speckeep
vhs demo/quick.tape
```

## Development

Requires **Go 1.26+**.

```bash
go test ./...
go vet ./...
go build -o bin/speckeep ./src/cmd/speckeep
```

## License

Released under the [MIT License](LICENSE).
