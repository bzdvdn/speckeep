# speckeep Command Reference

Load this file only when the current phase did not name the command you need. Phase prompts live in `.speckeep/templates/prompts/`; each `/spk-<phase>` skill is self-contained.

Default for a task: `/spk-do` — one `do.md`, one pass, proof and gate. `/spk-package` is the package lane for multi-surface/risky work (spec + tasks + implement); `/spk-package` escalates to the full-spec path for several features, a breaking change or schema migration, cross-service work. `plan.md` is opt-in.

`Ready for` may include an `(alt: ...)` parenthetical; the first command is the primary/safe default.

## Phases (readiness-gated)

- `/spk-do` — default: one task → `do.md` (Goal/AC/tasks/proof), no spec/plan/tasks; package only on a hard signal
- `/spk-package` — package lane: multi-surface/risky → spec + tasks + implement; optional `/spk-audit`
- `/spk-constitution` — create/update the project constitution

Run `./.speckeep/scripts/check-ready[SCRIPT_EXT] <phase> <slug>` before a gated phase. Auxiliary commands have no readiness gate.

## Audit (optional, no readiness gate)

- `/spk-audit` — one independent audit: `intent`, `evidence`, `diff`, `loop`, `scope`, `challenge`. It is self-contained; no legacy phase prompt files are generated.

## Auxiliary skills (no readiness gate)

- `/spk-repo-map` — update `REPOSITORY_MAP.md` (triggers: see `.speckeep/templates/prompts/repo-map.md`)
- `/spk-module-context <path>` — write/refresh `<path>/module-context/context.md`
- `/spk-module-changes <slug>` — write/repair per-module `module-context/changelog/` fragments
- `/spk-glossary` — create/update `.speckeep/glossary.md`
- `/spk-grill` — optional pre-flight: resolve the design tree and recommend `do` or `package`

`research`, `diagnose`, and `hotfix` are inline `/spk-do` modes. `handoff`, `recap`, and `rollback` are retired as skills: use `speckeep status` and the end block. The `resume` skill is retired too, but `speckeep resume <slug> .` exists as a read-only packet (first open task, its Touches, module context, checks).

## Agent helpers (CLI-only)

- `speckeep check <slug> --brief` — one line with the verdict and next command; the cheapest gate.
- `speckeep where <path>` — module, contract, history, owners and checks for one path; cheaper than `ls`/`find`.
- `speckeep resume <slug> .` — first open task, its `Touches:`, module context, checks, blockers.
- `speckeep task next <slug> .` / `task show <slug> <id>` — one task, not the whole card.
- `speckeep task drop <slug> <id> --reason "…"` / `task edit` — reconcile: remove work you will not do, reword work to what shipped.
- `speckeep task close <slug> <id> --proof "…"` — writes `[x]` + `Proof:` and validates the path or `exit=0`; `task add` and `task reopen` complete the set.
- `speckeep checks <slug> --run` — command proofs + module `## Verify` + `workflow.checks`, executed without a shell.
- `speckeep fix <slug> --apply` — widens `Scope In:` for already-declared `Touches:` and refreshes a stale worktree baseline; everything else is printed with the command that fixes it.
- `Proof: command exit=0` is only for reproducible local checks. A command that needs a cluster, daemon or env is evidence of a run, not a proof: save it with `speckeep checks --run --log .specs/active/<slug>/proof` and reference the log as `Proof: manual <path>`.
- `speckeep changes new <slug> .` — create a stub fragment per touched owner that has none for this card.
- `speckeep log .` — module change fragments and archive closes, newest first; there is no shared changelog file.
- `speckeep context <slug> --session` — estimated session context (always-on, reference rules, lane prompt, module contexts, card/spec); `--check` exits 1 over `--max-tokens`.
- Rare `/spk-do` modes (diagnose, research, hotfix): `.speckeep/templates/modes.md`.

## Close (CLI-only)

- `speckeep archive <slug> .` — default: archive artifacts only (PR/manual merge, deferred/abandoned). Completed archives require closed tasks, `Proof:` on every `[x]` task, and `verify: pass` when `workflow.verify: required`; non-completed statuses may park incomplete work. Legacy completed features without `Proof:` must add evidence or be archived with a non-completed status and a reason.
- `speckeep archive <slug> .` never commits — it only moves artifacts, so the human reviews and commits. `speckeep finish <slug> .` — local close: archive + commit the snapshot + merge `--no-ff` into the base branch + delete the local feature branch. Use only when the user explicitly asks to merge/close. If the worktree is dirty, `finish --commit` commits code and archive as one feature commit and refuses unmapped files (`--allow-unmapped` includes them); `--squash` collapses the feature into one target-branch commit. If the user names a target branch, pass `--into <branch>` (e.g. `--into dev`); it must exist locally. Never pushes or deletes remote branches.

For a stack (`catalog → knowledge → agent`) close the top feature: `speckeep finish <slug> . --stack` merges into the nearest ancestor branch and suggests the next `finish`.

The user may reply with just `archive` or `finish`; translate it to the matching CLI command. `archive` is the safe default.
