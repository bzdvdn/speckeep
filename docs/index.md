---
layout: home

hero:
  name: speckeep
  text: Strict by construction. Light by default.
  tagline: One change card, proof and gate — full SDD only when risk needs it.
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
    details: An ordinary task is one `task.md` with Goal/AC/tasks/proof. `spec` + `tasks` are an escalation for multi-surface or risky work, not the default.
  - title: Proof-based traceability
    details: Every closed task carries a `Proof:` line. `speckeep check`, `guard` and archive gates read exactly those records, so “done” is verifiable.
  - title: Context, not ceremony
    details: Constitution, `REPOSITORY_MAP.md`, module `CONTEXT.md` and glossary are durable context; `do` loads them in a fixed order and does not scan the repo blindly.
  - title: One independent audit
    details: "`/spk-audit` covers intent, evidence, diff, loop and scope. Deterministic gates stay in the CLI; the skill is only for judgment."
  - title: CI gate
    details: "`speckeep guard` fails a PR when a touched feature is not closeable — spec-driven discipline enforced by machines, not reminders."
---
