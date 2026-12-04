> **Версия 1.x (legacy).** Это документация speckeep 1.x. Актуальная документация 2.0 — [English 2.x](/en/) или [Русский 2.x](/ru/).

# Документация speckeep

`speckeep` — это легкий файловый каркас проектного контекста для людей и агентной разработки.

Документация разбита на несколько практических разделов:

- [Обзор](overview.md)
- [CLI](cli.md)
- [Модель workflow](workflow.md)
- [Архитектура](architecture.md)
- [Агенты](agents.md)
- [Языки и конфигурация](language-and-config.md)
- [Self-hosting и разработка](self-hosting.md)
- [Примеры и рецепты](examples.md) — полный проход жизненного цикла плюс рецепт на каждую второстепенную команду (propose, grill, research, diagnose, converge, challenge, scope, glossary, hotfix, handoff, recap, rollback, repo-map, import, guard, self-update, express lane)
- [FAQ](faq.md)
- [Glossary](glossary.md)
- [Roadmap](roadmap.md)

Разрабатывается на **Go 1.26+**.

## Быстрый старт

```bash
# Рекомендуемый способ установки — npm (актуальный релиз: v1.4.1)
npm install -g speckeep@1.4.1

speckeep init my-project --lang ru --agents claude --agents codex
```

Это создаст:

- рабочее пространство `.speckeep/`
- project-local файлы команд для агентов, если указан `--agents`
- `AGENTS.md` с привязкой к памяти проекта и шаблонам SpecKeep

Для краткого обзора продукта смотри корневые [README](https://github.com/bzdvdn/speckeep/blob/master/README.md) и [MVP](https://github.com/bzdvdn/speckeep/blob/master/MVP.md).
