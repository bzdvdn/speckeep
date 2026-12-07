---
layout: home

hero:
  name: speckeep
  text: Strict by construction. Light by default.
  tagline: One card, checked proof, history beside the code — package only when risk needs it.
  actions:
    - theme: brand
      text: English docs
      link: /en/
    - theme: alt
      text: Русская документация
      link: /ru/
    - theme: alt
      text: 1.x docs
      link: /v1/
    - theme: alt
      text: GitHub
      link: https://github.com/bzdvdn/speckeep

features:
  - title: Task-first
    details: An ordinary task is one `do.md` card with Goal/AC/tasks/proof. `spec` + `tasks` are an escalation for multi-surface or risky work, not the default.
  - title: Proof-based traceability
    details: Every closed task carries a checked `Proof:` line. `speckeep check`, `guard` and archive read exactly those records, so “done” is verifiable.
  - title: Context, not ceremony
    details: Constitution, `REPOSITORY_MAP.md`, module `module-context/context.md` and glossary are durable context; the map is read once per session and `where` resolves a path without scanning.
  - title: One independent audit
    details: "`/spk-audit` covers intent, evidence, diff, loop and scope. Deterministic gates stay in the CLI; the skill is only for judgment."
  - title: CI gate
    details: "`speckeep guard` fails a PR when a touched feature is not closeable — proof-gated discipline enforced by machines, not reminders."
---
