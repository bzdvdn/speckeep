# Документация speckeep

> **Актуальная документация: speckeep 2.0.** Нужна [документация 1.x](/v1/ru/)?

`speckeep` — это легкий файловый каркас проектного контекста для людей и агентной разработки.

Документация разбита на несколько практических разделов:

- [Обзор](overview.md)
- [Proof Cards](positioning.md)
- [CLI](cli.md)
- [Модель workflow](workflow.md)
- [Архитектура](architecture.md)
- [Агенты](agents.md)
- [Языки и конфигурация](language-and-config.md)
- [Self-hosting и разработка](self-hosting.md)
- [Примеры и рецепты](examples.md) — полный проход жизненного цикла плюс рецепты для package, audit, навигации, grill, конституции, CI guard, import/upgrade и demo
- [FAQ](faq.md)
- [Glossary](glossary.md)
- [Roadmap](roadmap.md)

Разрабатывается на **Go 1.26+**.

## Быстрый старт

```bash
# Рекомендуемый способ установки — npm (актуальный релиз: v2.0.0)
npm install -g speckeep@2.0.0

speckeep init my-project --lang ru --agents claude --agents codex
```

Это создаст:

- рабочее пространство `.speckeep/`
- project-local файлы команд для агентов, если указан `--agents`
- `AGENTS.md` с привязкой к памяти проекта и шаблонам speckeep

Для краткого обзора продукта смотри корневые [README](https://github.com/bzdvdn/speckeep/blob/master/README.md) и [MVP](https://github.com/bzdvdn/speckeep/blob/master/MVP.md).
