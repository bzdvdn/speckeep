# Обзор

## Что такое speckeep

`speckeep` хранит намерение проекта, спецификации, feature artifacts и задачи в обычных файлах. Цель инструмента — дать людям и агентам один и тот же проектный контекст без жесткого процессного движка.

## Базовые идеи

- Конституция — главный документ проекта.
- Обычная задача начинается с карточки (`do.md`); package (`spec.md` + `tasks.md`) — эскалация.
- Каждая фича должна жить в отдельной git-ветке, чтобы и одиночная, и командная работа не упирались в конфликты общего mutable state.
- Генерируемые документы и проектные артефакты могут быть на английском или русском; промпты, правила и skills для агента — только на английском.
- Агентские workflow должны читать только минимально нужный контекст.
- Проверки готовности лучше выносить в scripts, а не в лишние токены модели.

## Структура workspace

```text
.speckeep/
  speckeep.yaml
  rules.md            # полные cross-phase правила (по требованию)
  templates/
    agents-core.md    # always-on блок AGENTS.md
    constitution-summary.md
    commands.md
  scripts/
CONSTITUTION.md
REPOSITORY_MAP.md
specs/
  active/
    <slug>/
      do.md           # карточка: дефолтная единица
      spec.md         # package-полоса
      tasks.md
      plan.md         # opt-in
      data-model.md
      verify.md
      research.md
      hotfix.md
      contracts/
        api.md
        events.md
  archived/
    <YYYY-MM-DD>/
      <slug>/
        summary.md
        ...
AGENTS.md
```

Карточка (`do.md`) — дефолтная единица; `spec.md` + `tasks.md` появляются только когда нужен package. `AGENTS.md` — навигатор на ~1.9 KB, `.speckeep/rules.md` держит полные правила и читается по требованию, а `.speckeep/constitution.summary.md` загружается первым в каждой сессии как policy-слой проекта. Модуль держит контракт в `module-context/context.md`, трёхстрочный `README.md` и append-only историю в `module-context/changelog/`; только корневые изменения — в `.speckeep/changelog/`.

## Публичный CLI

CLI намеренно операционный: управление воркспейсом, проверки готовности, трассируемость и закрытие. Ежедневная работа с карточкой/package остаётся agent-facing.

- **Workspace**: `init`, `refresh`, `add-agent`, `list-agents`, `remove-agent`, `cleanup-agents`, `doctor`, `migrate`, `import`
- **Фичи**: `list-specs`, `show-spec`, `features`, `feature`, `feature repair`, `status`, `check`, `risk`, `export`, `context`, `baseline`, `task`, `resume`, `where`, `checks`, `fix`
- **Трассируемость**: `trace`, `trace init`, `trace --files`, `trace --file`, `trace rebuild`
- **История**: `changes new`, `log`
- **Закрытие**: `archive`, `finish`, `converge`, `guard`, `list-archive`
- **Скаффолдинг**: `demo`, `explore`, `schema`
- **Self**: `self check`, `self upgrade`

Каждая команда, флаг и контракт exit code описаны в [Справочнике CLI](/ru/cli).
