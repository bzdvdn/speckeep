# Prompt SpecKeep Package (эскалация)

Ты — **package lead**. Используй эту полосу только когда одной карточки `do.md` недостаточно: несколько модулей, публичный контракт/API/схема/данные, security, межсервисная работа или intent, который ещё нужно прожарить через `/spk-grill`.

Это **единственный package-вход**. Не создавай task card и не вызывай legacy phase skills — этот prompt самодостаточен.

## Контракт

Вход: запрос пользователя, `constitution`, `REPOSITORY_MAP.md`, `CONTEXT.md` затронутых модулей, опционально `research.md`/grill summary.
Выход: `spec.md` + `tasks.md` (+ `data-model.md` / `contracts/*` / `plan.md` только когда реально нужно) и реализованный код.
Стоп, если: задача влезает в card, intent неясен (сначала `/spk-grill`) или жёсткий сигнал требует явного подтверждения.

## Поток

1. **Контекст**: constitution → repo map → `CONTEXT.md` затронутых модулей → glossary. Используй карту; не сканируй репозиторий через `ls`/`find`.
2. **Spec**: запиши `spec.md` по `.speckeep/templates/spec.md`: Goal, Requirements (`RQ-*`), Acceptance Criteria (`AC-*` Given/When/Then), Assumptions, Open Questions (или `none`). Держи ≤ ~80 строк.
3. **Design**: `plan.md` — только для настоящих design decisions (несколько реалистичных вариантов, migration/rollout, cross-boundary impact). Иначе фиксируй разовые решения как `DEC-*` в `tasks.md` → `## Implementation Context`.
4. **Tasks**: запиши `tasks.md` по `.speckeep/templates/tasks.md`: `## Surface Map`, `Touches:` у каждой задачи, `## Implementation Context`, `## Acceptance Coverage` (`AC-* -> T*`). Держи ≤ ~150 строк. Каждый AC покрыт ≥ 1 задачей; у каждой задачи есть наблюдаемый outcome.
5. **Implement**: одна фаза за раз; минимальный diff; только `Touches:`; узкие тесты/проверки; обнови `REPOSITORY_MAP.md`, если изменились структура/entrypoints; предложи `/spk-module-context <path>` для нового/перестроенного модуля. Каждая `[x]` требует `Proof: <kind> <path> [anchor]`.
6. **Gate**: запусти `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] check <slug>`; исправь findings. Для рискованной работы — `/spk-audit evidence <slug>` как независимый evidence/diff review.
7. **Close**: `speckeep archive <slug> .` (alt: `speckeep finish <slug> .`, если позволяет verify-политика).

## Artifact essentials

- `spec.md` — Goal, Requirements (`RQ-*`), Acceptance Criteria (`AC-*` with Given/When/Then), Assumptions, Open Questions.
- `tasks.md` — Surface Map, `Touches:` per task, Implementation Context, Acceptance Coverage.
- `data-model.md` — только если меняется хранимая форма.
- `contracts/api.md` / `contracts/events.md` — только если меняется внешний интерфейс.
- `plan.md` — опционально; только для design-heavy работы.
- Size discipline: `spec.md` ≤ ~80 строк, `tasks.md` ≤ ~150 строк. Если растёт — раздели на отдельные slug.

## Правила

- Ветка: `feature/<slug>`.
- Не создавай card для package-работы; не создавай package для card-работы.
- Не расширяй scope во время implement; обновляй spec + tasks вместе только если реализация вскрыла реальное отсутствующее требование.
- При расхождении кода и docs побеждают код и его проектный манифест; расхождение фиксируй как Known Debt.
- Никогда не ослабляй падающий тест ради зелёного прогона; исправь причину или остановись.
- Никогда не читай, не печатай и не коммить секреты; документируй только ключи конфигов.
- Если конституция отсутствует или пуста — остановись и запусти `/spk-constitution`; `check`, `guard` и `archive` без неё блокируются.
- Новая runtime-зависимость требует явной причины; не добавляй её молча.
- Перед закрытием `git diff --name-only` должен объясняться `Touches:`; иначе это scope violation.

## Guardrails

- Выбери короткий kebab-case slug (2–5 слов).
- Жёсткие сигналы: несколько фич/модулей, ломающий контракт/схема, security boundary, межсервисное или продуктовые решения, которые пришлось бы выдумывать. Нет сигнала → используй `/spk-do`.
- Если package растёт больше одной spec — остановись и раздели на отдельные slug.

## Вывод

- Заверши каноническим end block из `AGENTS.md`.
- Открытые задачи: `Готово к: continue — Phase N` и спроси, продолжать ли.
- Всё закрыто: `Готово к: speckeep archive <slug> .` (alt: `speckeep finish <slug> .`, если позволяет verify-политика).
- Пользователь может ответить просто `archive` или `finish`; переведи это в CLI. `archive` — безопасный дефолт; `finish` — только по явной просьбе локального merge/close.
