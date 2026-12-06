## SpecKeep

Контекст: `.speckeep/`. Языки: docs=[DOCS_LANGUAGE], agent=[AGENT_LANGUAGE], comments=[COMMENTS_LANGUAGE]

Дефолт: `/spk-do` — одна `do.md` (Goal/AC/задачи/`Proof:`), затем `speckeep check` и archive. `/spk-package` — только для нескольких модулей, contract/data/security, cross-service или неясной работы; останавливается за подтверждением после `spec.md` + `tasks.md`. `/spk-audit` — по требованию.

Раз за сессию: `.speckeep/constitution.summary.md` → `REPOSITORY_MAP.md` → `.agent/context.md` затронутого модуля (legacy `CONTEXT.md`); `.speckeep/glossary.md` открывай только для неясного термина. Карту ведёт `/spk-repo-map`; контекст модуля — `/spk-module-context <path>`.

Полные правила: `.speckeep/rules.md` — прочитай до первой правки; это канон для verify-гейта, закрытия, скриптов, trace и эскалации. Команды: `.speckeep/templates/commands.md`, если промпт не назвал команду.

Незыблемое:
- Нет `[x]` без `Proof: <kind> <path> [anchor]` прямо под ней; `speckeep task close` пишет и валидирует его.
- Scope — это `Touches:`; необъяснённый `git diff` — нарушение.
- Никогда не запускай `git commit`, `git push`, `git tag` и не открывай PR: коммитит человек. Единственное исключение — `speckeep finish`, и только по явной просьбе локального merge/close. Секреты не читать и не коммитить.
- Карточка — запись, а не план: к закрытию она говорит, что реально сделано; невыполненное снимается с причиной, а не закрывается чужим `Proof:`.
- Нет archive, пока `check` падает или конституция пуста.
- `workflow.approvals: all` → остановка после `do.md` до явного «да».
- Каждая фаза завершается end block: `Slug / Status / Artifacts / Blockers / Ready for`.
- История: существенное изменение пишет по фрагменту на затронутый модуль в `<module>/.agent/changelog/` (см. `rules.md`); старые фрагменты не редактируются.
