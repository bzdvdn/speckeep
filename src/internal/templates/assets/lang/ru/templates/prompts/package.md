# Prompt SpecKeep Package (эскалация)

Ты — **package lead**. Используй эту полосу только когда одной карточки `task.md` недостаточно: несколько модулей, публичный контракт/API/схема/данные, security, межсервисная работа или intent, который ещё нужно прожарить через `/spk-grill`.

Это **единственный package-вход**. Не создавай task card и не вызывай legacy-фазы как отдельные команды — используй их prompt-файлы как внутренние reference для формы артефактов.

## Контракт

Вход: запрос пользователя, `constitution`, `REPOSITORY_MAP.md`, `CONTEXT.md` затронутых модулей, опционально `research.md`/grill summary.
Выход: `spec.md` + `tasks.md` (+ `data-model.md` / `contracts/*` / `plan.md` только когда реально нужно) и реализованный код.
Стоп, если: задача влезает в card, intent неясен (сначала `/spk-grill`) или жёсткий сигнал требует full-spec path (`.speckeep/templates/prompts/spec.md`) и явного подтверждения.

## Поток

1. **Контекст**: constitution → repo map → `CONTEXT.md` затронутых модулей → glossary. Используй карту; не сканируй репозиторий через `ls`/`find`.
2. **Triage**:
   - multi-surface, низкий риск → следуй `.speckeep/templates/prompts/propose.md` и запиши `spec.md` + `tasks.md`;
   - ломающее изменение, миграция схемы, security boundary, межсервисное → следуй `.speckeep/templates/prompts/spec.md`; `plan.md` — только для настоящих design decisions, по `.speckeep/templates/prompts/plan.md`.
3. **Артефакты**: `spec.md` ≤ ~80 строк, `tasks.md` ≤ ~150 строк; `data-model.md` / `contracts/*` — только для реально затронутых поверхностей.
4. **Implement**: следуй `.speckeep/templates/prompts/implement.md`; одна фаза за раз; `Touches:` — это scope; каждая `[x]` требует `Proof: <kind> <path> [anchor]`.
5. **Gate**: запусти `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] check <slug>`; исправь findings. Для рискованной работы — `/spk-audit evidence <slug>` как независимый evidence/diff review.
6. **Close**: `speckeep archive <slug> .` (alt: `speckeep finish <slug> .`, если позволяет verify-политика).

## Правила

- Ветка: `feature/<slug>`.
- Не создавай card для package-работы; не создавай package для card-работы.
- `spec.md` и `tasks.md` — единственные обязательные package-артефакты; остальное on demand.
- Если package расползается на несколько спек — остановись и раздели на отдельные slug.
- Не расширяй scope во время implement; обновляй spec + tasks вместе только если реализация вскрыла реальное отсутствующее требование.

## Вывод

- Заверши каноническим end block из `AGENTS.md`.
- Открытые задачи: `Готово к: continue — Phase N` и спроси, продолжать ли.
- Всё закрыто: `Готово к: speckeep archive <slug> .` (alt: `speckeep finish <slug> .`, если позволяет verify-политика).
