Purpose: Demo project for exploring SpecKeep 2.0 one-pass changes.

Non-negotiables:
- MUST keep REPOSITORY_MAP.md and module `module-context/context.md` and its `module-context/changelog/` current.
- MUST NOT duplicate project rules outside the constitution.

Stack/Architecture:
- Language-agnostic demo; stack comes from the project manifest.

Checks:
- `go test ./...` (replace with the nearest module tests).

Workflow/DoD:
- Update module docs in the same change when behavior changes.

Branching: feature/<slug> for cards/packages; hotfix/<slug> for incidents.

Languages: docs=en, agent=en, comments=en
