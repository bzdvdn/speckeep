# CLI

## Установка

**Рекомендуемый способ — npm**: пакет скачивает подходящий нативный бинарник для твоей ОС/архитектуры и не требует ручной настройки `PATH`:

```bash
# Глобальная установка (актуальный релиз: v2.2.0)
npm install -g speckeep@2.2.0

# Или запуск без глобальной установки
npx speckeep@2.2.0 init my-project --lang ru --agents claude
```

Linux/macOS через нативный установщик:

```bash
VERSION=v2.2.0
curl -fsSL "https://raw.githubusercontent.com/bzdvdn/speckeep/${VERSION}/scripts/install.sh" | bash -s -- --version "${VERSION}"
```

Windows (PowerShell):

```powershell
npm install -g speckeep@2.2.0

# Нативная альтернатива
$version="v2.2.0"
$env:SPECKEEP_VERSION=$version
powershell -ExecutionPolicy Bypass -c "iwr -useb https://raw.githubusercontent.com/bzdvdn/speckeep/$version/scripts/install.ps1 | iex"
```

Чтобы также добавить папку нативной установки в `PATH`:

- Linux: добавь `--add-to-path` или установи `SPECKEEP_ADD_TO_PATH=1`
- Windows: установи `$env:SPECKEEP_ADD_TO_PATH=1` или запускай скрипт с `-AddToPath`

**Обновление:** `speckeep self upgrade` обновляет нативную установку на месте. Если ставил через npm — используй `npm install -g speckeep@latest`.

## Обновление

`speckeep self upgrade` (или `npm install -g speckeep@latest`) заменяет только бинарник. Промпты фаз, шаблоны и сгенерированные скиллы живут в проекте, поэтому после обновления выполните `speckeep refresh .` — иначе проект продолжит работать по старым правилам.

Это важно для **2.0**: skill pack и набор промптов изменились (9 активных скиллов, без legacy phase prompts). Проект, инициализированный в 1.x, сохранит старые промпты до refresh. После `speckeep refresh .` проверьте:

```bash
ls .speckeep/templates/prompts
# audit.md constitution.md do.md glossary.md grill.md module-changes.md module-context.md package.md repo-map.md
```

`refresh` перезаписывает управляемые шаблоны — сохраните локальные правки промптов заранее.

## Коды выхода

speckeep использует два кода выхода:

| Код | Смысл |
|---|---|
| `0` | успех; для гейт-команды — проверка пройдена |
| `1` | ошибка, неверное использование или проваленный гейт |

Команды, пригодные как CI-гейты:

| Команда | Выходит с `1`, когда |
|---|---|
| `speckeep check <slug>` | фича заблокирована (нет артефактов или провалены readiness-проверки) |
| `speckeep check --all` | заблокирована хотя бы одна фича |
| `speckeep guard` | хотя бы одна активная фича не готова к закрытию |
| `speckeep converge <slug>` | остаются пробелы (открытые задачи, невалидный `Proof:`, непокрытые AC) |
| `speckeep archive` / `speckeep finish` | не выполнены предусловия (открытые задачи, нет `Proof:`, вето verify, грязное worktree, конфликт merge) |

Примечания:

- `speckeep doctor` сообщает о проблемах, но выходит с `0`; реагируйте на находки, а не на код.
- `speckeep self check` — read-only и тоже выходит с `0`.
- Все остальные команды выходят с `1` только при реальной ошибке или неверном использовании.
- С `--json` гейт-команды сохраняют те же коды и сначала печатают payload, поэтому CI может разбирать вывод и опираться на статус.

## Общие флаги

- `--json` — машиночитаемый payload, по умолчанию компактный (дешевле для агентов).
- `--pretty` — отступы для человеческого чтения; пайпы в `jq` и CI не затрагиваются.

## Команды

### `speckeep init [path]`

Инициализирует speckeep workspace в целевом проекте.

Примеры:

```bash
speckeep init
speckeep init my-project --lang ru --shell sh
speckeep init my-project --lang ru --shell sh --specs-root docs/specs
speckeep init my-project --lang ru --shell sh --specs-dir .speckeep/specifications --archive-dir .speckeep/artifacts/archive --constitution-file docs/constitution.md
speckeep init my-project --docs-lang ru --agent-lang en --comments-lang en --shell powershell --agents claude --agents cursor
```

Важные флаги:

- `--git` инициализирует Git-репозиторий; по умолчанию включен
- `--lang` задает базовый язык; по умолчанию `en`
- `--shell` выбирает семейство генерируемых workflow scripts; обязателен: `sh` или `powershell`
- `--specs-root` задаёт корень спек: `<root>/active` для фич и `<root>/archived` для архива (рекомендуется для кастомного layout)
- `--specs-dir` переопределяет **точную** директорию активных спек (advanced)
- `--archive-dir` переопределяет **точную** директорию архива (advanced)
- `--constitution-file` переопределяет путь к конституции проекта (advanced)
- `--docs-lang` задает язык генерируемой документации
- `--agent-lang` задает язык ответов агента (промпты, правила и сгенерированные skills всегда на английском)
- `--comments-lang` фиксирует предпочитаемый язык комментариев в коде
- `--agents` генерирует project-local agent files

Если в целевом каталоге уже есть модули (папка с `go.mod`, `package.json`, `pyproject.toml`, `Cargo.toml`, `pom.xml`, `build.gradle` или `*.csproj`), `init` предлагает `/spk-module-context <path>` для максимум трёх из них.

### `speckeep refresh [path]`

Обновляет только speckeep-managed generated artifacts в уже существующем проекте.

Эта команда обновляет:

- `.speckeep/speckeep.yaml`
- `.speckeep/templates/**`
- `.speckeep/scripts/**`
- project-local agent skill packs
- managed speckeep block внутри `AGENTS.md`

	Эта команда не обновляет:

	- файл конституции (`project.constitution_file`, по умолчанию `CONSTITUTION.md`)
	- содержимое `specs_dir/**` (но может безопасно перенести директорию при `--specs-root` или точном `--specs-dir`)
	- содержимое `specs_dir/<slug>/plan/**`
	- содержимое `archive_dir/**` (но может безопасно перенести директорию при `--specs-root` или точном `--archive-dir`)

Lean-модель артефактов теперь является дефолтной для generated guidance и readiness checks. В существующих feature package ещё могут лежать legacy `summary.md`, `spec.digest.md` или `plan.digest.md`, но refresh их больше не требует, а новые workspace на них не опираются.

Примеры:

```bash
speckeep refresh my-project
speckeep refresh my-project --shell powershell --agents claude --dry-run
speckeep refresh my-project --agent-lang ru --json
```

	Важные флаги:

	- `--lang`, `--docs-lang`, `--agent-lang`, `--comments-lang` переопределяют существующие language settings из config
	- `--shell` переопределяет семейство генерируемых workflow scripts
	- `--constitution-file` переопределяет путь к конституции в config (и безопасно переносит существующий файл, когда это возможно)
	- `--specs-root` задаёт `<root>/active` + `<root>/archived` и безопасно переносит существующие директории, когда это возможно
	- `--specs-dir` переопределяет `paths.specs_dir` точно (и безопасно переносит существующую директорию спецификаций, когда это возможно)
	- `--archive-dir` переопределяет `paths.archive_dir` точно (и безопасно переносит существующую директорию архива, когда это возможно)
	- `--agents` переопределяет набор включенных project-local agent targets
	- `--dry-run` показывает pending changes без записи на диск
	- `--json` выводит результат refresh в JSON

### `speckeep add-agent [path]`

Добавляет один или несколько agent targets в уже инициализированный проект.

```bash
speckeep add-agent my-project --agents claude --agents codex
```

### `speckeep list-agents [path]`

Показывает включенные agent targets из `.speckeep/speckeep.yaml`.

### `speckeep remove-agent [path]`

Отключает один или несколько agent targets и удаляет их generated files.

### `speckeep cleanup-agents [path]`

Удаляет осиротевшие agent artifacts, которые больше не соответствуют включенным targets в config.

## Миграция Существующих Feature Packages

Если в активных feature folders у вас ещё лежат `summary.md`, `spec.digest.md` или `plan.digest.md`:

- их можно временно оставить; текущие prompts и checks по умолчанию их игнорируют
- считайте карточку (`do.md`) дефолтной единицей; `spec.md` + `tasks.md` — package-полоса
- важный recap-контекст лучше перенести в `tasks.md` `## Implementation Context`
- `.speckeep/constitution.summary.md` стоит сохранить как компактный policy layer
- перед нормализацией старых feature packages сначала выполните `speckeep refresh . --dry-run`, чтобы увидеть managed changes без записи

### `completed`-архив теперь требует proof

С 1.4.1 архив со статусом `completed` строго гейтится: нет открытых задач, у каждой `[x]` есть валидный `Proof:`, verify-policy соблюдена. `Proof:`, указывающий на отсутствующий файл, отклоняется. Если у старой фичи нет пригодного evidence, добавьте строки `Proof:` или отложите её с non-completed статусом и причиной:

```bash
speckeep archive legacy-feature . --status deferred --reason "pre-1.4 work without proof"
```

### `speckeep doctor [path]`

Проверяет здоровье workspace.

`doctor` сообщает о project-pinned `.speckeep/bin/speckeep`, но не исполняет его (health-check не должен запускать код из репозитория). Отсутствие — не finding; читается только версия **глобального** бинаря, и глобальный 1.x даёт warning, потому что он затеняет v2.

`doctor` выводит:

- `error` для отсутствующих обязательных файлов и невалидных значений config
- `warning` для orphaned agent artifacts, которые все еще лежат на диске
- `warning` для нестандартных имен веток Git
- `ok`, когда workspace выглядит здоровым

Используй `--json`, если нужен machine-readable output для automation и CI.

`doctor` также предупреждает, если `REPOSITORY_MAP.md` вырос больше ~80 непустых строк при наличии модульных бандлов — это файловый инвентарь, его место в `module-context/context.md`. Он также предупреждает, если в архивном `summary.md` нет `goal:` (закрытие становится нечитаемым), и сообщает о несоответствиях бандла: модуль с `module-context/changelog/`, но без `module-context/context.md` (включая legacy `CONTEXT.md` рядом с новой историей), и папка `changelogs/`, которую `speckeep log` не читает.

### `speckeep dashboard [path]`

Отображает визуальный дашборд всех активных фич в проекте.

Дашборд включает:

- Слаг фичи
- Текущую фазу workflow
- Процент прогресса реализации
- Статус (READY/BLOCKED)
- Текущую ветку Git (с пометкой `!!` при несоответствии слагу фичи)

Опции:

- `--all` — включить архивные фичи
- `--archived` — показать только архивные фичи
- `--json` — машинный вывод

```bash
speckeep dashboard
speckeep dashboard --all
speckeep dashboard --archived --json
```

### `speckeep feature <slug> [path]`

Показывает подробную workflow-карточку одной фичи.

Текстовый вывод включает:

- текущую фазу и `ready_for`
- наличие карточки рядом с артефактами пакета
- статус inspect и verify, если отчеты существуют
- прогресс задач, если существует `tasks.md`
- сгруппированные workflow-findings
- короткую подсказку `focus` о наиболее вероятном следующем действии

`ready_for` — внутренний следующий шаг (`implement`, `verify`, `archive`); `speckeep check` переводит его в команду (`/spk-do`, `/spk-audit evidence`, `speckeep archive`).

Используй `--json`, чтобы получить структурированное состояние и feature-local findings.

### `speckeep feature repair <slug> [path]`

Исправляет безопасные feature-local проблемы speckeep.

Сейчас repair умеет:

- переносить flat spec artifacts (`specs/<slug>.md`) в канонический directory layout (`specs/active/<slug>/spec.md`)
- переносить plan artifacts из старого layout `plans/<slug>/` в `specs/active/<slug>/`

Используй `--dry-run`, чтобы посмотреть изменения без применения, и `--json` для структурированного вывода.

### `speckeep status <slug> [path]`

Компактное состояние фичи: текущая фаза, `ready_for`, флаг blocked, наличие артефактов, счётчики задач и следующая slash-команда. Самый дешёвый способ возобновить сессию: карточка или `tasks.md` показывают, откуда продолжать, а `/spk-do` подхватывает с первой открытой задачи.

`--next` печатает одну JSON-строку для скриптов и агентов: `{"slug","phase","open","next","blocked","blockers"}`. `blockers` содержит сообщения ошибок `check` и branch mismatch; при `blocked` команда выходит с кодом 1, но строку всё равно печатает. `--brief` печатает одну человеческую строку вместо панелей: `slug  phase  done/total  next: …`.

```bash
speckeep status export-report
speckeep status export-report --brief
speckeep status export-report --json
speckeep status export-report --next --json
```

### `speckeep features [path]`

Показывает workflow-состояние по всем найденным фичам.

Текстовый вывод суммирует:

- фазу и `ready_for`
- наличие карточки рядом с артефактами пакета
- verdict для inspect и verify
- прогресс задач
- сгруппированные issue counts
- наличие артефактов

Используй `--json`, если нужен machine-readable output.

### `speckeep migrate [archive-layout|module-layout] [path]`

Запускает безопасные project-wide миграции speckeep.

Сейчас основная область миграции — каноникализация legacy inspect reports по всему проекту. `--module-layout` переносит legacy-бандлы `.agent/` в `module-context/` и никогда не сливает с существующим `module-context/` (конфликт печатается). `--archive-layout` переключает на отдельную миграцию: каждый legacy-снимок `<slug>/<date>` переезжает в `<date>/<slug>`, существующий канонический снимок не перезаписывается (при коллизии появляется каталог с `-HHMMSS`), пустые slug-каталоги удаляются. `--dry-run` печатает перемещения без изменений.

```bash
speckeep migrate archive-layout --dry-run
speckeep migrate archive-layout
speckeep migrate module-layout --dry-run
```

### `speckeep list-specs [path]`

Показывает список spec slug'ов из `specs_dir/` (по умолчанию: `specs/active/`).

### `speckeep show-spec <name> [path]`

Печатает одну спецификацию по slug.

### `speckeep check <slug> [path]`

Показывает готовность одной фичи и точное следующее действие.

Вывод включает наличие артефактов, вердикт inspect и verify, прогресс задач, точную следующую slash-команду и компактную сводку structured checks, если phase-specific readiness checks уже дали категоризированные findings. Package-спека без шапки `Context:` получает `context_manifest_missing`; шапка со ссылкой на `module-context/context.md` (или legacy `.agent/context.md` / `CONTEXT.md`), которого больше нет, — `context_reference_missing`. Warning `docs_sync_missing` появляется, когда `Touches:` затрагивает entrypoints (`cmd/`, `migrations/`, `deploy/`, `main.py`, `Dockerfile`, `package.json`, ...), но ни `README.md`, ни `REPOSITORY_MAP.md`, ни `docs/` не затронуты.

Для package прогресс показывает фазы (`0/20 done (20 open) · 4 phases`), а при 10+ задачах появляется hint, что число задач не лимит и дробить нужно только по независимому deliverable.

Используй `--all`, чтобы проверить все фичи одной таблицей. Выходит с кодом 1, если хоть одна фича заблокирована.
Используй `--json` для машинно-читаемого вывода в CI, включая `check_summary` и `check_findings`, когда они доступны.
`--brief` — формат для агента: одна строка с вердиктом, прогрессом задач и следующей командой, затем максимум три findings — без панелей и повторяющихся detail-строк.

```bash
speckeep check export-report
speckeep check export-report my-project --json
speckeep check my-project --all
speckeep check my-project --all --json
```

### `speckeep context <slug> [path]`

Показывает оценку контекстного бюджета фичи: сколько токенов даёт каждый артефакт (constitution summary, spec, карточка, inspect, plan, tasks, data model, verify), итог и предупреждение выше бюджета 16000 токенов. У фичи-карточки задачи показываются один раз — строкой карточки. Помогает заметить раздутый spec или слишком подробный plan до того, как они начнут стоить токенов в каждой сессии.

`--session` оценивает, что загружает одна сессия агента: always-on блок `AGENTS.md`, `constitution.summary.md`, справочник `rules.md`, промпт полосы, `REPOSITORY_MAP.md`, glossary, контексты затронутых модулей и свежие фрагменты истории, а также карточку/spec фичи. `--check` завершается с кодом 1, когда оценка превышает `--max-tokens` (по умолчанию 16000), так что CI может проверять бюджет токенов.

```bash
speckeep context export-report
speckeep context export-report --session
speckeep context export-report --session --check
speckeep context export-report --json
speckeep context --project .            # always-on блок + стартовый пакет + размеры промтов
speckeep context --project . --json
```

`--project` — режим сравнения: показывает managed-блок `AGENTS.md`, `constitution.summary.md`, стартовый пакет по полосам (always-on + промпт полосы; rules читается по требованию), `.speckeep/rules.md`, `commands.md` и все промты в байтах и примерных токенах. Удобно, чтобы замерить footprint до и после изменения.

### `speckeep trace [slug] [path]`

Читает записи `Proof:` из `tasks.md` и связывает их с ID задач и критериями приемки из `spec.md`. Исходный код больше не сканируется.

Формат записи `Proof:` для каждой завершенной задачи (`[x]`) в `tasks.md`:

- `Proof: <kind> <path> [<anchor>]`, где `kind` — одно из `code|test|docs|chore|command` (и `manual <path> <note>`), `path` — путь относительно корня репозитория, `anchor` — owning-функция/тест/тип (опционален, но рекомендуется). Для гейтов используйте `Proof: command exit=0 <команда>`; токен `exit=` обязателен, файл и anchor для `command` не нужны.

Примеры:

```text
Proof: code src/handlers/export.go ExportHandler
Proof: test src/tests/export_test.go TestExportFlow
Proof: docs docs/export.md
Proof: command exit=0 docker compose run --rm backend pytest
```

`Touches:` принимает каталоги и глобы: `backend/app/**`, `src/**/*.go`, `docs/`. `check` предупреждает (`touches_glob_empty`), только если глоб не находит ни одного файла; рекурсивный `**` работает и при маппинге изменённых файлов на задачи.

Команда отчитывается об осиротевших/дублирующихся/отсутствующих записях `Proof:`, об отсутствующих файлах и предупреждает о нерезолвящихся anchor'ах.

Используй `slug`, чтобы отфильтровать трассировку для конкретной фичи.
Используй `--tests`, чтобы показать только записи `Proof:` с `kind = test`.
Используй `--json` для машинно-читаемого вывода.

```bash
speckeep trace
speckeep trace export-report
speckeep trace export-report --tests
speckeep trace export-report my-project --json
```

### `speckeep trace <slug> --files [path]`

Показывает, что фича реально изменила, и связывает каждый изменённый файл с задачами и `AC-*`, которые его задекларировали через `Touches:`/`Proof:`.

- работает для активной фичи (считается из git, включая незакоммиченные tracked/untracked изменения) и для архивной (читается из `changes.json`; только закоммиченная история)
- показывает изменения вне задекларированных `Touches:` (`Unmapped`) и задекларированные поверхности, которые не менялись (`Declared but not changed`)
- исключает артефакты фичи и типовые vendored-директории
- `--json` отдаёт полный change set

```bash
speckeep trace export-report . --files
speckeep trace export-report my-project --files --json
```

### `speckeep trace --file <path> [path]`

Обратный поиск: какие спеки и задачи меняли файл. Ищет по активным фичам (git + `tasks.md`) и по архиву (`changes.json`) и показывает ID задач, `AC-*` и статус изменения.

```bash
speckeep trace --file src/handlers/export.go .
speckeep trace --file src/handlers/export.go my-project --json
```

### `speckeep trace init <slug> [path]`

Фиксирует коммит, от которого ответвилась фича, в `<specs_dir>/<slug>/trace-meta.json`. Это сохраняет атрибуцию изменений после merge и удаления feature-ветки.

- вызывается сразу после создания `feature/<slug>` (промпты spec/propose делают это)
- база по умолчанию — merge-base с `main`/`master`; переопределяется через `--base <ref>`
- идемпотентна: существующий пин сохраняется, `--force` перезаписывает

```bash
speckeep trace init export-report .
```

### `speckeep trace rebuild [slug] [path] --all`

Дозаполняет `changes.json` для архивных снапшотов, созданных до появления change attribution. Использует compact-указатель `snapshot.sha` или архивный `trace-meta.json`; снапшоты без commit pointer помечаются как skipped.

```bash
speckeep trace rebuild export-report .
speckeep trace rebuild --all .
```

### `speckeep converge <slug> [path]`

Дешёвый цикл закрытия для «почти готовых» фич: подтверждает, что каждая завершённая задача несёт валидный `Proof:` (существующий файл, резолвящийся anchor), каждый touched surface существует, а покрытие `AC-*` держится.

Это **легче `/spk-audit evidence`** — файл отчёта не создаётся. Когда остаются разрывы, команда выдаёт список структурированных находок и выходит с кодом 1; агент добавляет follow-up задачи (`## Converge Follow-ups` в `tasks.md` или `do.md`) и повторяет до `converged`, с жёсткой остановкой после 2 раундов правок.

Используй `--json` для машинно-читаемого вывода. Код выхода 1 — фича не сошлась.

```bash
speckeep converge export-report
speckeep converge export-report my-project --json
```

### `speckeep guard [path]`

Детерминированный CI-гейт для закрытия фич: падает (exit 1), когда хотя бы одна активная фича не готова к архивации — открытые задачи, отсутствующие `Proof:`, заблокированный inspect/verify или mismatch ветки.

Передавай `--slug <slug>`, чтобы ограничить проверку одной фичей. Используй `--json` для логов CI.

```bash
speckeep guard my-project
speckeep guard my-project --slug export-report
speckeep guard my-project --json
```

### `speckeep import <openspec|speckit> [path]`

Мигрирует feature packages из другой spec-системы в текущий speckeep workspace.

- **openspec**: читает `openspec/changes/<slug>/` и пересобирает `spec.md` (`RQ-*`/`AC-*` из блоков `### Requirement:` и `#### Scenario:`), `plan.md` из `design.md`, копирует `tasks.md` best-effort (с пометкой перегенерировать через `/spk-package <slug>`).
- **speckit**: читает `specs/<slug>/` и копирует `spec.md` / `plan.md` / `tasks.md`.

Существующие фичи speckeep никогда не перезаписываются — они сообщаются как пропущенные. Используй `--json` для машинно-читаемого вывода.

```bash
speckeep import openspec ./
speckeep import speckit ./spec-kit-project
speckeep import openspec . --json
```

### `speckeep risk <slug> [path]`

Оценивает риск по spec, если пакет есть, иначе по карточке, и рекомендует полосу: `card` или `package`. `--json` отдаёт факторы и счёт. Read-only эвристика, не гейт.

### `speckeep explore [path]`

Создаёт лёгкое exploration-workspace для неструктурированного исследования до появления карточки. Флаги: `--slug`, `--branch`, `--name`; slug по умолчанию берётся из текущей ветки. Используйте, когда требования неясны, затем переходите к `/spk-grill`, `/spk-do` или `/spk-package`.

### `speckeep schema`

Показывает полосы 2.0 и набор артефактов текущего пресета `workflow.schema`. `--show` делает то же самое явно.

`--set <preset>` переключает схему проекта:

- `default` — card-полоса + package-эскалация, аудит по требованию
- `research-first` — то же, но `research` перед `tasks` в package
- `lite` — только card-полоса

```bash
speckeep schema
speckeep schema --show
speckeep schema --set research-first
```

### `speckeep self check` / `speckeep self upgrade`

Управление установленным бинарником.

- `speckeep self check`: сообщает установленную версию против последнего GitHub-релиза (`--json` для машинного вывода). Read-only — завершается с 0.
- `speckeep self upgrade`: скачивает архив последнего релиза, проверяет sha256 по `sha256sum.txt` и заменяет запущенный бинарник на месте. На Windows или при недоступной записи в директорию установки выдаёт подсказку по ручной установке.

```bash
speckeep self check
speckeep self check --json
speckeep self upgrade
```

### `speckeep demo [path]`

Создаёт демо-workspace по указанному пути (по умолчанию: `./speckeep-demo`).

Workspace содержит проработанную карточку 2.0 (`export-report`): Goal, acceptance criteria, задачи и записи `Proof:` у закрытых задач, две задачи намеренно оставлены открытыми. `speckeep check export-report .` показывает готовность карточки и указывает на `/spk-do`, `speckeep trace export-report .` (и `--files`) работает в declared-режиме, а `speckeep doctor .` сообщает, что workspace здоров.

```bash
speckeep demo
speckeep demo ./my-demo --agents claude
```

Флаги: `--agents <targets>` выбирает генерируемые agent-артефакты, `--shell sh|powershell` — семейство скриптов.

### `speckeep export <slug> [path]`

Упаковывает все артефакты одной фичи в один markdown-документ.

Читает и конкатенирует: spec, inspect report, plan, tasks, data model, research, challenge report и verify report (пропускает отсутствующие файлы). Удобно для передачи полного контекста фичи ревьюеру или новой агентской сессии.

Используй `--output <file>`, чтобы записать в файл вместо stdout.

```bash
speckeep export export-report
speckeep export export-report my-project --output export-report-bundle.md
```

### `speckeep baseline <slug> [path]`

Записывает текущее содержимое путей из `Touches:` карточки (`do.md`) как `Baseline: worktree:<digest>`.

Агент не коммитит, поэтому commit-SHA baseline в do-lane быстро устаревает. Worktree-снимок делает `stale_evidence` честным: `check` предупреждает только если затронутый файл действительно изменился после снимка. После повторного прогона proof запустите `baseline` снова. Commit SHA, `HEAD` или имя ветки в `Baseline:` сохраняют сравнение по коммитам; `baseline_unsupported` появляется только для нерезолвящегося ref.

```bash
speckeep baseline export-report .
speckeep baseline export-report . --json
```

### `speckeep changes new <slug> [path]`

Читает карточку или `tasks.md`, резолвит каждый путь `Touches:` до его модуля и пишет по фрагменту-заготовке на владельца, у которого ещё нет записи `Card: <slug>`. Изменение без модулей использует `.speckeep/changelog/`; корневые/docs вместе с модулем — пункты в его фрагменте. Legacy-бандлы `.agent/` держат историю там же. Заготовка — заголовок, TODO-пункт и ссылка `Card:`; пункты заполняются по существу. Существующие фрагменты не трогаются.

```bash
speckeep changes new export-report . --dry-run
speckeep changes new export-report .
```

Когда фича доходит до закрытия, `check` предупреждает `module_history_missing` для затронутых модулей без фрагмента.

### `speckeep log [path]`

Read-only хронология: фрагменты `module-context/changelog/*.md` по модулям плюс архивные summary, новые сверху. Ничего не пишет, поэтому параллельные ветки не конфликтуют в общем changelog.

Фрагменты одного изменения несут один `Card:` и показываются одной строкой — `2 fragments (server/export, root)` — потому что изменение может задевать нескольких владельцев. `--verbose` раскрывает каждый фрагмент с путём; `--json` остаётся плоским списком.

```bash
speckeep log .
speckeep log . --since 2026-11-01 --module server/report_export
speckeep log . --slug export-report --json
```

### `speckeep task <list|next|show|add|edit|drop|close|reopen> <slug> [path]`

Детерминированные правки карточки или `tasks.md`: агенту не нужно вручную писать markdown задач. Каждый вызов меняет одну задачу и сохраняет остальное — переводы строк (LF или CRLF), UTF-8 BOM, отступы и посторонние секции.

```bash
speckeep task list export-report .
speckeep task close export-report T1.1 --proof "code server/report_export/handler.go ExportHandler"
speckeep task close export-report T1.4 --proof "command exit=0 go test ./tests/report_export/..."
speckeep task add export-report "Cover the empty state" --touches tests/report_export/
speckeep task reopen export-report T1.3
speckeep task next export-report .            # одна строка: T1.3 Add the toolbar button
speckeep task show export-report T1.3         # только блок этой задачи
speckeep task edit export-report T1.2 --title "Wire endpoint and validate the filter"
speckeep task drop export-report T1.4 --reason "covered by T1.1"
```

`close` сначала проверяет proof: `code`/`test`/`docs`/`chore`/`manual` требуют существующий файл (папка отклоняется, потому что `trace` сопоставляет proof с файлом), `command` — `exit=0`. `add` продолжает нумерацию последней фазы и вставляет задачу до следующей секции.

`edit` и `drop` — пара для сверки. `edit --title/--touches` переписывает строку задачи, не трогая чекбокс, id и `Proof:`. `drop --reason` удаляет задачу, вычищает её id из `## Acceptance Coverage` и записывает в `## Dropped` — снятая задача никогда не становится `[x]` с чужим proof. Если критерий приёмки теряет последнюю задачу, `drop` предупреждает, а `check` продолжает падать (`acceptance_without_task`), пока AC не обновят или не заменят. Запись в `## Dropped` без причины даёт `dropped_without_reason`. У всех подкоманд есть `--json` и `--dry-run`.

### `speckeep resume <slug> [path]`

Read-only пакет для следующего прохода: первая открытая задача, только её `Touches:`, контракт модуля и свежий фрагмент истории, команды проверки и blockers. Заменяет перечитывание карточки, карты и spec в начале каждого прохода.

```bash
speckeep resume export-report .
speckeep resume export-report . --json
```

### `speckeep where <path> [root]`

Объясняет путь: модуль-владелец (`module-context/context.md` или legacy `CONTEXT.md`), фрагменты истории, активные и архивные фичи, чьи `Touches:` покрывают путь (с id задач), ссылка на карту, команды `## Verify` и догадка о тестах. Принимает и `/`, и `\`.

```bash
speckeep where server/report_export/handler.go
speckeep where src\export . --json
speckeep where server/report_export --brief   # одна строка: модуль, владельцы, число проверок
```

### `speckeep checks <slug> [path]`

Объединяет command-proofs карточки, команды `## Verify` затронутых модулей и `workflow.checks` из `.speckeep/speckeep.yaml`. Без `--run` только печатает, с `--run` выполняет каждую напрямую (`exec`, без shell) — одинаково на Linux, macOS и Windows. `--quiet` оставляет строки `ok`/`fail` и убирает хвост вывода, чтобы красный suite не заливал контекст агента.

`--log <dir>` пишет воспроизводимую запись на проверку: `command.txt`, `stdout.log`, `stderr.log`, `exit.txt` и `meta.json` (cwd, время старта, длительность, timeout, имена env — без значений). `--timeout` ограничивает проверку, `--env KEY=VALUE` добавляет переменные. Ссылайся на лог через `Proof: manual <path>`: command-proof — только для проверок, которые можно повторить локально. Команды с shell-синтаксисом не выполняются, а помечаются. При провале код выхода ненулевой.

```bash
speckeep checks export-report .
speckeep checks export-report . --run
```

### `speckeep fix <slug> [path]`

Read-only диагностика дрейфа с явным режимом починки. Сообщает о путях `Touches:` вне `Scope In:`, отсутствующем или устаревшем `worktree:` baseline, затронутых модулях без фрагмента `module-context/changelog/` для этой карточки, `Proof:` с исчезнувшим файлом/анкором, несовпадении ветки и недостающих секциях карточки.

Записываются только первые два пункта и только с `--apply`: список scope получает уже объявленный путь, baseline пересчитывается. Остальное печатает команду для починки — evidence и история не выдумываются.

```bash
speckeep fix export-report .
speckeep fix export-report . --apply
speckeep fix export-report . --json
speckeep fix export-report . --brief          # одна строка: N auto, M manual
```

### `speckeep archive <slug> [path]`

При успехе печатает максимум две подсказки: модуль, который держит историю без `module-context/context.md` (`/spk-module-context <path>`), и закрытие без фрагмента `module-context/changelog` (`/spk-module-changes <slug>`). Подсказки никогда не блокируют закрытие.

Переносит feature package в `<archive_dir>/<YYYY-MM-DD>/<slug>/` (по умолчанию `specs/archived/`). Если этот slug уже архивировали в тот же день, снимок уходит в `<YYYY-MM-DD>-<HHMMSS>/<slug>/`, чтобы не затереть историю; старая схема `<slug>/<date>` остаётся читаемой. Archive — способ закрытия по умолчанию: не мерджит, не коммитит и не пушит.

Каждый снимок получает человеческий `summary.md` (goal, `## What shipped` с критериями приёмки). Общего архивного `CHANGELOG.md` намеренно нет: параллельные ветки конфликтовали бы в нём. Историю читает `speckeep log`, объединяя архивные summary и фрагменты модулей.

Статусы:

| Статус | Гейты |
|---|---|
| `completed` (по умолчанию) | нет открытых задач, валидный `Proof:` у каждой `[x]`, verify-policy соблюдена; `verify.md` со статусом ≠ `pass` блокирует |
| `superseded`, `abandoned`, `rejected`, `deferred` | пропускают эти гейты; требуют явный `--reason` |

Флаги:

- `--status <status>` — статус архива (по умолчанию `completed`)
- `--reason "<text>"` — обязателен для non-completed статусов
- `--compact` — хранить `summary.md` + git-указатель (`snapshot.sha`) вместо копий артефактов; требует git-репозиторий и **чистый worktree** (указатель не сохраняет незакоммиченные артефакты)
- `--committed-only` — записать в `changes.json` только закоммиченную историю (по умолчанию архив учитывает и незакоммиченный worktree)
- `--copy` — оставить оригиналы на месте (copy-only)
- `--restore` — восстановить архивную фичу вместо архивации
- `--json` — машинный вывод

```bash
speckeep archive export-report .
speckeep archive export-report . --status deferred --reason "ждём API v2"
speckeep archive export-report . --compact
speckeep archive export-report . --restore
```

### `speckeep finish <slug> [path]`

Локальное закрытие: архивирует завершённую фичу, коммитит архивный снимок на feature-ветке, мерджит ветку в базовую через `--no-ff` и удаляет локальную feature-ветку. С `--commit` код и архив попадают в один feature-коммит (плюс merge); `--squash` превращает фичу в один коммит на target-ветке.

Предусловия: archive-ready (`Proof:` у каждой `[x]` задачи, verify-policy соблюдена), checked out feature/hotfix-ветка, чистое worktree (или `--commit`) и существующая **локальная** target-ветка (по умолчанию `main`, затем `master`; переопределяется `--into`, например `--into dev`).

Флаги:

- `--into <branch>` — target-ветка
- `--branch <name>` — feature/hotfix-ветка (по умолчанию `feature/<slug>` или `hotfix/<slug>`)
- `--keep-branch` — не удалять локальную feature-ветку после merge
- `--stack` — мерджить в ближайшую ветку-предок (стопка фич), а не в `main`/`master`; подсказывает следующую команду `finish` для родителя
- `--commit` — закоммитить scope фичи до архивации: раскрытые `Touches:`, артефакты фичи и бандлы `module-context/`. Всё остальное отклоняется, поэтому агент может закрыть без ручного коммита
- `--allow-unmapped` — с `--commit` включить в коммит изменения вне scope (tooling-файлы помечаются)
- `--squash` — сжать фичу в один коммит на target-ветке (без merge-коммита); feature-ветка удаляется
- `--dry-run` — проверить и показать план без изменений
- `--json` — машинно-читаемый вывод

Никогда не делает push и не удаляет remote-ветки. Используйте `speckeep archive`, если merge идёт через PR, или для deferred/abandoned фич.

```bash
speckeep finish export-report .
speckeep finish export-report . --into main
speckeep finish export-report . --into dev
speckeep finish export-report . --stack
speckeep finish export-report . --commit --dry-run
speckeep finish export-report . --commit
```

### `speckeep list-archive [path]`

Выводит архивированные фичи из `archive_dir/` (по умолчанию: `specs/archived/`). `--verbose` добавляет goal из summary; показывается самый свежий снимок каждого slug.

Показывает одну запись на slug (последний снимок) со статусом, датой архивации и причиной. Записи отсортированы по дате по убыванию. Статусы выделены цветом: `completed` — зелёный, `deferred` — жёлтый, `abandoned` и `rejected` — красный.

Флаги:

- `--status` — фильтровать по статусу: `completed`, `superseded`, `abandoned`, `rejected`, `deferred`
- `--since <YYYY-MM-DD>` — показать архивы начиная с указанной даты
- `--json` — вывод в JSON для автоматизации и CI

```bash
speckeep list-archive
speckeep list-archive my-project --status deferred
speckeep list-archive my-project --since 2026-01-01
speckeep list-archive my-project --json
```
