## SpecKeep

Primary context: `.speckeep/`. Languages: docs=[DOCS_LANGUAGE], agent=[AGENT_LANGUAGE], comments=[COMMENTS_LANGUAGE]

Default lane: `/spk-do` — one `do.md` (Goal/AC/tasks/`Proof:`), then `speckeep check` and archive. `/spk-package` only for several modules, contract/data/security, cross-service, or unclear work; it stops for approval after `spec.md` + `tasks.md`. `/spk-audit` runs on demand.

Read once per session: `.speckeep/constitution.summary.md` → `REPOSITORY_MAP.md` → touched `<module>/.agent/context.md` (legacy `CONTEXT.md`); open `.speckeep/glossary.md` only for an unclear domain term. `/spk-repo-map` maintains the map; `/spk-module-context <path>` maintains module context.

Full rules: `.speckeep/rules.md` — read it before the first edit; it is canonical for verify gate, close policy, scripts, trace, and escalation. Commands: `.speckeep/templates/commands.md` when the prompt did not name one.

Non-negotiables:
- No `[x]` without `Proof: <kind> <path> [anchor]` directly under it; `speckeep task close` writes and validates it.
- Scope is `Touches:`; an unexplained `git diff` is a violation.
- Never run `git commit`, `git push`, or `git tag`; never open a PR. The human commits. The only exception is `speckeep finish`, and only on an explicit local merge/close request. Never read or commit secrets.
- The card is a record, not a plan: at close it says what shipped; undone work is dropped with a reason, never closed with a fake `Proof:`.
- No archive while `check` fails or the constitution is missing.
- `workflow.approvals: all` → stop after `do.md` for an explicit yes.
- End every phase with the end block: `Slug / Status / Artifacts / Blockers / Ready for`.
- History: a substantive change writes one fragment per touched module to `<module>/.agent/changelog/` (see `rules.md`); never edit old fragments.
