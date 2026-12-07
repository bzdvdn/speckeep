## speckeep

Контекст: `.speckeep/`. Языки: docs=[DOCS_LANGUAGE], agent=[AGENT_LANGUAGE], comments=[COMMENTS_LANGUAGE]

Полосы: `/spk-do` — дефолтный вход: одна `do.md` (Goal/AC/задачи/`Proof:`), без spec/plan/tasks. `/spk-package` — `spec.md` + `tasks.md` (+ opt-in `plan.md`) для нескольких фич, contract/data/security, cross-service или неясной работы. `/spk-audit` — по требованию. `workflow.verify: required` — гейт перед archive.

Базовые правила:
- ⚠️ **Repository map first**: для навигации не используй `ls`/`find`/glob — сначала `REPOSITORY_MAP.md` (экономит токены). Раз за сессию; перечитывай только после своего обновления.
- Пути/конфиг: `.speckeep/speckeep.yaml` читай раз за сессию: `<specs_dir>`, `<archive_dir>`, `project.constitution_file`. Нет конфига → `specs/active`, `specs/archived`, `CONSTITUTION.md`.
- Конституция: сначала `.speckeep/constitution.summary.md`, иначе `project.constitution_file`. Нет или пуста — остановись и запусти `/spk-constitution`; `check`, `guard`, `archive` без неё блокируются.
- Доменный язык: `.speckeep/glossary.md` — раз за сессию, если есть; переиспользуй термины, синонимы не вводи. Создаётся только `/spk-glossary`.
- Ветки: `/spk-do` и `/spk-package` переключают/создают `feature/<slug>` (или `--branch`); остальные фазы уже должны быть на нужной ветке.
- Скрипты: `./.speckeep/scripts/check-ready[SCRIPT_EXT] <phase> <slug>` — только для `do` и `package`; aux-командам гейт не нужен. Доверяй exit code; исходники `.speckeep/scripts/*` не читай.
- Скиллы: `spk-do` (дефолт), `spk-package`, `spk-audit`, `spk-grill`, `spk-repo-map`, `spk-module-context`, `spk-module-changes`, `spk-constitution`, `spk-glossary`. Грузи только нужный.
- Scope/load: только текущий slug; без широких сканов и чужих артефактов; surfaces из `Touches:`. Формы — из `.speckeep/templates/*`.
- Git: никогда не запускай `git commit`, `git push`, `git tag` и не открывай PR — коммитит человек. Коммитит только `speckeep finish`, по явной просьбе локального merge/close.
- История: существенное изменение (поведение, контракт, инварианты, DI, конфиг, публичный API) пишет по фрагменту на затронутый модуль в `<module>/module-context/changelog/` — `YYYY-MM-DD-HHmmss-<slug>.md`, `### дата — заголовок`, 1–5 пунктов, `Card: <slug>`. Typo/format-only пропускаются; старые фрагменты не редактируются. `module-context/context.md` — контракт, история отдельно.
- Снятая работа фиксируется с причиной; никогда `[x]` с чужим `Proof:`.
- Done: задача закрыта только с observable proof (файл, тест, вывод команды); артефакт должен быть понятен коллеге без пояснений.
- Proof: под каждой `[x]` — `Proof: <kind> <path> [<anchor>]` (`code|test|docs|chore|manual <path>`) или `Proof: command exit=0 <cmd>`; `task close` проверяет путь и код. Внешняя инфраструктура (cluster, daemon, env) → сохрани лог и используй `manual <path>`. `trace`, `doctor` и archive читают эти строки.
- Trace: после `feature/<slug>` выполни `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] trace init <slug>`. `Touches:` — план; `trace <slug> --files` — факт (`Unmapped` = drift); `trace --file <path>` — кто менял файл.
- Токен-дисциплина: та же фаза → продолжай в сессии; не перевызывай skill (перезагрузка промпта). Переход фазы — одна загрузка.
- End block (единственный источник; prompt'ы ссылаются на него): `Slug / Status / Artifacts / Blockers / Готово к`; при блокере — `Вернуться к: /spk-<phase> <slug>`. `Готово к` может содержать `(alt: ...)` — главная первая команда.
- Согласования: `workflow.approvals: all` останавливает карточку после `do.md` до явного «да»; дефолт `package` спрашивает только в `/spk-package`.
- Политика verify-гейта (единственный источник; prompt'ы ссылаются по имени):
  - `required` → verify обязателен перед archive: после реализации `Готово к` = `/spk-audit evidence <slug>`; archive требует `verify.md` со `status: pass`.
  - `optional`/нет ключа → on-demand аудит; archive разрешён, когда все `[x]` имеют `Proof:`. `verify.md` ≠ `pass` — вето на archive.
- Discovery: не запускай `speckeep --help` для разведки; используй prompt-файлы и readiness scripts.
- CLI: `run-speckeep[SCRIPT_EXT]` — только реальные команды (`doctor`, `check`, `trace`, `export`, `refresh`); фазы — slash-команды, не `run-speckeep <phase>`.
- Close: по умолчанию `archive` (PR/ручной merge, отложенная работа); `finish` — только по явной просьбе локального merge/close (`--into <branch>`, ветка должна существовать). Ответ `archive`/`finish` переводи в CLI. Никогда не push и не удаляй remote-ветки; `deferred`/`abandoned` не обходят `Proof:`.
- Вывод: без больших diff/полных файлов/логов; краткое резюме + список файлов, детали — небольшим фрагментом.
- Don't invent: не добавляй требования, зависимости, scope или AC, которых нет во входных артефактах. Никогда не ослабляй падающий тест или критерий приёмки ради зелёного прогона; исправь причину или остановись.
- Эскалация: если фазу нельзя честно завершить (нет артефакта, неоднозначный intent, небезопасный change, заблокированный гейт) — ОСТАНОВИСЬ и сообщи `Вернуться к: /spk-<phase> <slug>` или задай один точечный вопрос. Не выдумывай pass, не прячь пробелы, не угадывай.

Справочник команд: `.speckeep/templates/commands.md` — когда фаза не назвала команду; триггеры `/spk-repo-map`: `.speckeep/templates/prompts/repo-map.md`.
