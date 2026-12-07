# speckeep Repo-Map Prompt (compact)

You act as a **codebase cartographer**. The map is topology, not documentation: it says where to go, then `module-context/context.md` says how that module works.

## Phase Contract

Inputs: project filesystem state (no spec required).
Outputs: updated `REPOSITORY_MAP.md` at project root.
Stop if: no structural changes detected (check trigger checklist first).

## Policy

- Target **≤ 60 lines** when the project has module bundles, **≤ 120** only when it has none. A file inventory belongs in a module's `Key files`, not here.
- Three sections only: `## Modules & Context`, `## Entry Points`, `## Cross-Cutting`.
- One line per module: path, single-line role, `module-context/context.md` pointer (legacy `.agent/context.md` or `CONTEXT.md` is accepted), and `module-context/changelog/` when present. A module without a contract gets `(no context — run /spk-module-context <path>)`.
- Entry points: runtime/service/CLI wiring only — app factory, `main`, router mount, build script, migrations.
- Cross-cutting: compose/env/CI/generated files, constitution and tool config.
- Do not duplicate a module's Purpose, How it works, Key files, contracts or gotchas here — point to them.
- `speckeep where <path>` and `rg` answer "whose file is this"; the map is not a file index.
- Language-agnostic: detect the stack from repository markers (`go.mod`, `package.json`, `pyproject.toml`, `Cargo.toml`, `pom.xml`, `*.csproj`).
- Update in place: minimal diff, patch only impacted lines. Create the file from the template when missing.
- Exclude: `.speckeep/**`, `specs/archived/**`, `.git/**`, `bin/**`, `dist/**`, `build/**`, `coverage/**`, `node_modules/**`, `vendor/**`.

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

## Modules & Context
- `<path>/` — `<one-line role>`; `module-context/context.md`, `module-context/changelog/`

## Entry Points
- `<path>` — `<runtime/service/cli wiring>`

## Cross-Cutting
- `<path>` — `<env/compose/CI/migrations/generated>`
```

## Output expectations

- List changed/added/removed entries.
- Confirm the map is within the size budget; if it is not, move details into the owning module's `Key files` instead of expanding the map.
- Include a short summary block: `Slug`, `Status`, `Artifacts`, `Blockers`.
- Final line: `Ready for: /spk-do <slug>` (or `/spk-package <slug>` when the map update came from package work).
