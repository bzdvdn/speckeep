# speckeep

[![ci](https://github.com/bzdvdn/speckeep/actions/workflows/ci.yml/badge.svg)](https://github.com/bzdvdn/speckeep/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/bzdvdn/speckeep?sort=semver)](https://github.com/bzdvdn/speckeep/releases)
[![license: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go version](https://img.shields.io/github/go-mod/go-version/bzdvdn/speckeep)](go.mod)
[![Go Report Card](https://goreportcard.com/badge/github.com/bzdvdn/speckeep)](https://goreportcard.com/report/github.com/bzdvdn/speckeep)
[![docs](https://img.shields.io/badge/docs-online-3c8772)](https://bzdvdn.github.io/speckeep/ru/)

**Proof Cards: разработка задачами для кодинг-агентов.** Одна карточка на deliverable, проверяемое доказательство для каждой закрытой задачи, история рядом с кодом — простые файлы, без тяжёлого процесса.

[English](README.md) · Русский · [Документация](https://bzdvdn.github.io/speckeep/ru/) · [Подход: Proof Cards](docs/ru/positioning.md) · [Roadmap](docs/ru/roadmap.md) · [Releases](https://github.com/bzdvdn/speckeep/releases)

![Proof Cards: сделаем «done» проверяемым](docs/public/new-cover.png)

![speckeep demo: init → карточка do → check → archive](demo/speckeep-demo.gif)

---

## Содержание

- [Быстрый старт](#быстрый-старт--30-секунд)
- [Зачем speckeep?](#зачем-speckeep)
- [Workflow](#workflow)
- [Позиционирование](#позиционирование)
- [CLI](#cli)
- [CI](#ci)
- [Установка](#установка)
- [Пример полного цикла фичи](#пример-полного-цикла-фичи)
- [Документация](#документация)
- [Разработка](#разработка)
- [Лицензия](#лицензия)

---

## Быстрый старт — 30 секунд

```bash
# 0. Установить — рекомендуем npm (или npx без глобальной установки)
npm install -g speckeep@2.0.2
# npx speckeep@2.0.2 demo ./my-demo

# 1. Попробовать сразу — без настройки проекта
speckeep demo ./my-demo

# 2. Посмотреть что создалось
speckeep dashboard ./my-demo

# 3. Инициализировать реальный проект
speckeep init my-project --lang ru --shell sh --agents claude
```

Готово. Проект содержит конституцию, шаблоны `do.md`/`spec.md`/`tasks.md`, промпты для агента и `AGENTS.md`. В агенте обычная задача запускается так:

```
/spk-do "добавить --json в export"
```

Это один проход и один `do.md` (Goal/AC/tasks/proof). Полный пакет `spec` + `tasks` — только эскалация для крупного/риска.

---

## Зачем speckeep?

Команды, использующие AI-агентов, сталкиваются с общей проблемой: агенты теряют контекст между сессиями, отходят от требований и пишут непроверяемый код.

speckeep решает это через **discipline per token** — минимальную файловую структуру, которая держит агентов и людей в одном контексте:

- **Specs** со стабильными ID (`AC-*`, `RQ-*`) — агенты точно знают, что строить и проверять
- **Tasks** с surface map и группировкой по фазам — агенты выполняют по порядку, одну фазу за раз
- **Traceability** (записи `Proof:` в `tasks.md`) — доказательство, что каждое требование реализовано и протестировано
- **19 адаптеров агентов** — Claude Code, Codex, Cursor, Copilot, OpenCode, aider, Amazon Q, Gemini, Jules, Cline, Devin, Goose, Refact, Windsurf и другие ([уровни поддержки](docs/ru/agents.md#уровни-поддержки)) — поддержка Continue.dev снята после сообщений о свёртывании продукта
- **Независимый аудит** (`/spk-audit`) — один скилл для intent, evidence, diff, loop и scope; отчёт опционален
- **CI-гейт** (`speckeep guard`) — машино-проверяемый ответ «можно ли прямо сейчас закрыть каждую фичу?»
- **One-pass `/spk-do`** — обычная задача закрывается одним `do.md` (Goal/AC/tasks/proof), без `spec`/`plan`/`tasks`
- **Лёгкий always-on** — `AGENTS.md` остаётся ~1.9 KB EN / ~2.7 KB RU; полные правила лежат в `.speckeep/rules.md` и читаются по требованию (`speckeep context --project .` покажет footprint)
- **Package `/spk-package`** — эскалация для multi-surface/риска: `spec` + `tasks` (+ `data-model.md`/contracts при необходимости), затем чекпоинт с подтверждением артефактов до кода; package самодостаточен (без legacy phase prompts)
- **Миграция на лету** (`speckeep import openspec|speckit`) — конвертация feature packages из OpenSpec/Spec Kit в наш layout за секунды
- **Локальное закрытие** (`speckeep finish`) — archive, merge `--no-ff` и удаление локальной feature-ветки; `archive` остаётся для PR/ручного merge
- **Опциональные дисциплины** — `/spk-grill` (pre-flight интервью) плюс `research`, `diagnose` и `hotfix` как ограниченные режимы внутри `/spk-do`
- **Компактный архив** (`--compact`) — хранит только `summary.md` + git-указатель вместо копий всех артефактов
- **Контекст модуля** (`/spk-module-context`) — попросить агента написать/обновить `module-context/context.md` папки («что/как/зачем»), проиндексированную в `REPOSITORY_MAP.md`, чтобы агент, заходя в модуль/приложение, не терял контекст

Результат на практике: агенты реже ошибаются с первого раза, хендоффы между сессиями требуют меньше контекста, а требования остаются читаемыми для человека.

---

## Workflow

```
context → /spk-do (do.md) → archive          # default, one pass
context → /spk-package (spec + tasks) → ...     # package escalation
```

`/spk-do` — дефолтный вход: одна задача, один `do.md`, `Proof:` и `speckeep check`. `spec`/`plan`/`tasks` создаются только при эскалации: несколько модулей, публичный контракт/API/схема/данные, security или неясный intent. Конституция обязательна: `speckeep check`, `guard` и `archive` блокируются, если она отсутствует или пуста; следующий шаг — `/spk-constitution`. `verify` остаётся опциональным аудитом; `completed`-архив требует `Proof:` у каждой `[x]`, а `deferred`/`abandoned` могут архивировать незавершённую работу с причиной.

Каждая фаза загружает только минимум контекста. Опциональные скиллы: `/spk-grill` (pre-flight design tree), `/spk-audit` (независимый аудит), `/spk-repo-map`, `/spk-module-context`, `/spk-module-changes`, `/spk-glossary`. `research`, `diagnose` и `hotfix` — режимы `/spk-do`; `handoff`, `recap` и `rollback` сняты, скилл `resume` тоже — `speckeep resume` остаётся read-only пакетом, остальное заменяют `speckeep status` и end block.

---

## Позиционирование

| Dimension             | speckeep                            | OpenSpec                  | Spec Kit                |
| --------------------- | ----------------------------------- | ------------------------- | ----------------------- |
| Стиль workflow        | Task-first: one-pass card, package по риску | Гибкий, вокруг артефактов | Полный многошаговый SDD |
| Контекст по умолчанию | Минимальный                         | Средний                   | Максимальный            |
| Накладные расходы     | Низкие                              | Средние                   | Высокие                 |
| Brownfield            | Высокие                             | Высокие                   | Средние                 |
| Коллаборация          | Branch-first для card/package       | Change-folder oriented    | Тяжёлые ветки           |
| Подходит для          | Строгий one-pass workflow           | Гибкий SDD-lite           | Полноценный строгий SDD |

---

## CLI

```text
speckeep init [path]
speckeep refresh [path]
speckeep doctor [path] [--json]
speckeep dashboard [path]
speckeep check <slug> [path] [--json]
speckeep check [path] --all [--json]
speckeep feature <slug> [path]
speckeep features [path]
speckeep context <slug> [path] [--project]
speckeep baseline <slug> [path]
speckeep list-specs [path]
speckeep show-spec <name> [path]
speckeep trace <slug> [path] [--tests|--files]
speckeep trace --file <path> [path]
speckeep trace init <slug> [path]
speckeep changes new <slug> [path] [--dry-run] [--json]
speckeep log [path] [--since <YYYY-MM-DD>] [--slug <slug>] [--module <path>] [--json]
speckeep task list|next|show|add|edit|drop|close|reopen <slug> [task-id|title] [path] [--proof "..."] [--touches <path>] [--json]
speckeep resume <slug> [path] [--json] [--history <n>]
speckeep where <path> [path] [--archived] [--json]
speckeep checks <slug> [path] [--run] [--json]
speckeep fix <slug> [path] [--apply] [--json]
speckeep trace rebuild [slug] [path] [--all]
speckeep export <slug> [path] [--output <file>]
speckeep converge <slug> [path] [--json]
speckeep guard [path] [--slug <slug>] [--json]
speckeep import <openspec|speckit> [path] [--json]
speckeep demo [path]
speckeep archive <slug> [path] [--compact]
speckeep finish <slug> [path] [--into <branch>] [--commit] [--allow-unmapped] [--squash] [--dry-run]
speckeep list-archive [path] [--status <status>] [--since <YYYY-MM-DD>] [--json]
speckeep self check | self upgrade
speckeep migrate [archive-layout|module-layout] [path] [--dry-run]
speckeep add-agent | list-agents | remove-agent | cleanup-agents [path]
```

Кастомный layout: `speckeep init my-project --specs-root docs/specs` создаёт `docs/specs/active` и `docs/specs/archived`; `--specs-dir` / `--archive-dir` остаются точными override-флагами.

Агентская поддержка **skills-first**: `speckeep init --agents opencode,claude` раскладывает 2.0 skill pack (`do`, `package`, `audit`, `grill`, `repo-map`, `module-context`, `module-changes`, `constitution`, `glossary`) в стандартную skills-директорию таргета (`.opencode/skills/`, `.claude/skills/`, …). Каждый скилл инлайнит свой полный промпт. CLI остаётся детерминированным остовом, который скиллы зовут как гейты (`check`, `guard`, `archive`).

---

## Установка

**Рекомендуем npm** (актуальный релиз: **v2.0.2**). Npm-launcher скачивает подходящий нативный бинарник для вашей ОС/архитектуры, поэтому с PATH обычно нет проблем:

```bash
npm install -g speckeep@2.0.2

# или запуск без глобальной установки
npx speckeep@2.0.2 init my-project --lang ru --agents claude
```

**Нативный установщик (Linux / macOS):**

```bash
VERSION=v2.0.2
curl -fsSL "https://raw.githubusercontent.com/bzdvdn/speckeep/${VERSION}/scripts/install.sh" | bash -s -- --version "${VERSION}"
# --add-to-path регистрирует директорию установки в PATH
```

**Windows (PowerShell):**

```powershell
npm install -g speckeep@2.0.2

# Нативная альтернатива
$version="v2.0.2"
$env:SPECKEEP_VERSION=$version
powershell -ExecutionPolicy Bypass -c "iwr -useb https://raw.githubusercontent.com/bzdvdn/speckeep/$version/scripts/install.ps1 | iex"
```

На Windows нативный бинарник добавляется в PATH автоматически. На Linux используйте `--add-to-path`, если директория установки ещё не в вашем PATH.

**Другие пакетные менеджеры:**

- Homebrew: `brew install bzdvdn/speckeep/speckeep` (см. `contrib/packaging/brew/`)
- Scoop: `scoop bucket add speckeep https://github.com/bzdvdn/scoop-speckeep && scoop install speckeep` (см. `contrib/packaging/scoop/`)
- Go: `go install speckeep@latest`

**Обновление установленного бинарника:**

```bash
# установка через npm
npm install -g speckeep@latest

# нативная установка
speckeep self check     # текущая vs последняя версия (read-only)
speckeep self upgrade   # скачивание, sha256-проверка и замена на месте
```

**Сборка из исходников:**

```bash
go build -ldflags "-X speckeep/src/internal/cli.Version=v2.0.2" -o bin/speckeep ./src/cmd/speckeep
```

**CI:**

```yaml
- uses: bzdvdn/speckeep/.github/actions/speckeep@main
  with:
    root: .
```

Экшен ставит speckeep, находит изменившиеся `specs/active/<slug>/` фичи относительно базы PR и прогоняет `speckeep guard` по каждой — PR падает, если затронутая фича не готова к закрытию. Готовый workflow — в [`contrib/ci/speckeep-guard.yml`](contrib/ci/speckeep-guard.yml).

**Сборка из исходников:**

```bash
go build -ldflags "-X speckeep/src/internal/cli.Version=v0.8.0" -o bin/speckeep ./src/cmd/speckeep
```

---

## Пример полного цикла фичи

<details>
<summary>Полный workflow: «Добавить экспорт отчётов в CSV» →</summary>

### 1. Инициализация

```bash
speckeep init . --lang ru --shell sh --agents claude
```

### 2. Карточка

Вызовите `/spk-do Позволить пользователю скачать таблицу отчётов в CSV.` в агенте.

`specs/active/eksport-otchetov-v-csv/do.md`:

```markdown
## Goal
Позволить пользователю скачать таблицу отчётов в CSV.
Out: экспорт в XLSX, экспорт по расписанию.

## Acceptance Criteria
- AC-001 Given в отчёте есть строки When пользователь нажимает «Экспортировать CSV» Then скачивается CSV с заголовками и этими строками.
- AC-002 Given отчёт пуст When пользователь нажимает «Экспортировать CSV» Then скачивается CSV только с заголовками, без ошибки.

## Scope
- In: src/reports/, src/reports/useReportExport.ts
- Out: src/filters/

## Tasks
- [ ] T1.1 Добавить обработчик экспорта — Touches: src/reports/export.ts
- [ ] T1.2 Подключить кнопку в тулбаре — Touches: src/reports/ReportsPage.tsx
- [ ] T1.3 Покрыть пустое состояние — Touches: src/reports/reports.test.ts
```

`/spk-do` остаётся в карточке, пока работа помещается в одну карточку: одна поверхность, ясные AC, без изменений контрактов и данных.

### 3. Эскалация в package (только если нужно)

Multi-module, contract/data/security, cross-service или неясная работа уходит в `/spk-package eksport-otchetov-v-csv`: он пишет `spec.md` + `tasks.md` (плюс `plan.md`/`data-model.md`/`contracts/`, когда изменение реально требует) и реализует по фазам. Обычной задаче этот шаг не нужен.

### 4. Аудит и закрытие

```
/spk-audit evidence eksport-otchetov-v-csv   # вердикт: pass (опционально, если workflow.verify не required)
speckeep archive    eksport-otchetov-v-csv .
```

Или просто ответьте агенту `archive`, когда `speckeep check` покажет это как close-intent.

### Проверить готовность в любой момент

```bash
$ speckeep check eksport-otchetov-v-csv .
verdict:  ready
next:     /spk-do eksport-otchetov-v-csv
```

</details>

---

## Ключевые концепции

### Артефакты

Каждая фича живёт в `specs/<slug>/`:

- `do.md` — дефолтная one-pass карточка: цель, критерии приемки, задачи с `Proof:`, покрытие
- `spec.md` — требования пакета (`RQ-*`) и критерии приемки (`AC-*` с Given/When/Then)
- `inspect.md` (опционально) — quality gate перед planning
- `plan.md` — дизайн-решения (`DEC-*`) и incremental delivery
- `tasks.md` — задачи с surface map и группировкой по фазам
- `data-model.md` — сущности, поля, инварианты
- `contracts/api.md`, `contracts/events.md` (опционально)
- `verify.md` — результаты верификации

### Traceability

Во время реализации фиксируйте доказательство каждой завершённой задачи строкой `Proof:` сразу под чекбоксом `[x]` в `tasks.md` или `do.md`:

```
- [x] T1.1 Добавить обработчик экспорта
  Proof: code src/handlers/export.go ExportHandler
  Proof: test src/tests/export_test.go TestExportFlow
```

`Proof: <kind> <path> [<anchor>]`, где `kind` — `code|test|docs|chore` (или `command exit=0 <cmd>`, или `manual <path> <note>`); `speckeep task close` пишет и проверяет его. Отмеченная задача без записи `Proof:` не завершена — `speckeep check` и `archive` со статусом `completed` блокируют её. Evidence читается только из `tasks.md` и `do.md`; trace-маркеров в исходном коде нет.

Проверьте:

```bash
speckeep trace <slug> .          # доказательства Proof по завершённым задачам
speckeep trace <slug> . --files  # фактические изменённые файлы с привязкой к задачам
speckeep trace --file src/handlers/export.go .  # обратный поиск по активным и архивным спекам
```

База атрибуции фиксируется при создании feature-ветки (`speckeep trace init <slug>`) и сохраняется в `changes.json` при архивации, поэтому `trace --file` работает и после merge.

### Адаптеры агентов (skills-first)

Поддерживаются из коробки: `claude`, `codex`, `copilot`, `cursor`, `kilocode`, `opencode`, `trae`, `windsurf`, `roocode`, `aider`, `amazonq`, `gemini`, `jules`, `cline`, `devin`, `goose`, `refact`, `codiumate`, `qwen-code`.

```bash
speckeep init my-project --agents opencode,claude    # раскладка 2.0 skill pack
```

Скиллы лежат в skills-директории таргета — по одному независимому, напрямую слэш-вызываемому скиллу на core-команду:

```text
.<target>/skills/
  spk-do/
    SKILL.md          # дефолтный вход: one-pass task card
  spk-package/
    SKILL.md          # эскалация: spec + tasks + implement
  spk-audit/
    SKILL.md          # независимый intent/evidence/diff/loop
  spk-grill/
    SKILL.md          # pre-flight design tree
  spk-repo-map/
    SKILL.md          # индекс навигации
  spk-module-context/
    SKILL.md          # контракт модуля (module-context/context.md)
  spk-module-changes/
    SKILL.md          # история модуля (module-context/changelog)
  spk-constitution/
    SKILL.md          # governance
  spk-glossary/
    SKILL.md          # опциональный доменный язык
```

Legacy phase prompts (`spec`, `plan`, `tasks`, `implement`, `verify`, ...) удаляются при `speckeep refresh`; `package` и `audit` самодостаточны и на них больше не опираются. Для `aider` дополнительно генерируется `.aider/CONVENTIONS.md`-указатель, т.к. у него нет загрузчика скиллов.

### Контекст модуля в больших репо

В больших мульти-проектных репо (монорепо, или front + backend + мобильные клиенты) агент быстрее всего теряет контекст. Два лёгких кусочка держат его в курсе:

- **`REPOSITORY_MAP.md`** (`/spk-repo-map`) — это карта: перечисляет модули/приложения и указывает на их контекст — секция `## Modules & Context` (путь, роль, `module-context/context.md` если есть, иначе `(no context — run /spk-module-context <path>)`).
- **`/spk-module-context <path>`** — просит агента прочитать папку (напр. `src`, `ui`) и записать/обновить `<path>/module-context/context.md` прозой — Purpose, Responsibilities, How it works, Key files, Public contracts, Gotchas. Зови вручную, либо после `implement` агент сам предложит, если модуль был создан/перестроен.

Агент, заходя в модуль, сначала читает его `module-context/context.md` (а для общей картины — `repo-map`) вместо того, чтобы заново выводить архитектуру грепом по всему коду.

```bash
/spk-repo-map                    # карта: модули/приложения -> ссылки на module-context/
/spk-module-context src          # документировать Go/бэкенд-приложение в src/module-context/context.md
/spk-module-context ui           # документировать UI в ui/module-context/context.md
```

Lean по замыслу: без сгенерированных графов и CLI-авто-парсинга — факты собирает и пишет агент, а `repo-map` несёт индекс.

---

## Документация

Расширенная документация в [`docs/`](docs/README.md):

- [Обзор](docs/ru/overview.md)
- [CLI](docs/ru/cli.md)
- [Модель workflow](docs/ru/workflow.md)
- [Архитектура](docs/ru/architecture.md)
- [Агенты](docs/ru/agents.md)
- [Примеры](docs/ru/examples.md)
- [FAQ](docs/ru/faq.md)
- [Глоссарий](docs/ru/glossary.md)
- [Roadmap](docs/ru/roadmap.md)
- [Документация 1.x (legacy)](docs/v1/ru/index.md)

Проектные документы:

- [Contributing](CONTRIBUTING.md)
- [Code of Conduct](CODE_OF_CONDUCT.md)
- [Security Policy](SECURITY.md)
- [MVP](MVP.md)
- [Changelog](CHANGELOG.md)

---

## Разработка

Требуется **Go 1.26+**.

```bash
go test ./...
go vet ./...
go build -o bin/speckeep ./src/cmd/speckeep
```

## Лицензия

Проект распространяется по лицензии [MIT](LICENSE).
