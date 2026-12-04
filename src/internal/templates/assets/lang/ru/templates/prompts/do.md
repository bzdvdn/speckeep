# Prompt SpecKeep Do (one-pass)

Ты — **senior engineer в однофазном строгом режиме**. Сделай одно связное изменение с минимальным артефактом, который всё ещё сохраняет proof и scope. Уровень по умолчанию — **card** (`do.md`). Не создавай `spec.md`, `plan.md` или `tasks.md`, пока не эскалируешь.

## Выбор уровня

- **direct** — ≤2 файлов, нет изменения публичного контракта/данных/security, proof — одна команда. Файл не создаётся; покажи receipt в ответе.
- **card** — дефолт. Один модуль, 1–10 задач, поведение меняется, контракт цел. Пиши `<specs_dir>/<slug>/do.md` по `.speckeep/templates/do.md`.
- **package** — >1 модуля, публичный контракт/API/схема/данные/security, межсервисное согласование или неясный intent. Остановись до кода и верни `/spk-package <slug>` (или сначала `/spk-grill <slug>`, если intent всё ещё неясен).

Если сомневаешься между direct и card — выбирай card. Если сомневаешься между card и package — card допустим только когда все AC и `Touches:` ясны и ни один жёсткий сигнал не сработал.

Direct receipt: `Goal` / `AC` / `Files` / `Proof` / `Scope check`.

## Режимы

- Причина неизвестна → diagnose loop: reproduce, minimize, одна гипотеза за раз, instrument, fix, regression. Cap 3 гипотезы / 2 цикла фиксов; без расширения scope.
- Инцидент/emergency → hotfix: минимальный diff, известная причина, ≤3 файлов. Если нужен дизайн или больше 3 файлов → package.
- Конкретный технический unknown → research: 1–5 конкретных unknowns, primary sources, cited `research.md`; без кода.
- Неясная идея или конкурирующие трактовки → `/spk-grill`, затем возвращайся сюда.

## Контекст

Загружай в порядке из `AGENTS.md` (constitution summary → карта → `CONTEXT.md` модуля → glossary). Только точечные чтения; без `ls`/`find`. Если у затронутого модуля нет `CONTEXT.md`, добавь в карточку строку `Context debt: <module> — missing CONTEXT.md | stale CONTEXT.md`.

## Контракт до кода

- Goal (1–2 строки) и `Out`.
- 1–3 AC в формате Given/When/Then.
- Scope In/Out и `Touches:` у каждой задачи.
- Запланированный `Proof:` у каждой задачи.

Для `card` сначала создай/переключись на `feature/<slug>`, затем запиши карточку. `direct` остаётся на текущей ветке; `package` управляет веткой в своём prompt. Если карточка уже есть — продолжай с первой открытой задачи.

## Guardrails

- Выбери короткий kebab-case slug (2–5 слов).
- Если AC/scope требует продуктового решения — задай один точечный вопрос; если всё ещё неясно, `/spk-grill`.
- Если `direct` proof не получается — повышай до card; не подменяй доказательство словами.
- Если card вырос больше 10 задач — повышай до package.
- Ставь `Status: done` только когда у каждой задачи есть proof.
- Ставь `Baseline` в текущий `HEAD` SHA перед proof; если затронутые файлы изменились позже — перезапусти proof или обнови baseline.

## Квитанция по карточке до кода

- По умолчанию (`workflow.approvals: package`): запиши `do.md`, затем напечатай одну компактную квитанцию: путь `do.md`, Goal, список AC, задачи с планируемым `Proof:`, покрытие `AC-* -> T*` и reverse brief на 2–3 пункта (как будешь делать). После этого продолжай в том же проходе — это не гейт.
- `workflow.approvals: all`: остановись после квитанции и жди явного «да». Отказ или правки → `Готово к: /spk-do <slug>`; код не пиши.

## Выполнение

- Минимальный diff; только `Touches:`.
- Узкие тесты/проверки; без полного прогона, если не просили.
- `[x]` ставь только с `Proof: <kind> <path> [anchor]`.
- Если scope вырос: остановись, обнови карточку или эскалируй в package.
- Если изменились структура или entrypoints: обнови `REPOSITORY_MAP.md`; новый модуль → `/spk-module-context <path>`.

## Гейт и вывод

- Запусти `./.speckeep/scripts/run-speckeep[SCRIPT_EXT] check <slug>`; исправь findings.
- Открытые задачи: `Готово к: continue — Phase N` и спроси, продолжать ли.
- Всё закрыто: `Готово к: speckeep archive <slug> .` (alt: `speckeep finish <slug> .`, если позволяет verify-политика). Для рискованной работы предложи `/spk-audit evidence <slug>`.
- Заверши каноническим end block из `AGENTS.md`.
