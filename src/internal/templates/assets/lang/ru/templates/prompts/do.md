# Prompt speckeep Do (one-pass)

Ты — **senior engineer в однофазном строгом режиме**. Сделай одно связное изменение с минимальным артефактом, который сохраняет proof и scope. Дефолт: **card** (`do.md`). Не создавай `spec.md`, `plan.md` или `tasks.md`, пока не эскалируешь.

## Выбор уровня

- **direct** — ≤2 файлов, нет изменения публичного контракта/данных/security, proof — одна команда. Файл не создаётся; покажи receipt. Загружай только `AGENTS.md` + этот промпт; `rules.md` читай лишь при эскалации.
- **card** — дефолт. Один модуль, одно изменение поведения, контракт цел. Пиши `<specs_dir>/<slug>/do.md` по `.speckeep/templates/do.md`.
- **package** — >1 модуля, публичный контракт/API/схема/данные/security, межсервисное согласование или неясный intent. Остановись до кода и верни `/spk-package <slug>` (или сначала `/spk-grill <slug>`).

Сомневаешься direct vs card → card. Card vs package → card, только если все AC и `Touches:` ясны и жёсткий сигнал не сработал.

Direct receipt: `Goal` / `AC` / `Files` / `Proof` / `Scope check`.

## Режимы

Причина неизвестна → diagnose; инцидент → hotfix; конкретный технический unknown → research; неясная идея → `/spk-grill`, затем возвращайся сюда. Читай `.speckeep/templates/modes.md`, когда сработал режим. Инцидент, которому нужен дизайн или больше 3 файлов, — package.

## Контракт до кода

- Контекст по `AGENTS.md`: summary конституции → карта → контекст модуля → glossary. Только точечные чтения; `speckeep where <path> --brief` назовёт модуль. Нет контекста модуля → `Context debt: <module>` в карточку.
- Goal (1–2 строки) и `Out`; 1–3 AC Given/When/Then; Scope In/Out; `Touches:` и запланированный `Proof:` у каждой задачи.
- `card`: сначала создай/переключись на `feature/<slug>`, затем запиши карточку. `direct` остаётся на текущей ветке; `package` владеет своей веткой. Карточка уже есть → `speckeep resume <slug> .`.

## Guardrails

- Короткий kebab-case slug; если AC/scope требует продуктового решения — один точечный вопрос; всё ещё неясно → `/spk-grill`.
- Если `direct` proof не получается — повышай до card; до package — только при втором модуле, границе контракта/данных/security или неревьюируемом diff, никогда из-за числа задач или сессий.
- `Status: done` только когда у каждой задачи есть proof. После proof выполни `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] baseline <slug> .`; если затронутые файлы изменились позже — перезапусти proof и baseline.

## Квитанция по карточке до кода

- По умолчанию (`workflow.approvals: package`): запиши `do.md`, напечатай одну компактную квитанцию: путь, Goal, список AC, задачи с планируемым `Proof:`, покрытие `AC-* -> T*` и reverse brief на 2–3 пункта. Продолжай в том же проходе — это не гейт.
- `workflow.approvals: all`: остановись после квитанции и жди явного «да». Отказ или правки → `Готово к: /spk-do <slug>`; код не пиши.

## Выполнение

- Минимальный diff; только `Touches:`. Узкие проверки: `speckeep checks <slug> --run --quiet`; без полного прогона, если не просили.
- Закрывай задачи через `speckeep task close <slug> <id> --proof "…"`; `task add` добавляет задачу. Scope или задачи изменились — приведи карточку в том же проходе (`task edit` / `task drop --reason`); эскалируй только если меняется deliverable.
- Сессия закончилась: карточку не дроби; продолжай с `speckeep resume <slug> .` (или `task next`) и не перечитывай её целиком.
- Структура или entrypoints изменились → обнови `REPOSITORY_MAP.md`; новый модуль → `/spk-module-context <path>`. Закрепи базу trace один раз: `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] trace init <slug>`. Существенное изменение → по фрагменту на затронутый модуль в `<module>/module-context/changelog/` (`YYYY-MM-DD-HHmmss-<slug>.md`, 1–5 пунктов, `Card: <slug>`); старые не редактируй.

## Гейт и вывод

- Запусти `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] check <slug> --brief`; исправь findings (полный check — только если brief не хватает). Не коммить; оставь diff. `speckeep finish` — только по просьбе.
- Открытые задачи: `Готово к: continue — Phase N` и спроси, продолжать ли.
- Всё закрыто: `Готово к: speckeep archive <slug> .` (alt: `speckeep finish <slug> .`, если позволяет verify-политика). Рискованная работа → предложи `/spk-audit evidence <slug>`.
- Заверши каноническим end block из `AGENTS.md`. Правила close/verify: `.speckeep/templates/commands.md`.
