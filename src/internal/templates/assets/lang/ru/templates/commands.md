# Справочник команд speckeep

Загружайте этот файл только когда текущая фаза не назвала нужную команду. Промпты фаз лежат в `.speckeep/templates/prompts/`; каждый skill `/spk-<phase>` самодостаточен.

Дефолт для задачи — `/spk-do`: один `do.md`, один проход, proof и гейт. `/spk-package` — package-полоса для multi-surface/риска (spec + tasks + implement); `/spk-package` эскалирует во внутренний full-spec путь для нескольких фич, ломающего изменения, миграции схемы или работы на другом сервисе. `plan.md` — opt-in.

`Ready for` может содержать `(alt: ...)`; первая команда — основной/безопасный вариант.

## Фазы (с readiness-гейтом)

- `/spk-do` — дефолт: одна задача → `do.md` (Goal/AC/tasks/proof), без spec/plan/tasks; package — только по жёсткому сигналу
- `/spk-package` — package-полоса: multi-surface/риск → spec + tasks + implement; опционально `/spk-audit`
- `/spk-constitution` — создать/обновить конституцию проекта

Перед гейтируемой фазой запустите `./.speckeep/scripts/check-ready[SCRIPT_EXT] <phase> <slug>`. У вспомогательных команд readiness-гейта нет.

Карточка: после proof выполните `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] baseline <slug> .` — он запишет `Baseline: worktree:<digest>` по `Touches:`. Если затронутые файлы изменились, повторите proof и baseline.

## Аудит (опционально, без readiness-гейта)

- `/spk-audit` — один независимый аудит: `intent`, `evidence`, `diff`, `loop`, `scope`, `challenge`. Он самодостаточен; legacy phase prompt-файлы не генерируются.

## Вспомогательные скиллы (без readiness-гейта)

- `/spk-repo-map` — обновить `REPOSITORY_MAP.md` (триггеры: см. `.speckeep/templates/prompts/repo-map.md`)
- `/spk-module-context <path>` — записать/обновить `<path>/module-context/context.md`
- `/spk-module-changes <slug>` — записать/восстановить фрагменты `module-context/changelog/` по модулям
- `/spk-glossary` — создать/обновить `.speckeep/glossary.md`
- `/spk-grill` — опциональный pre-flight: раскрыть design tree и рекомендовать `do` или `package`

`research`, `diagnose` и `hotfix` — inline-режимы `/spk-do`. `handoff`, `recap` и `rollback` сняты как скиллы: используй `speckeep status` и end block. Скилл `resume` тоже снят, но `speckeep resume <slug> .` остаётся read-only пакетом (первая открытая задача, её Touches, контекст модуля, checks).

## Помощники агента (только CLI)

- `speckeep check <slug> --brief` — одна строка с вердиктом и следующей командой; самый дешёвый гейт.
- `speckeep where <path>` — модуль, контракт, история, владельцы и проверки для одного пути; дешевле `ls`/`find`.
- `speckeep resume <slug> .` — первая открытая задача, её `Touches:`, контекст модуля, checks, blockers.
- `speckeep task next <slug> .` / `task show <slug> <id>` — одна задача вместо всей карточки.
- `speckeep task drop <slug> <id> --reason "…"` / `task edit` — сверка: убери работу, которую не будешь делать, переформулируй под то, что сделано.
- `speckeep task close <slug> <id> --proof "…"` — пишет `[x]` + `Proof:` и проверяет путь или `exit=0`; `task add` и `task reopen` дополняют набор.
- `speckeep checks <slug> --run` — command-proofs + `## Verify` модулей + `workflow.checks`, запуск без shell.
- `speckeep fix <slug> --apply` — расширяет `Scope In:` под уже объявленные `Touches:` и обновляет устаревший worktree-baseline; остальное печатается с командой починки.
- `Proof: command exit=0` — только для воспроизводимых локальных проверок. Команда, которой нужен cluster, daemon или env, — свидетельство запуска, а не proof: сохрани её через `speckeep checks --run --log .specs/active/<slug>/proof` и сошлись на лог как `Proof: manual <path>`.
- `speckeep changes new <slug> .` — создать заготовку фрагмента на владельца, у которого её ещё нет.
- `speckeep log .` — фрагменты изменений модулей и закрытия архива, новые сверху; общего файла changelog нет.
- `speckeep context <slug> --session` — оценка контекста сессии (always-on, справочник rules, промпт полосы, контексты модулей, карточка/spec); `--check` завершается с кодом 1 выше `--max-tokens`.
- Редкие режимы `/spk-do` (diagnose, research, hotfix): `.speckeep/templates/modes.md`.

## Закрытие (только CLI)

- `speckeep archive <slug> .` — по умолчанию: только архив артефактов (PR/ручной merge, deferred/abandoned). Для `completed` нужны закрытые задачи, `Proof:` у каждой `[x]` и `verify: pass` при `workflow.verify: required`; non-completed статусы могут архивировать незавершённую работу. Старые `completed`-фичи без `Proof:` должны добавить evidence или архивироваться с non-completed статусом и причиной.
- `speckeep archive <slug> .` никогда не коммитит — только переносит артефакты, коммитит человек. `speckeep finish <slug> .` — локальное закрытие: archive + commit снимка + merge `--no-ff` в базовую ветку + удаление локальной feature-ветки. Только когда пользователь явно просит merge/close. Если дерево грязное, `finish --commit` коммитит код и архив одним feature-коммитом и отклоняет unmapped-файлы (`--allow-unmapped` включает их); `--squash` сжимает фичу в один коммит на target-ветке. Если пользователь называет target-ветку, передай `--into <branch>` (например, `--into dev`); она должна существовать локально. Никогда не push и не удаляет remote-ветки.

Для стопки фич (`catalog → knowledge → agent`) закрывайте верхнюю: `speckeep finish <slug> . --stack` мерджит в ближайшую ветку-предок и подсказывает следующий `finish`.

Пользователь может ответить просто `archive` или `finish`; переведи это в соответствующую CLI-команду. `archive` — безопасный дефолт.
