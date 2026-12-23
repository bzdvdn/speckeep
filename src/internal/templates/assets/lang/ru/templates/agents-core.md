## speckeep

Контекст: `.speckeep/`. Языки: docs=[DOCS_LANGUAGE], agent=[AGENT_LANGUAGE], comments=[COMMENTS_LANGUAGE]

Дефолт: `/spk-do` — одна `do.md` (Goal/AC/задачи/`Proof:`), затем `check --brief` и archive. `/spk-package` — только для нескольких модулей, contract/data/security, cross-service или неясной работы (подтверждение после `spec.md` + `tasks.md`). `/spk-audit` — по требованию.

Раз за сессию: `.speckeep/constitution.summary.md` → `REPOSITORY_MAP.md` (`/spk-repo-map`) → `module-context/context.md` затронутого модуля; glossary — только для неясных терминов. Конфиг: `.speckeep/speckeep.yaml`. Без `ls`/`find`/glob.

Справочник правил: `.speckeep/rules.md` по требованию — краевые случаи, trace, close/verify. Политика close/verify: `.speckeep/templates/commands.md`, когда гейт указывает на archive/finish.

Незыблемое:
- Нет `[x]` без `Proof: <kind> <path> [anchor]` прямо под ней; `speckeep task close` пишет и валидирует его.
- Scope — это `Touches:`; необъяснённый `git diff` — нарушение. Не выдумывай scope/требования/AC; не ослабляй падающий тест; при блокере остановись и эскалируй.
- Никогда не запускай `git commit`, `git push`, `git tag` и не открывай PR. Коммитит только `speckeep finish`, по явной просьбе локального merge/close. Секреты не читать и не коммитить.
- Карточка — запись, а не план: к закрытию она говорит, что реально сделано; невыполненное снимается с причиной, а не закрывается чужим `Proof:`.
- Нет archive, пока `check` падает или конституция пуста. `workflow.approvals: all` → остановка после `do.md` до явного «да».
- Каждая фаза завершается end block: `Slug / Status / Artifacts / Blockers / Ready for`.
- История: по фрагменту на затронутый модуль в `<module>/module-context/changelog/`; старые не редактируются. Без полных файлов/diff/логов в выводе; предпочитай `--brief`/`--quiet`.
