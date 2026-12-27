# Конституция проекта [PROJECT_NAME]

## Purpose

[PURPOSE]

## Core Principles

### [PRINCIPLE_1_NAME]
<!-- Пример: I. Дисциплина scope -->

[PRINCIPLE_1_RULES]

### [PRINCIPLE_2_NAME]
<!-- Пример: II. Границы архитектуры -->

[PRINCIPLE_2_RULES]

### [PRINCIPLE_3_NAME]
<!-- Пример: III. Traceability (NON-NEGOTIABLE) -->

[PRINCIPLE_3_RULES]

### [PRINCIPLE_4_NAME]
<!-- Пример: IV. Verify перед Archive -->

[PRINCIPLE_4_RULES]

### [PRINCIPLE_5_NAME]
<!-- Пример: V. Простота и эксплуатация -->

[PRINCIPLE_5_RULES]

[ADDITIONAL_PRINCIPLES]

## Non-Negotiable Rules

- Правила этого раздела имеют статус `MUST` / `MUST NOT` и должны проверяться на практике.
- Реализация `MUST` идти по активному work item (`do.md` card или package `spec.md`/`tasks.md`) и оставаться в заявленном scope.
- Работа `MUST NOT` продолжаться из неоднозначных требований или placeholder-контента.
- Изменения публичного поведения `MUST` отражаться в активном work item до merge.
- Если реализация конфликтует с конституцией, сначала обновляется конституция.

## Constraints

[CONSTRAINTS]

## Tech Stack

[TECH_STACK]

## Core Architecture

[ARCHITECTURE]

## Language Policy

- Язык документации: [DOCS_LANGUAGE]
- Язык общения с агентом: [AGENT_LANGUAGE]
- Язык комментариев в коде: [COMMENTS_LANGUAGE]

## Development Workflow

- Каждый work item ДОЛЖЕН разрабатываться в отдельной git-ветке.
- Именование веток SHOULD следовать принятому в проекте соглашению для feature-веток, например `feature/<slug>`.
- Обычная ограниченная задача SHOULD начинаться с `/spk-do` и `do.md` card.
- Package-работа (`spec.md` + `tasks.md`) — эскалация для multi-module, contract/data/security, межсервисной или неясной работы.
- Планы и задачи SHOULD выводиться из активной card или spec и оставаться с ней согласованными.
- Реализация, card, spec, планы и задачи ДОЛЖНЫ соответствовать этой конституции.
- Если работа выявляет конфликт с этой конституцией, конституция ДОЛЖНА быть изменена до продолжения несовместимой реализации.

## Definition of Done

- Задача считается завершенной только при observable proof: измененные файлы, вывод целевых тестов или результат команды.
- Доказательство для завершенных задач фиксируется в `do.md` или `tasks.md` строкой `Proof:` непосредственно под отмеченной задачей:
  - формат: `Proof: <kind> <path> [<anchor>]`, где `kind` — `code|test|docs|chore|command`, `path` — путь от корня репозитория, `anchor` — имя owning function/test/type (опционально, но рекомендуется).
  - примеры:
    - `Proof: code src/handlers/export.go ExportHandler`
    - `Proof: test src/tests/export_test.go TestExportFlow`
    - `Proof: docs docs/export.md`
- Каждая завершённая задача (`[x]`) ОБЯЗАНА иметь минимум одну строку `Proof:`; отмеченная задача без неё не завершена и будет заблокирована `speckeep check` и `speckeep archive`. Evidence живёт в `do.md`/`tasks.md`, где его читают `speckeep trace` и архивные проверки.
- Записи `Proof:` обязаны указывать на существующие файлы; `anchor` должен разрешаться в owning symbol. Отсутствующий файл — жесткая ошибка, отсутствующий якорь — предупреждение.
- Перед archive должна быть подтверждена покрываемость acceptance criteria.

## Repository Map Policy

- `REPOSITORY_MAP.md` — компактный индекс навигации по коду, а не процессный документ.
- Карта обновляется только при существенном изменении структуры/навигации кода.
- Обновление карты выполняется in-place с минимальным diff; неизменные секции не переписываются.
- Операционные/spec-артефакты исключаются из индексации согласно политике проекта.

[ADDITIONAL_REQUIRED_SECTIONS]

## Governance

- Эта конституция является авторитетным источником для проектных решений.
- Изменения архитектуры, спецификаций, планов и задач ДОЛЖНЫ соответствовать этим принципам.
- Если реализация конфликтует с конституцией, приоритет у конституции, пока она явно не изменена.
- Изменяйте этот файл patch-обновлениями, сохраняя обязательные секции и делая правила конкретными и проверяемыми.

## Constitution Metadata

- Version: [CONSTITUTION_VERSION]
- Ratified: [RATIFICATION_DATE]
- Last Amended: [LAST_AMENDED_DATE]

## Last Updated

[YYYY-MM-DD]
