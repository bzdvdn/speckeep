# Overview

## What speckeep is

`speckeep` keeps project intent, specifications, feature artifacts, and tasks in plain files. It is designed to help humans and development agents share the same project context without introducing a rigid process engine.

## Core Ideas

- The constitution is the highest-priority project document.
- An ordinary task starts as a card (`do.md`); a package (`spec.md` + `tasks.md`) is an escalation.
- Each feature should be developed in its own git branch so teams can collaborate without shared-memory merge churn.
- Generated docs and project artifacts can use English or Russian; agent prompts, rules and skills are English-only.
- Agent workflows should load only the minimum context needed.
- Readiness checks belong in scripts whenever possible.

## Workspace Layout

```text
.speckeep/
  speckeep.yaml
  rules.md            # full cross-phase rules (on demand)
  templates/
    agents-core.md    # the always-on AGENTS.md block
    constitution-summary.md
    commands.md
  scripts/
CONSTITUTION.md
REPOSITORY_MAP.md
specs/
  active/
    <slug>/
      do.md           # card: the default unit
      spec.md         # package lane
      tasks.md
      plan.md         # opt-in
      data-model.md
      verify.md
      research.md
      hotfix.md
      contracts/
        api.md
        events.md
  archived/
    <YYYY-MM-DD>/
      <slug>/
        summary.md
        ...
AGENTS.md
```

The card (`do.md`) is the default unit; `spec.md` + `tasks.md` appear only when a package is warranted. `AGENTS.md` is the ~1.9 KB navigator, `.speckeep/rules.md` holds the full rules and loads on demand, and `.speckeep/constitution.summary.md` is read first each session as the project policy layer. A module carries its contract in `module-context/context.md`, a three-line `README.md` and append-only history in `module-context/changelog/`; root-only changes use `.speckeep/changelog/`.

## Public CLI Surface

The CLI is intentionally operational: workspace management, readiness checks, traceability, and closing. Day-to-day card/package work stays agent-facing.

- **Workspace**: `init`, `refresh`, `add-agent`, `list-agents`, `remove-agent`, `cleanup-agents`, `doctor`, `migrate`, `import`
- **Features**: `list-specs`, `show-spec`, `features`, `feature`, `feature repair`, `status`, `check`, `risk`, `export`, `context`, `baseline`, `task`, `resume`, `where`, `checks`, `fix`
- **Traceability**: `trace`, `trace init`, `trace --files`, `trace --file`, `trace rebuild`
- **History**: `changes new`, `log`
- **Close**: `archive`, `finish`, `converge`, `guard`, `list-archive`
- **Scaffolding**: `demo`, `explore`, `schema`
- **Self**: `self check`, `self upgrade`

Each command, flag, and exit-code contract is documented in the [CLI Reference](/en/cli).
