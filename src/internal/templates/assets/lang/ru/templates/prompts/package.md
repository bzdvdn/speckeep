# Prompt speckeep Package (эскалация)

Ты — **package lead**. Используй эту полосу только когда одной карточки `do.md` недостаточно: несколько модулей, публичный контракт/API/схема/данные, security, межсервисная работа или intent, который ещё нужно прожарить через `/spk-grill`.

Это **единственный package-вход**. Не создавай task card и не вызывай legacy phase skills — этот prompt самодостаточен.

## Контракт

Вход: запрос пользователя, `constitution`, `REPOSITORY_MAP.md`, `module-context/context.md` затронутых модулей, опционально `research.md`/grill summary.
Выход: сначала `spec.md` + `tasks.md` (+ `data-model.md` / `contracts/*` / `plan.md` только когда реально нужно), затем реализованный код после подтверждения на чекпоинте.
Стоп, если: задача влезает в card или intent неясен (сначала `/spk-grill`).

## Поток

1. **Контекст**: загружай в порядке из `AGENTS.md`; только точечные чтения, без `ls`/`find`.
2. **Spec**: запиши `spec.md` по `.speckeep/templates/spec.md`, сохраняя шапку `Context:`: Goal, Requirements (`RQ-*`), Acceptance Criteria (`AC-*` Given/When/Then), Assumptions, Open Questions (или `none`). Держи ≤ ~80 строк.
3. **Design**: `plan.md` — только для настоящих design decisions (несколько реалистичных вариантов, migration/rollout, cross-boundary impact). Иначе фиксируй разовые решения как `DEC-*` в `tasks.md` → `## Implementation Context`.
4. **Tasks**: запиши `tasks.md` по `.speckeep/templates/tasks.md`: `## Surface Map`, `Touches:` у каждой задачи, `## Implementation Context`, `## Acceptance Coverage` (`AC-* -> T*`). Группируй задачи по фазам; задач столько, сколько нужно deliverable (лимита нет). Каждый AC покрыт ≥ 1 задачей; у каждой задачи есть наблюдаемый outcome.
5. **Чекпоинт**: остановись до кода. Покажи артефакты (`spec.md`, `tasks.md`, опционально `plan.md`/`data-model.md`/`contracts/`) и покрытие `AC-* -> T*`, затем спроси: реализуем сейчас? Продолжай только после явного «да»; если просили end-to-end — озвучь допущение один раз. Кода до ответа нет.
6. **Implement**: одна фаза за раз; минимальный diff; только `Touches:`; узкие тесты/проверки; обнови `REPOSITORY_MAP.md`, если изменились структура/entrypoints; предложи `/spk-module-context <path>` для нового модуля; для существенного изменения добавь по фрагменту в `module-context/changelog/` на владельца. Перед checkpoint и закрытием приведи `spec.md` + `tasks.md` к тому, что реально сделано (`task edit`/`task drop --reason`). Каждая `[x]` требует `Proof: <kind> <path> [anchor]`; пиши через `speckeep task close <slug> <id> --proof "…"` (`task add` добавляет), а новую фазу начинай с `speckeep resume <slug> .`.
7. **Gate**: запусти `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] check <slug>`; исправь findings. Не коммить; `speckeep finish` — только по просьбе. Для рискованной работы — `/spk-audit evidence <slug>` как независимый evidence/diff review.
8. **Close**: `speckeep archive <slug> .` (alt: `speckeep finish <slug> .`, если позволяет verify-политика).

## Artifact essentials

- `spec.md` / `tasks.md` — ровно по шагам 2 и 4 Flow.
- `plan.md`, `data-model.md`, `contracts/*` — только когда этого требуют шаги 2–4.
- `spec.md` держи ≤ ~80 строк. Число задач в `tasks.md` не ограничено: сколько нужно deliverable. Дроби только по независимому deliverable/контракту.

## Правила

- Ветка: `feature/<slug>`.
- Не расширяй scope во время implement; обновляй spec + tasks вместе только если реализация вскрыла реальное отсутствующее требование.
- При расхождении кода и docs побеждают код и его проектный манифест; расхождение фиксируй как Known Debt.
- Новая runtime-зависимость требует явной причины; не добавляй её молча.
- Перед закрытием `git diff --name-only` должен объясняться `Touches:`; иначе это scope violation.

## Guardrails

- Выбери короткий kebab-case slug (2–5 слов).
- Жёстких сигналов нет (см. вступление) → используй `/spk-do`.
- Дроби только по независимым deliverable/контрактам, разным владельцам, изоляции риска или неревьюируемому diff. Число задач или сессий пакет не дробит.

## Вывод

- Заверши каноническим end block из `AGENTS.md`.
- Чекпоинт отклонён или просят правки: остановись с `Готово к: /spk-package <slug>`; код не начинай.
- Открытые задачи: `Готово к: continue — Phase N` и спроси, продолжать ли. Сессия — не deliverable: держи тот же package и продолжай с первой открытой задачи.
- Всё закрыто: `Готово к: speckeep archive <slug> .` (alt: `speckeep finish <slug> .`, если позволяет verify-политика).
