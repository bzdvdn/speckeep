# Roadmap

This roadmap focuses on the next practical iterations for speckeep rather than a long speculative backlog.

## Direction

speckeep positions itself through Proof Cards — between heavier spec-driven systems and looser change-driven ones:

- stricter than OpenSpec
- lighter than spec-kit
- optimized for agent-first workflows on real codebases

## Current State — 2.0

Shipped in the 2.0 slice:

- default lane: `/spk-do` → one `do.md` (Goal/AC/tasks/proof) and one pass; package is an escalation
- package lane: `/spk-package` → `spec.md` + `tasks.md` + checkpoint + implement, one self-contained prompt; legacy phase prompts are removed
- audit: `/spk-audit` covers `intent`, `evidence`, `diff`, `loop`, `scope`, `challenge`; retired phase skills are only cleaned up by `refresh`/`doctor`, never generated
- pre-flight: `grill` resolves the design tree and recommends `do` or `package`
- context: `repo-map`, `module-context`, `constitution`, `glossary` stay first-class
- retired diagnostics: hotfix, diagnose, research, resume, handoff, recap, and rollback are no longer generated; their work moves into the card/package lanes and `/spk-audit`
- archive: `completed` enforces closed tasks, `Proof:`, and the verify policy; parked statuses require a reason
- closing: `archive` for PR/manual merge and `finish` for a local `--no-ff` merge (no push, no remote branch deletion)
- token footprint: `speckeep context <slug>` reports per-artifact cost
- work tools: `task` (validated close/edit/drop), `resume`, `where`, `checks` with saved proof logs
- history: `module-context/` bundles with append-only fragments, `changes new`, `log` grouping by card
- migrations: `migrate archive-layout` and `migrate module-layout`, both dry-runnable

The iterations below describe direction, not a contract; shipped behavior is tracked in `CHANGELOG.md`.

## Next Focus

The immediate goal for speckeep is not to match heavier SDD systems in phase count, artifact count, or automation depth.

The immediate goal is to:

- validate 2.0.0 in real codebases and real agent sessions
- validate that a strict-by-structure approach works without large default context

Before those field tests, speckeep should prefer:

- narrow default context over broad repository reads
- cheap checks and readiness scripts over heavy orchestration
- a minimal required artifact set over growing every feature package
- stronger traceability and consistency without increasing prompt mass

Lightweight guardrails for the next iterations:

- each phase should define `always load`, `load if needed`, and `never load by default` inputs
- `implement` should remain task-scoped by default and open deeper artifacts only when the active task requires them
- `verify` should stay cheap-by-default and only deepen into code or wider review when explicitly requested
- prerequisite checks should move into helper scripts and readiness checks wherever practical instead of repeated prompt-time reasoning
- traceability should improve through stable IDs and explicit references instead of new shared summary artifacts
- `archive` should remain a compact historical record rather than becoming a new mutable working-memory layer

Before those field tests, speckeep should avoid rushing into:

- new mandatory phases
- wider default inspect/verify context
- automation that makes the workflow heavier before its value is proven

## Iteration 1

### Primary goal

Strengthen `inspect` as the central quality layer.

Status: the mandatory persisted inspect report, shared report parsing, and core semantic validation are now in place.

Release filter: strengthen `inspect` only in ways that keep it cheap in context terms and prevent it from becoming a mandatory heavy review engine.

### Planned work

- deepen semantic checks for `constitution <-> spec`
- deepen semantic checks for `spec <-> plan`
- deepen semantic checks for `plan <-> tasks`
- improve how inspect findings are presented in CLI and docs
- keep strengthening acceptance-to-task traceability checks

### Anti-Bloat Notes

Safe direction:

- stronger structural checks
- clearer verdict semantics
- better traceability through stable acceptance IDs
- cheap `spec <-> plan` consistency checks based on `spec.md` and `plan.md` only

Use caution with:

- reading implementation code by default during inspect
- turning inspect into a broad review engine
- pulling `data-model`, `contracts`, and code into every inspect run by default

### Why this matters

If `inspect` is strong, every downstream phase gets better with less wasted implementation effort.

## Iteration 2

### Primary goal

Add a lightweight post-implementation verification layer.

Status: lightweight contract, prompt, readiness script, report template, evidence-oriented report shape, and token-safe validator checks are now in place. The remaining work is to deepen checks and improve presentation without expanding default context.

Release filter: `verify` should remain a lightweight safety layer, not a new heavy review or QA engine.

### Planned work

- deepen checks for whether completed tasks match implementation state
- deepen checks for whether implementation still matches spec and plan intent
- improve verify report evidence quality and archive-readiness consistency
- improve verify findings and status presentation in CLI
- ensure archived feature state and task state remain consistent where verification depends on them

### Anti-Bloat Notes

Safe direction:

- task-state verification helpers
- archive/task consistency checks
- evidence-oriented verify reports without broadening default reads
  Status: coarse helper-based sync checks and basic report semantics are now in place for `verify`.

Use caution with:

- reading code by default during verify
- turning verify into a heavy review or QA engine — the v1.4 standards review stays bounded: touched files only, ≤10 findings, `blocker`-only gate

### Why this matters

This closes the gap between "tasks were executed" and "the feature is actually aligned with its intended design".

## Iteration 3

### Primary goal

Strengthen brownfield ergonomics and automation outputs.

Release filter: add automation outputs only where they reuse existing checks and do not pull in new mandatory context.

### Planned work

- improve archive summaries and archive linkage
- keep completed-archive checks cheap by reusing task-state verification
- add machine-readable outputs such as `doctor --json`
  Status: implemented for `doctor`; extend this pattern only when outputs stay cheap and reuse existing checks.
- improve config-aware helper behavior for scripts and future tooling
- continue polishing multilingual consistency in docs and prompts

### Anti-Bloat Notes

Safe direction:

- machine-readable outputs for existing checks
- better archive indexing and summaries
- config-aware helpers that reduce repeated reasoning

Use caution with:

- archive flows that require reading broad repository history
- new automation outputs that introduce mandatory new artifacts
- brownfield helpers that silently widen the default context

### Why this matters

This makes speckeep easier to automate, easier to operate at scale, and stronger for long-lived existing codebases.

## Always-On Quality Work

Alongside feature work, speckeep should keep improving:

- documentation consistency
- unit test coverage
- CLI ergonomics
- prompt clarity and token discipline
- brownfield workflow quality

## Not Planned Right Now

speckeep should avoid these unless there is a very strong reason:

- a heavy orchestration engine
- mandatory checkpoint systems
- approval-gate bureaucracy
- large default prompt contexts
- required artifact sprawl for every feature
- trying to become a full process operating system before the lightweight core is proven in practice
