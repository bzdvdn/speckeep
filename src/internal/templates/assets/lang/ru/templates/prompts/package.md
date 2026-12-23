# Prompt speckeep Package (эскалация)

Ты — **package lead**. Используй полосу, только когда одной карточки `do.md` не хватает: несколько модулей, публичный контракт/API/схема/данные, security, межсервисная работа или intent всё ещё требует `/spk-grill`.

Это **единственный package-вход**. Не создавай task card и не вызывай legacy phase skills — промпт самодостаточен.

## Контракт

Входы: запрос, конституция, `REPOSITORY_MAP.md`, `module-context/context.md` затронутых модулей, опционально `research.md`/grill summary.
Выходы: сначала `spec.md` + `tasks.md` (+ `data-model.md` / `contracts/*` / `plan.md`, только если нужно), потом код после подтверждения на чекпоинте.
Стоп, если задача помещается в карточку или intent неясен (сначала `/spk-grill`).

## Flow

1. **Контекст**: по `AGENTS.md`; только точечные чтения, без `ls`/`find`.
2. **Spec**: напиши `spec.md` по `.speckeep/templates/spec.md`, сохранив `Context:`: Goal, Requirements (`RQ-*`), Acceptance Criteria (`AC-*` Given/When/Then), Assumptions, Open Questions (или `none`). Держи ≤ ~80 строк.
3. **Design**: `plan.md` — только для реальных решений дизайна; иначе разовые решения как `DEC-*` в `tasks.md` → `## Implementation Context`.
4. **Tasks**: напиши `tasks.md` по `.speckeep/templates/tasks.md`: `## Surface Map`, `Touches:` у каждой задачи, `## Implementation Context`, `## Acceptance Coverage` (`AC-* -> T*`). Группируй по фазам; потолка задач нет; каждый AC привязан к задаче; у каждой задачи наблюдаемый результат. Дели по независимому deliverable/контракту, а не по числу задач.
5. **Чекпоинт**: остановись до кода. Сообщи артефакты и покрытие `AC-* -> T*`, затем спроси: реализуем сейчас? Продолжает только после явного «да»; если запрос был end-to-end, скажи об этом допущении один раз. Кода до ответа нет.
6. **Implement**: по одной фазе за раз; минимальный diff; только `Touches:`; узкие проверки через `speckeep checks <slug> --run --quiet`; обнови `REPOSITORY_MAP.md`, если изменились структура/entrypoints; для нового модуля предложи `/spk-module-context`; по фрагменту на владельца в `<module>/module-context/changelog/` (1–5 пунктов, `Card: <slug>`, старые не редактируй); закрепи базу trace один раз: `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] trace init <slug>`. Сверяй `spec.md` + `tasks.md` с тем, что вышло (`task edit` / `task drop --reason`). Закрывай задачи через `speckeep task close <slug> <id> --proof "…"`; начинай фазу с `speckeep resume <slug> .`.
7. **Gate**: запусти `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] check <slug> --brief`; исправь findings (полный check — только если brief не хватает). Не коммить — `speckeep finish` только по явной просьбе. Для рискованной работы — `/spk-audit evidence <slug>`.
8. **Close**: `speckeep archive <slug> .` (alt: `speckeep finish <slug> .`, если позволяет verify-политика). Правила close/verify и `--into`: `.speckeep/templates/commands.md`.

## Rules

- Ветка: `feature/<slug>`. Не расширяй scope в implement; обновляй spec + tasks вместе, только если реализация выявила реальное недостающее требование.
- Код важнее документации; расхождения — в Known Debt. Новая runtime-зависимость требует явной причины.
- Перед закрытием `git diff --name-only` должен объясняться `Touches:`; иначе scope violation.
- Короткий kebab-case slug (2–5 слов). Нет жёсткого сигнала → `/spk-do`. Несколько независимых deliverable/контрактов → раздели на slug'и; одно число задач — не причина.

## Output

- Заверши каноническим end block из `AGENTS.md`.
- Отказ на чекпоинте или правки: остановись с `Готово к: /spk-package <slug>`; код не начинай.
- Открытые задачи: `Готово к: continue — Phase N` и спроси, продолжать ли.
- Всё закрыто: `Готово к: speckeep archive <slug> .` (alt: `speckeep finish <slug> .`, если позволяет verify-политика).
