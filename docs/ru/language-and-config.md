# Языки и Конфигурация

## Поддерживаемые языки

Сейчас speckeep поддерживает:

- `en`
- `ru`

## Языковые настройки

Основной config хранит четыре языковых значения:

```yaml
language:
  default: en
  docs: en
  agent: en
  comments: en
```

### `default`

Базовый язык, который используется, когда более точные настройки не переопределены.

### `docs`

Управляет языком текста генерируемых шаблонов и проектной документации — `constitution.md`, шаблонов spec, plan, tasks, карточки, сводок архива и проверок языковой политики. Заголовки секций в шаблонах всегда канонические английские (`## Goal`, `## Acceptance Criteria`, `## Scope`, `## Tasks`, `## Acceptance Coverage`, `## Verify`, …) независимо от языка `docs`, поэтому парсеры не зависят от локализации. Тело артефактов можно писать на языке `docs`; старые русские заголовки (`## Цель`, `## Критерии приемки`) остаются читаемыми для существующих артефактов.

### `agent`

Управляет языком ответов агента и пользовательского вывода. Сами инструкции
агенту — `.speckeep/rules.md`, `templates/prompts/`, сгенерированные skills и
блок `AGENTS.md` — всегда на английском: русские проекты платят за инструкции
столько же, сколько английские, а поддержка промптов остаётся в одном
источнике. Блок по-прежнему велит агенту отвечать на этом языке, а проектные
артефакты писать на языке `docs` с заголовками из шаблонов.

### `comments`

Фиксирует предпочитаемый язык новых или измененных комментариев в коде во время `implement`.

## Канонические BDD-маркеры

Даже когда `docs` установлен в `ru`, speckeep оставляет `Given / When / Then` каноническими acceptance markers. Остальной текст вокруг них должен следовать выбранному языку документации.

## Файл конфигурации

Основной config лежит в `.speckeep/speckeep.yaml`. Его создаёт `speckeep init`, а `speckeep refresh` поддерживает управляемые части в актуальном состоянии; правьте вручную только при осознанном изменении layout или политики.

```yaml
version: 1
project:
  name: my-project
  constitution_file: CONSTITUTION.md
runtime:
  shell: sh                # sh | powershell
paths:
  specs_dir: specs/active
  archive_dir: specs/archived
  templates_dir: .speckeep/templates
  scripts_dir: .speckeep/scripts
language:
  default: en
  docs: en
  agent: en
  comments: en
agents:
  update_agents_md: true
  agents_file: AGENTS.md
  targets: [claude]
workflow:
  verify: optional          # optional | required
trace:
  ignore:
    - vendor/
    - node_modules/
    - dist/
```

Ключевые настройки:

| Ключ | По умолчанию | Смысл |
|---|---|---|
| `paths.specs_dir` | `specs/active` | активные feature packages |
| `paths.archive_dir` | `specs/archived` | архивные снимки |
| `paths.templates_dir` | `.speckeep/templates` | сгенерированные шаблоны |
| `paths.scripts_dir` | `.speckeep/scripts` | сгенерированные helper-скрипты |
| `runtime.shell` | `sh` | семейство скриптов (`sh` или `powershell`) |
| `language.*` | `en` | язык docs / язык ответов агента / язык комментариев в коде |
| `agents.targets` | `[]` | включённые agent targets; управляются через `add-agent` / `remove-agent` |
| `agents.update_agents_md` | `true` | поддерживать управляемый блок в `AGENTS.md` |
| `workflow.verify` | `optional` | `required` делает `/spk-audit evidence` жёстким гейтом перед archive (`verify.md` должен быть `pass`) |
| `workflow.approvals` | `package` | `all` также останавливает `do` после `do.md` и ждёт явного «да» до кода |
| `trace.ignore` | `vendor/`, `node_modules/`, `dist/` | префиксы, исключаемые из change attribution |

Примечания:

- `init --specs-root <dir>` записывает `paths.specs_dir=<dir>/active` и `paths.archive_dir=<dir>/archived`. Явные `--specs-dir` / `--archive-dir` задают точные пути.
- Смена `paths` после init не переносит существующие файлы: перенесите их сами, затем выполните `speckeep doctor .` и `speckeep refresh .`.
- `templates.*` (включая `do`) и `scripts.*` переименовывают генерируемые файлы; оставляйте значения по умолчанию без конкретной причины.
- `workflow.schema` выбирает пресет графа зависимостей артефактов; см. `speckeep schema`.
- `speckeep doctor .` сообщает о расхождении config и workspace.
