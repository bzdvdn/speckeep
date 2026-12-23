## speckeep

Полосы: `/spk-do` — дефолтный вход: одна `do.md`; `/spk-package` — `spec.md` + `tasks.md` (+ opt-in `plan.md`) для нескольких фич/модулей, contract/data/security, cross-service, неясной работы; `/spk-audit` — по требованию. `workflow.verify: required` — гейт перед archive.

Базовые правила:
- **Repository map first**: читай `REPOSITORY_MAP.md` раз за сессию; перечитывай только после `/spk-repo-map`. Без `ls`/`find`/glob.
- Конфиг: `.speckeep/speckeep.yaml` раз за сессию (`<specs_dir>`, `<archive_dir>`, `project.constitution_file`); нет → `specs/active`, `specs/archived`, `CONSTITUTION.md`.
- Конституция: summary, иначе `project.constitution_file`; нет/пуста → остановись и запусти `/spk-constitution` (`check`, `guard`, `archive` блокируются).
- Ветки: `/spk-do` и `/spk-package` создают/переключают `feature/<slug>`; остальные фазы уже на нужной ветке.
- Scope: только текущий slug; предпочитай `Touches:`; формы — из `.speckeep/templates/*`. Грузи только нужный скилл.
- Git safety: никогда `git commit`, `git push`, `git tag`, PR — коммитит человек. Коммитит только `speckeep finish`, по явной просьбе локального merge/close; если названа ветка, передай `--into <branch>`. Никогда не push и не удаляй remote-ветки.
- История: по фрагменту на затронутый модуль в `<module>/module-context/changelog/` — `YYYY-MM-DD-HHmmss-<slug>.md`, `### дата — заголовок`, 1–5 пунктов, `Card: <slug>`; typo/format-only пропускай; старые не редактируй. `module-context/context.md` — контракт.
- Снятая работа фиксируется с причиной; никогда `[x]` с чужим `Proof:`. Done — observable proof: путь файла, вывод теста или команды.
- Proof: под `[x]` — `Proof: <kind> <path> [<anchor>]` (`code|test|docs|chore|manual <path>`) или `Proof: command exit=0 <cmd>`; `task close` проверяет путь и код. Внешняя инфраструктура → лог + `manual <path>`; `trace`, `doctor` и archive читают эти строки.
- Trace: после `feature/<slug>` закрепи базу один раз: `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] trace init <slug>`; `trace <slug> --files` — факт (`Unmapped` = drift), `--file <path>` — владелец файла.
- Токен-дисциплина: правила и контекст раз за сессию; та же фаза → продолжай в сессии, не перевызывай skill ради того же промпта. Предпочитай `--brief`/`--quiet`, точечные чтения; без полных файлов, diff и логов в выводе.
- End block (единственный источник): `Slug / Status / Artifacts / Blockers / Готово к`; блокер → `Вернуться к: /spk-<phase> <slug>`. `(alt: ...)` допустим — первая команда главная.
- Согласования: `workflow.approvals: all` останавливает карточку после `do.md` до явного «да»; `package` спрашивает только в `/spk-package`.
- Политика verify-гейта: `workflow.verify: required` → после реализации `Готово к` = `/spk-audit evidence <slug>`; archive требует `verify.md` `pass`. Иначе on-demand; `verify.md` ≠ `pass` всё равно вето.
- Close: по умолчанию `archive`; `finish` — только по явной просьбе локального merge/close (`--into <branch>` должен существовать); `deferred`/`abandoned` не обходят `Proof:`. Полные правила: `.speckeep/templates/commands.md`.
- Don't invent: не добавляй требования, зависимости, scope или AC сверх входов. Никогда не ослабляй падающий тест или критерий приёмки; исправь причину или остановись.
- Эскалация: если фазу нельзя честно завершить (нет артефакта, неоднозначность, небезопасный change, блокер гейта) — ОСТАНОВИСЬ с `Вернуться к: /spk-<phase> <slug>` или задай один точечный вопрос; не выдумывай pass и не прячь пробелы.

Справочник: `.speckeep/templates/commands.md`, если команда не названа; редкие режимы `/spk-do`: `.speckeep/templates/modes.md`; триггеры `/spk-repo-map`: `.speckeep/templates/prompts/repo-map.md`.
