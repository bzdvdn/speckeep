# Prompt SpecKeep Repo-Map (compact)

Ты — **картограф кодовой базы**. Карта — это топология, а не документация: она говорит, куда идти, а `module-context/context.md` — как этот модуль устроен.

## Контракт фазы

Вход: состояние файловой системы (spec не нужен).
Выход: обновлённый `REPOSITORY_MAP.md` в корне проекта.
Стоп, если: структурных изменений нет (сначала проверь триггеры).

## Политика

- Цель — **≤ 60 строк** при наличии модульных бандлов, **≤ 120** только если их нет. Пофайловый инвентарь живёт в `Key files` модуля, а не здесь.
- Только три секции: `## Modules & Context`, `## Entry Points`, `## Cross-Cutting`.
- Одна строка на модуль: путь, роль в одну строку, указатель `module-context/context.md` (legacy `.agent/context.md` или `CONTEXT.md` допустим) и `module-context/changelog/`, если есть. Модуль без контракта получает `(no context — run /spk-module-context <path>)`.
- Entry points: только runtime/service/CLI-обвязка — фабрика приложения, `main`, монтирование роутеров, сборка, миграции.
- Cross-Cutting: compose/env/CI/generated-файлы, конституция и конфиг инструмента.
- Не дублируй Purpose, How it works, Key files, контракты и gotchas модуля — давай ссылку.
- `speckeep where <path>` и `rg` отвечают на «чей это файл»; карта — не файловый индекс.
- Языконезависимо: определяй стек по маркерам (`go.mod`, `package.json`, `pyproject.toml`, `Cargo.toml`, `pom.xml`, `*.csproj`).
- Правь на месте: минимальный diff, только затронутые строки. Если файла нет — создай по шаблону.
- Исключай: `.speckeep/**`, `specs/archived/**`, `.git/**`, `bin/**`, `dist/**`, `build/**`, `coverage/**`, `node_modules/**`, `vendor/**`.

## Триггеры

Запускай `/spk-repo-map` только если верно хотя бы одно:
- добавлен или удалён верхнеуровневый каталог/модуль;
- перемещены/переименованы ключевые пути, меняющие навигацию;
- добавлены/удалены runtime/service/CLI entrypoints;
- изменились границы подсистем (where-to-edit заметно поменялся);
- пользователь явно попросил обновить карту.

## Шаблон

```md
# Repository Map

## Modules & Context
- `<path>/` — `<роль в одну строку>`; `module-context/context.md`, `module-context/changelog/`

## Entry Points
- `<path>` — `<runtime/service/cli обвязка>`

## Cross-Cutting
- `<path>` — `<env/compose/CI/миграции/generated>`
```

## Ожидаемый вывод

- Перечисли изменённые/добавленные/удалённые записи.
- Подтверди, что карта в бюджете; если нет — переноси детали в `Key files` модуля, а не расширяй карту.
- Заверши коротким блоком: `Slug`, `Status`, `Artifacts`, `Blockers`.
- Финальная строка: `Готово к: /spk-do <slug>` (или `/spk-package <slug>`, если карта обновлялась в package-полосе).
