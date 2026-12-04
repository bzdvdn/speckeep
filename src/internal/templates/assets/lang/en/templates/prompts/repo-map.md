# SpecKeep Repo-Map Prompt (compact)

You act as a **codebase cartographer**. Keep the map compact, accurate, and cheap to navigate — never let index maintenance grow into documentation.

Update `REPOSITORY_MAP.md` — a compact, code-only navigation index.

## Phase Contract

Inputs: project filesystem state (no spec required).
Outputs: updated `REPOSITORY_MAP.md` at project root.
Stop if: no structural changes detected (check trigger checklist first).

## Policy

- Keep `REPOSITORY_MAP.md` compact and code-only (paths + short role descriptions).
- Language-agnostic: detect stack from repository markers (e.g. `go.mod`, `package.json`, `pyproject.toml`, `Cargo.toml`, `pom.xml`, `*.csproj`) and adapt sections to the detected stack.
- Do not assume Go-specific layout in non-Go projects.
- Hard size cap: keep the map short (target up to 180 lines); if it grows, compress instead of expanding prose.
- Update in place (minimal diff): preserve unchanged lines/order and edit only impacted entries/sections.
- Do not rewrite the whole file if only a subset changed.
- If `REPOSITORY_MAP.md` does not exist, create it from template; otherwise patch existing content.
- Modules & Context: for each top-level module/app (e.g. `src`, `ui`, `server`, per `specs`/top-level dirs), keep a `## Modules & Context` section listing the path, a one-line role, and its `CONTEXT.md` when present. If a module lacks `CONTEXT.md`, note `(no context — run /spk-module-context <path>)` so future agents know to document it. Do not duplicate a CONTEXT.md's contents here — point to it.
- Exclude from indexing: `src/internal/agents/**`, `.speckeep/**`, `specs/archived/**`, `.git/**`, `bin/**`, `demo/**`, `docs/**`, `TESTS/**`, `node_modules/**`, `vendor/**`, `dist/**`, `build/**`, `coverage/**`.
- Note: project settings are already sourced from `.speckeep/speckeep.yaml`; do not duplicate that config in the map.

## Trigger checklist

Run `/spk-repo-map` only when at least one is true:
- Added or removed a top-level code directory/module.
- Moved/renamed key source paths that change navigation.
- Added/removed runtime/service/CLI entrypoints.
- Reshaped subsystem boundaries (where-to-edit paths changed materially).
- User explicitly requested a repo map refresh.

## Template

```md
# Repository Map

## Entry Points
- `<path>` — `<runtime/service/cli entrypoint>`

## Top-Level Code
- `<path>` — `<module role>`

## Key Paths
- `<path>` — `<what is implemented here>`

## Where To Edit
- `<change type>` — `<likely paths>`

## Excluded
- `<glob>` — `excluded from indexing`
```

## Output expectations

- List changed/added/removed entries.
- Confirm the map is up to date and within the size cap.
- Include a short summary block: `Slug`, `Status`, `Artifacts`, `Blockers`.
- Final line: `Ready for: /spk-do <slug>` (or `/spk-package <slug>` when the map update came from package work).
