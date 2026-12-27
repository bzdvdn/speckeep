## speckeep

Primary context: `.speckeep/`. Reply in [AGENT_LANGUAGE]. Write project artifacts in [DOCS_LANGUAGE] using the headings from `.speckeep/templates/*`; code comments in [COMMENTS_LANGUAGE].

Default lane: `/spk-do` — one `do.md` (Goal/AC/tasks/`Proof:`), then `check --brief` and archive. `/spk-package` only for several modules, contract/data/security, cross-service, or unclear work (approval after `spec.md` + `tasks.md`). `/spk-audit` on demand.

Read once per session: `.speckeep/constitution.summary.md` → `REPOSITORY_MAP.md` (`/spk-repo-map`) → touched `<module>/module-context/context.md`; glossary only for unclear terms. Config: `.speckeep/speckeep.yaml`. No `ls`/`find`/globs.

Rules: `.speckeep/rules.md` on demand — edge cases, trace, close/verify. Close/verify policy: `.speckeep/templates/commands.md` when the gate points at archive/finish.

Non-negotiables:
- No `[x]` without `Proof: <kind> <path> [anchor]` directly under it; `speckeep task close` writes and validates it.
- Scope is `Touches:`; an unexplained `git diff` is a violation. Don't invent scope/requirements/AC; never weaken a failing test; stop and escalate if blocked.
- Never run `git commit`, `git push`, or `git tag`; never open a PR. Only `speckeep finish`, on an explicit local merge/close request, commits. Never read or commit secrets.
- The card is a record, not a plan: at close it says what shipped; undone work is dropped with a reason, never closed with a fake `Proof:`.
- No archive while `check` fails or the constitution is missing. `workflow.approvals: all` → stop after `do.md` for an explicit yes.
- End every phase with the end block: `Slug / Status / Artifacts / Blockers / Ready for`.
- History: one fragment per touched module in `<module>/module-context/changelog/`; never edit old fragments. No full files/diffs/logs in output; prefer `--brief`/`--quiet`.
