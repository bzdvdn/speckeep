# [PROJECT_NAME] Constitution

## Purpose

[PURPOSE]

## Core Principles

### [PRINCIPLE_1_NAME]
<!-- Example: I. Scope Discipline -->

[PRINCIPLE_1_RULES]

### [PRINCIPLE_2_NAME]
<!-- Example: II. Architecture Boundaries -->

[PRINCIPLE_2_RULES]

### [PRINCIPLE_3_NAME]
<!-- Example: III. Traceability (NON-NEGOTIABLE) -->

[PRINCIPLE_3_RULES]

### [PRINCIPLE_4_NAME]
<!-- Example: IV. Verify Before Archive -->

[PRINCIPLE_4_RULES]

### [PRINCIPLE_5_NAME]
<!-- Example: V. Simplicity and Operability -->

[PRINCIPLE_5_RULES]

[ADDITIONAL_PRINCIPLES]

## Non-Negotiable Rules

- Rules in this section are `MUST` / `MUST NOT` and are enforceable.
- Implementation `MUST` follow the active work item (`do.md` card or package `spec.md`/`tasks.md`) and remain in declared scope.
- Work `MUST NOT` proceed from ambiguous or placeholder requirements.
- Public behavior changes `MUST` be reflected in the active work item before merge.
- If implementation conflicts with this constitution, amend constitution first.

## Constraints

[CONSTRAINTS]

## Tech Stack

[TECH_STACK]

## Core Architecture

[ARCHITECTURE]

## Language Policy

- Documentation language: [DOCS_LANGUAGE]
- Agent interaction language: [AGENT_LANGUAGE]
- Code comment language: [COMMENTS_LANGUAGE]

## Development Workflow

- Each work item MUST be developed in a dedicated git branch.
- Feature branches SHOULD follow the project's feature branch naming convention such as `feature/<slug>`.
- An ordinary bounded task SHOULD start with `/spk-do` and a `do.md` card.
- Package work (`spec.md` + `tasks.md`) is an escalation for multi-module, contract/data/security, cross-service, or unclear work.
- Plans and tasks SHOULD be derived from the active card or spec and remain aligned with it.
- Implementation, cards, specs, plans, and tasks MUST comply with this constitution.
- If work reveals a conflict with this constitution, the constitution MUST be amended before incompatible implementation proceeds.

## Definition of Done

- A task is done only with observable proof: changed files, targeted test output, or command result.
- Evidence for completed tasks is recorded in `do.md` or `tasks.md` as a `Proof:` line directly under the checked task:
  - format: `Proof: <kind> <path> [<anchor>]`, where `kind` is `code|test|docs|chore|command`, `path` is a repo-root-relative path, and `anchor` is the owning function/test/type name (optional but recommended).
  - examples:
    - `Proof: code src/handlers/export.go ExportHandler`
    - `Proof: test src/tests/export_test.go TestExportFlow`
    - `Proof: docs docs/export.md`
- Every completed task (`[x]`) MUST have at least one `Proof:` entry; a checked task without one is not done and will be blocked by `speckeep check` and `speckeep archive`. Evidence lives in `do.md`/`tasks.md`, which is what `speckeep trace` and the archive gates read.
- Proof entries MUST point to existing files; anchors SHOULD resolve to the owning symbol. Missing files are hardened errors, missing anchors are warnings.
- Verification MUST confirm acceptance-criteria coverage before archive.

## Repository Map Policy

- `REPOSITORY_MAP.md` is a compact code-navigation index, not a process document.
- Update the map only when code structure/navigation changes materially.
- Map updates MUST be minimal-diff and in-place; do not rewrite unchanged sections.
- Exclude operational/spec artifacts from indexing when configured by project policy.

[ADDITIONAL_REQUIRED_SECTIONS]

## Governance

- This constitution is authoritative for project decisions.
- Changes to architecture, specs, plans, and tasks MUST comply with these principles.
- If implementation conflicts with this constitution, the constitution wins unless it is explicitly amended first.
- Amend by patching this file, preserving mandatory sections and keeping guidance concrete and testable.

## Constitution Metadata

- Version: [CONSTITUTION_VERSION]
- Ratified: [RATIFICATION_DATE]
- Last Amended: [LAST_AMENDED_DATE]

## Last Updated

[YYYY-MM-DD]
