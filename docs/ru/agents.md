# Агенты

> **Поверхность 2.0:** генерируемый pack — `spk-do`, `spk-package`, `spk-audit`, `spk-grill`, `spk-repo-map`, `spk-module-context`, `spk-module-changes`, `spk-constitution`, `spk-glossary`. Роутер `sdd` и per-phase skills удалены; `speckeep refresh` убирает их остатки из существующих workspace.

## Поддерживаемые agent targets

speckeep умеет генерировать project-local command или prompt files для:

- `claude`
- `codex`
- `copilot`
- `cursor`
- `kilocode`
- `opencode`
- `trae`
- `windsurf`
- `roocode`
- `aider`
- `amazonq`
- `gemini`
- `jules`
- `cline`
- `devin`
- `goose`
- `refact`
- `codiumate`
- `qwen-code`
- `all`

### Уровни поддержки

Все таргеты используют один и тот же генератор (`agents/skill_pack.go`) и получают идентичный pack из восьми скиллов, так что каждый таргет функционально полон. Уровни ниже описывают только то, насколько активно проверяется экосистем-специфичная интеграция (конвенции директорий skills, особенности загрузчика) под реальное поведение инструмента:

- **Tier 1 — maintained-first**: `claude`, `cursor`, `codex`, `copilot`, `windsurf`, `opencode`. Им уделяется приоритетное внимание, когда меняется поведение экосистемы агентов (загрузчик skills, конвенции директорий).
- **Tier 2 — best-effort / community**: все остальные таргеты (`kilocode`, `trae`, `roocode`, `aider`, `amazonq`, `gemini`, `jules`, `cline`, `devin`, `goose`, `refact`, `codiumate`, `qwen-code`). Генерируются так же и должны работать, но экосистем-специфичные нюансы чинятся по репорту, а не отслеживаются проактивно.

Если вы используете Tier 2 таргет и находите несоответствие в том, как инструмент реально загружает skills — заведите issue: это и есть сигнал, который поднимает таргет на уровень выше.

### Слэш-вызов: что реально проверено

Каждый target получает одни и те же девять скиллов (`spk-do`, `spk-package`, `spk-audit`, `spk-grill`, `spk-repo-map`, `spk-module-context`, `spk-module-changes`, `spk-constitution`, `spk-glossary`) в своей `skills/`-эквивалентной директории. А вот работает ли реально `/spk-do` (или `@spk-do`) — зависит от того, как конкретно рантайм этого инструмента трактует Skills-директорию — это runtime-поведение вне контроля speckeep и оно отличается по инструментам. Все 19 таргетов теперь проверены индивидуально по официальной документации:

| Target | Вызывается по имени? | Заметки |
| --- | --- | --- |
| `claude` | Да, `/name` | Подтверждено по официальной документации Claude Code. |
| `cursor` | Да, `/name` | Подтверждено по официальной документации Cursor. |
| `qwen-code` | Да, `/name` | Подтверждено — Skills реально слэш-вызываемы, путь совпадает с текущим выводом speckeep (`.qwen/skills/`). |
| `codex` | Вероятно, `/name` | Skills слэш-вызываемы по докам OpenAI, но *канонический* задокументированный путь — `.agents/skills/`, не `.codex/skills/` — `.codex/skills/` задокументирован только в community-источниках и не подтверждён независимо как читаемый Codex CLI. |
| `copilot` | Да (CLI), `/name` | Подтверждено для Copilot **CLI** по официальной документации. У VS Code Copilot Chat своя отдельная документация "Agent Skills", паритет с ней не перепроверен. |
| `windsurf` | Нет через Skills — **да через сгенерированный Workflow** | Windsurf Skills загружаются автоматически или через `@mention`, никогда через `/`. speckeep также генерирует `.windsurf/workflows/spk-*.md` (реальный slash-механизм Windsurf), так что `/spk-do` там реально работает. |
| `opencode` | Нет через `/` — фазы через `/skills` | OpenCode Skills загружаются вызовом агентом tool `skill()`, никогда через `/`; палитра `/` строится из `.opencode/commands/*` и явно пропускает `source === "skill"`. speckeep **поставляет OpenCode в режиме skills-only**: дублирующий набор `.opencode/commands/spk-*.md` удалён, поэтому скиллы выбираются через `/skills`, а не набираются как `/spk-do`. |
| `cline` | Нет через Skills (`.clinerules/` — это контекст, не команды) — **да через сгенерированный Workflow** | speckeep также генерирует `.clinerules/workflows/spk-*.md` (реальный slash-механизм Cline, вызывается как `/spk-*.md`). |
| `amazonq` | Нет через `/`, но **да через сгенерированный Prompt с `@name`** | У Amazon Q Developer нет подтверждённого нативного Skills-ридера вообще (единственная официальная документация "Skills" принадлежит отдельному плагину "Agent Toolkit for AWS"). speckeep теперь пишет в реальный dotfile root `.amazonq/` (не `.q/` — старый путь, вероятно, никогда не читался) и генерирует `.amazonq/prompts/spk-*.md`, вызывается через `@spk-do`, не слэшем. |
| `gemini` | Нет через Skills — **да через сгенерированную TOML-команду** | Gemini CLI Skills — только model-invoked. speckeep также генерирует `.gemini/commands/spk-*.toml` (реальный формат команд Gemini — TOML, не markdown), так что `/spk-do` там реально работает. |
| `devin` | Нет, только `@skills:name` | Skills загружаются автоматически или через явное упоминание `@skills:name`, никогда через `/`. `.agents/skills/` — задокументированный канонический путь; `.devin/skills/` у speckeep — подтверждённо валидный fallback-путь, просто не основной. |
| `goose` | Нет, только meta-команда `/skills <name>` | Не вызывается напрямую как `/name` — доступ через `/skills <name>` или авто-триггер. Реальные slash-команды Goose — отдельная система "recipes" (параметризованные YAML-задачи с пользовательскими алиасами), которую speckeep не генерирует. `.agents/skills/` — канонический путь; `.goose/skills/` — подтверждённо валидный fallback. |
| `kilocode` | Не проверено / вероятно нет через Skills | Community-документация описывает Skills как только model-invoked, с реальными slash-командами по пути **`.kilo/commands/`** — но та же документация также намекает, что dotfile root продукта мог смениться с `.kilocode/` на `.kilo/`, что не подтверждено независимо. speckeep **не стал** менять `.kilocode/skills/` на основании одного источника; считайте эту строку открытой до подтверждения. |
| `roocode` | Нет, и плоского command-fallback не существует | Skills — только model-invoked. В отличие от Windsurf/Cline, у Roo Code нет задокументированного one-file-per-command механизма — единственная project-local конвенция (`.roo/rules/*.md`) — это конкатенированный свободный контекст, не вызываемый по отдельности. Сейчас у speckeep нет способа дать Roo Code реальный `/spk-do`. |
| `trae` | Не проверено, вероятно нет | Документация Trae описывает natural-language/авто-выбор триггеринг, а не `/name`. Открытый upstream issue также говорит, что drop-in `SKILL.md`-файлы могут не подхватываться автоматически без регистрации через UI/CLI Trae. |
| `aider` | N/A — нет Skills-загрузчика | Подтверждено: у Aider нет ни Skills, ни custom-slash-command механизма. Он читает `CONVENTIONS.md` только когда явно попросить (`/read`, `--read` или `.aider.conf.yml`) — существующий указатель `.aider/CONVENTIONS.md` остаётся верным подходом. |
| `jules` | N/A — механизма нет вообще | Jules — async/неинтерактивный агент; он читает только `AGENTS.md` (fallback на `README.md`) для контекста. Ни Skills, ни slash-команды не применимы — вывод `.jules/skills/` у speckeep сейчас не читается, но и не вредит. |
| `refact` | Не проверено, вероятно нет | Ни Skills, ни SKILL.md, ни project-local command-конвенции не найдено нигде в докам Refact.ai или на GitHub. Кастомизация там UI-driven ("AI Toolbox", `Alt+T`), а не repo-local файл. Вывод `.refact/skills/` у speckeep не подтверждён как читаемый вообще. |
| `codiumate` | Не проверено | **Продукт переименован**: CodiumAI → Qodo → "Codiumate" теперь называется "Qodo Gen". У Qodo есть система, совместимая с открытым Agent-Skills-стандартом, но ни один официальный источник не подтверждает установленный project-path или слэш-вызываемость — считайте неподтверждённым, не предполагайте паритет. |

Если у вас нужная команда не появляется на каком-то таргете — заведите issue с тем, что вы видите: это и есть сигнал, который переводит строку из "не проверено" в подтверждённую (или, как с windsurf/cline/amazonq/gemini, в target-специфичный фикс).

**`continue` убран из поддерживаемых таргетов.** Несколько вторичных источников сообщили, что Continue.dev был поглощён Cursor и свёрнут примерно в середине 2026 (репозиторий на GitHub переведён в read-only) — поддерживать генерацию для него не имеет смысла. `speckeep doctor` подсвечивает оставшийся вывод `.continue/skills/` с момента до удаления, а `speckeep refresh`/`cleanup-agents` его убирают; запись `continue`, оставшаяся в существующем `speckeep.yaml`, при следующем refresh тихо отбрасывается, а не приводит к ошибке.

## Куда пишутся файлы

Каждый target получает один и тот же набор из девяти самодостаточных скиллов в `<skills-dir-таргета>/`: `spk-do/`, `spk-package/`, `spk-audit/`, `spk-grill/`, `spk-repo-map/`, `spk-module-context/`, `spk-module-changes/`, `spk-constitution/`, `spk-glossary/`, задуманных как напрямую слэш-вызываемые — какие таргеты это реально подтверждают, см. таблицу выше:

- Claude: `.claude/skills/spk-*/`
- Codex: `.codex/skills/spk-*/`
- Copilot: `.github/skills/spk-*/`
- Cursor: `.cursor/skills/spk-*/`
- Kilo Code: `.kilocode/skills/spk-*/`
- OpenCode: `.opencode/skills/spk-*/` (skills-only; без генерации slash-команд)
- Trae: `.trae/skills/spk-*/`
- Windsurf: `.windsurf/skills/spk-*/` + `.windsurf/workflows/spk-*.md` (real slash mechanism)
- Roo Code: `.roo/skills/spk-*/`
- Aider: `.aider/skills/spk-*/` (+ указатель `.aider/CONVENTIONS.md`)
- Amazon Q: `.amazonq/skills/spk-*/` + `.amazonq/prompts/spk-*.md` (real mechanism, invoked with `@name`)
- Gemini: `.gemini/skills/spk-*/` + `.gemini/commands/spk-*.toml` (real slash mechanism)
- Jules: `.jules/skills/spk-*/`
- Cline: `.clinerules/skills/spk-*/` + `.clinerules/workflows/spk-*.md` (real slash mechanism)
- Devin: `.devin/skills/spk-*/`
- Goose: `.goose/skills/spk-*/`
- Refact: `.refact/skills/spk-*/`
- Codiumate: `.codiumate/skills/spk-*/`
- Qwen Code: `.qwen/skills/spk-*/`

Роутер-скилла нет: каждый `<target>/spk-*/SKILL.md` — свой top-level скилл, напрямую слэш-вызываемый (например `/spk-do`), а не доступный только через открытие моделью связанного файла — инлайнит тело канонического промпта из `.speckeep/templates/prompts/` плюс только одну строку-указатель на `AGENTS.md`, readiness-строку и ссылку на источник. Полный справочник команд лежит в `.speckeep/templates/commands.md` и читается только когда промпт не назвал команду. CLI остаётся детерминированным проверяющим остовом — скилл никогда не заменяет вердикты `check`/`guard`. Для инструментов, которые не индексируют skills-директорию автоматически (напр., Aider), генерируется один loader-указатель; managed-блок в `AGENTS.md` тоже всегда ссылается на скиллы.

## Always-on и on-demand

Managed-блок `AGENTS.md` намеренно короткий (~1.9 KB EN): полосы, порядок чтения, незыблемые правила и указатель. Всё остальное — verify-политика, правила закрытия, скрипты, trace, эскалация, детали end block — лежит в `.speckeep/rules.md` и читается только когда нужно. `speckeep context --project .` показывает оба footprint в байтах и примерных токенах.

## Агентская дисциплина

Генерируемая поверхность — девять скиллов:

- `/spk-do` — дефолтная one-pass карточка: одна `do.md` (Goal/AC/задачи/`Proof:`), без `spec.md`/`plan.md`/`tasks.md`.
- `/spk-package` — эскалация: `spec.md` + `tasks.md`, плюс opt-in `plan.md`, `data-model.md` или `contracts/`, когда изменение реально требует.
- `/spk-audit` — один независимый проверяющий: режимы `intent`, `evidence`, `diff`, `loop`, `scope`, `challenge`; только сообщает, никогда не переписывает.
- `/spk-grill` — опциональное интервью до работы: раскрывает design tree до появления артефактов (по умолчанию без файлов, cap 3 раунда / 12 вопросов).
- `/spk-repo-map` — ведёт `REPOSITORY_MAP.md` как топологию: модули с ролью в строку и указателями, entrypoints, cross-cutting файлы. Пофайловые детали остаются в `Key files` модуля; при наличии бандлов карта целится в ≤60 строк. Читай её раз за сессию; перечитывай только после изменения через `/spk-repo-map`.
- `/spk-module-context <path>` — агент читает папку и пишет/обновляет `<path>/module-context/context.md` плюс `module-context/README.md` (purpose, как устроен, контракты, gotchas); legacy `.agent/context.md` и `CONTEXT.md` остаются читаемыми. `REPOSITORY_MAP.md` указывает на бандл, чтобы агент, заходя в модуль/приложение, стартовал с его контекста.
- `/spk-module-changes <slug>` — пишет или восстанавливает по фрагменту на затронутый модуль в `<module>/module-context/changelog/`; история отдельно от контракта, старые фрагменты не редактируются.
- `/spk-constitution` — пишет и поддерживает конституцию проекта; `check`, `guard` и `archive` без непустой конституции блокируются.
- `/spk-glossary` — ведёт `.speckeep/glossary.md`, общий доменный язык.

Снятые фазовые команды (spec, inspect, plan, tasks, implement, verify, propose, resume, handoff, recap, rollback, research, diagnose, hotfix) больше не генерируются как скиллы. Авторинг и реализация теперь внутри `spk-package`, проверки — внутри `spk-audit`.

Каждый prompt должен:

- читать только минимально нужный контекст
- останавливаться при отсутствии prerequisites
- уважать configured reply language и documentation language: отвечать на языке `agent`, а проектные артефакты писать на языке `docs` с заголовками из шаблонов
- считать конституцию документом с наивысшим приоритетом

Сгенерированные skills включают:

- **Hint цепочки workflow**: `context → do (card) → archive` по умолчанию; `package` (`spec → [plan, опционально] → tasks → implement`) только по жёстким сигналам, затем `archive`. Hint не даёт агенту пропускать гейты и забегать вперёд. Неоднозначность — не повод эскалировать: задай один точечный вопрос и оставайся в карточке.
- **Дисциплина выполнения скриптов**: явная инструкция выполнять скрипты как shell-команды, доверять stdout/exit code и никогда не читать исходники скриптов
- **Lean skills**: каждый skill инлайнит свой prompt плюс одну строку-указатель на `AGENTS.md`, readiness-строку и ссылку на источник. Канонические cross-skill правила (scope, git safety, `Proof:`, escalation) живут в managed-блоке `AGENTS.md`, а не дублируются в каждом skill.
- **Маршрутизация новой работы**: обычный запрос без названной фазы идёт в `/spk-do`. Эскалация в `/spk-package` — только для нескольких модулей или фич, ломающего изменения или миграции схемы с backfill, согласования между сервисами или границы безопасности, либо AC, которые нельзя написать без выдумывания решений. В slash-command инструментах (Claude Code) вызывай скилл явно; в skill-инструментах (OpenCode, Cursor, Codex) агент выбирает его по описанию.

`/spk-do` и `/spk-package` должны оставаться branch-first:

- создавать или переключать `feature/<slug>` до записи карточки или `specs/active/<slug>/spec.md`, когда окружение это позволяет
- ветка, названная пользователем, становится рабочей, не меняя slug; сам артефакт остаётся branch-agnostic
- если запрос неоднозначен, охватывает несколько фич, похож на URL или пытается вывести одну фичу из нескольких изменений конституции — остановись и запроси одну конкретную фичу

`/spk-audit evidence` специально сделан легким, но покрывает две оси:

- он стартует от карточки или `tasks.md`
- он может использовать `.speckeep/scripts/verify-task-state.sh <slug>` как дешевый helper первого прохода
- обёртки `.speckeep/scripts/*` вычисляют корень проекта и передают его через `--root`, поэтому их можно запускать из любого текущего каталога
- более глубокие артефакты читаются только когда нужно подтвердить конкретный вывод
- помимо покрытия AC/evidence, он ревьюит реализованный diff на стандарты (дублирование, мёртвый код, неясные имена, необработанные ошибки, ослабленные тесты): не больше 10 находок в `## Review`, и только `blocker` переводит вердикт в `blocked`
- его задача — подтвердить готовность к архивированию или следующему refine-циклу, а не превращаться в тяжелый review engine

После аудита с вердиктом `pass` предпочитайте явный CLI-шаг `speckeep archive <slug> .`, чтобы архивирование оставалось вне reasoning-loop агента. Для `archive` статус по умолчанию — `completed`; для non-`completed` статусов нужен явный `--reason`. Для `completed` нормально (и дешево) сначала переиспользовать `verify-task-state.sh` перед созданием снимка.

Для локального merge workflow `speckeep finish <slug> .` оборачивает archive: merge `--no-ff` в базовую ветку и удаление локальной feature-ветки. Требует checked out feature/hotfix-ветку и либо чистое worktree, либо `--commit` для scoped-коммита; никогда не делает push и не удаляет remote-ветки. В промптах `archive` — основной close, `finish` — явный alt для запроса merge/close.

## Команды обслуживания

Управлять agent targets лучше через публичный CLI:

```bash
speckeep add-agent my-project --agents claude --agents cursor
speckeep list-agents my-project
speckeep remove-agent my-project --agents cursor
speckeep cleanup-agents my-project
speckeep doctor my-project
```
