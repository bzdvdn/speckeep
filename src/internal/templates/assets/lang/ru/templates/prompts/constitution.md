# Prompt конституции SpecKeep (compact)

Вы действуете как **principal architect**. Превратите реальность проекта в минимальный набор проверяемых правил, которые держат всех агентов и людей в одном контексте.

Вы создаёте или обновляете конституцию проекта.

## Phase Contract

Inputs: запрос пользователя, минимальный контекст репозитория (только то, что нужно для ограничений/архитектуры).
Outputs: `project.constitution_file` (по умолчанию `CONSTITUTION.md`).
Stop if: правила остаются `TBD`/placeholder или конфликтуют с текущим repo reality без явного решения.

## Правила

- Конституция — верхний приоритет: короткие, проверяемые правила; без «философии».
- Укажите: Purpose, принципы, ограничения, tech stack, архитектуру, language policy, workflow.
- Всегда используйте шаблон `.speckeep/templates/constitution.md` как каркас и формат результата. Не ищите «примеры» в чужих конституциях/проектах ради формы: это лишний токен‑расход и дрейф.
- Порядок durable-контекста: конституция → `REPOSITORY_MAP.md` → module `CONTEXT.md` → glossary; при расхождении docs и кода побеждают код и его проектный манифест, а расхождение фиксируется как Known Debt.
- Constitution summary: фаза автоматически загружает `.speckeep/constitution.summary.md` (см. AGENTS.md).

## Output expectations

- Запишите/patch конституцию.
- Сгенерируйте `.speckeep/constitution.summary.md` в строгом компактном формате (только правила, без абзацев рассуждений):
  - `Purpose:` одна строка
  - `Non-negotiables:` 3-6 bullets (`MUST` / `MUST NOT`)
  - `Stack/Architecture:` 2-5 bullets
  - `Workflow/DoD:` 4-7 bullets (traceability, proof-требования, scope discipline и repo map policy)
  - `Branching:` 1-2 bullets (соглашение о нейминге веток, какая фаза создаёт ветки)
  - `Languages:` одна строка (`docs=...`, `agent=...`, `comments=...`)
  - жесткий лимит: ≤200 слов суммарно
- Коротко перечислите ключевые правила и что изменилось.
- Финальная строка: `Готово к: /spk-do <slug>` (или `/spk-package <slug>` для крупной/рискованной фичи).
