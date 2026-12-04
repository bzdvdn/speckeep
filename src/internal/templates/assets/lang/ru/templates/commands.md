# Справочник команд SpecKeep

Загружайте этот файл только когда текущая фаза не назвала нужную команду. Промпты фаз лежат в `.speckeep/templates/prompts/`; каждый skill `/spk-<phase>` самодостаточен.

Дефолт для задачи — `/spk-do`: один `task.md`, один проход, proof и гейт. `/spk-package` — package-полоса для multi-surface/риска (spec + tasks + implement); `/spk-spec` остаётся внутренним reference для нескольких фич, ломающего изменения, миграции схемы или работы на другом сервисе. `plan.md` — opt-in.

`Ready for` может содержать `(alt: ...)`; первая команда — основной/безопасный вариант.

## Фазы (с readiness-гейтом)

- `/spk-do` — дефолт: одна задача → `task.md` (Goal/AC/tasks/proof), без spec/plan/tasks; package — только по жёсткому сигналу
- `/spk-package` — package-полоса: multi-surface/риск → spec + tasks + implement; опционально `/spk-audit`
- `/spk-constitution` — создать/обновить конституцию проекта

Перед гейтируемой фазой запустите `./.speckeep/scripts/check-ready[SCRIPT_EXT] <phase> <slug>`. У вспомогательных команд readiness-гейта нет.

## Аудит (опционально, без readiness-гейта)

- `/spk-audit` — один независимый аудит: `intent`, `evidence`, `diff`, `loop`, `scope`, `challenge`. Это единственный audit-скилл; `inspect`/`verify`/`converge`/`challenge`/`scope` — prompt references, а не generated commands.

## Package internals (prompt references, не generated skills)

- `prompts/propose.md`, `spec.md`, `plan.md`, `tasks.md`, `implement.md` используются `/spk-package` как внутренние reference. Вызывай `/spk-package`, а не эти имена.

## Вспомогательные скиллы (без readiness-гейта)

- `/spk-repo-map` — обновить `REPOSITORY_MAP.md` (триггеры: см. `.speckeep/templates/prompts/repo-map.md`)
- `/spk-module-context <path>` — записать/обновить `<path>/CONTEXT.md`
- `/spk-glossary` — создать/обновить `.speckeep/glossary.md`
- `/spk-grill` — опциональный pre-flight: раскрыть design tree и рекомендовать `do` или `package`

`research`, `diagnose` и `hotfix` — режимы `/spk-do` (их prompt-файлы остаются как reference). `handoff`, `resume`, `recap`, `rollback` — prompt/CLI references, а не generated slash skills.

## Закрытие (только CLI)

- `speckeep archive <slug> .` — по умолчанию: только архив артефактов (PR/ручной merge, deferred/abandoned). Для `completed` нужны закрытые задачи, `Proof:` у каждой `[x]` и `verify: pass` при `workflow.verify: required`; non-completed статусы могут архивировать незавершённую работу. Старые `completed`-фичи без `Proof:` должны добавить evidence или архивироваться с non-completed статусом и причиной.
- `speckeep finish <slug> .` — локальное закрытие: archive + commit снимка + merge `--no-ff` в базовую ветку + удаление локальной feature-ветки. Только когда пользователь явно просит merge/close. Если пользователь называет target-ветку, передай `--into <branch>` (например, `--into dev`); она должна существовать локально. Никогда не push и не удаляет remote-ветки.
