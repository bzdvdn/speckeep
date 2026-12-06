# Примеры

> **2.0:** обычная работа идёт через `/spk-do` (одна карточка `do.md`). `/spk-package` — эскалация для multi-module, contract/data/security, cross-service или неясной работы. `/spk-audit` — независимая проверка. Рецепты 1.x (propose/spec/plan/tasks/implement/verify/resume/recap/...) сохранены в [документации 1.x](/v1/ru/examples).

## Быстрые сценарии использования

### Новый проект

```bash
mkdir billing-api && cd billing-api
speckeep init . --lang en --agents claude --shell sh
speckeep doctor .
```

`init` записывает `.speckeep/` (конфиг, шаблоны, скрипты), managed-блок в `AGENTS.md` и агентские скиллы. Затем создайте конституцию — без неё ничего не закрывается:

```text
/spk-constitution
```

Отвечайте за стек, который реально отгружаете. Конституция короткая и проверяемая: purpose, non-negotiables, стек/архитектура, workflow/DoD, ветвление, языки. Фаза также пишет `.speckeep/constitution.summary.md` объёмом ≤120 слов — только правила проекта (MUST/MUST NOT, проверки, docs sync); механика speckeep туда не попадает, она уже в `AGENTS.md` и `rules.md`.

Затем начните первую задачу:

```text
/spk-do add-health-endpoint
```

### Существующий проект

Не позволяйте агенту сканировать репозиторий через `ls`/`find`. Сначала постройте устойчивый контекст:

```text
/spk-repo-map
/spk-module-context src/billing
/spk-constitution
```

- `REPOSITORY_MAP.md` — только топология: указатели `## Modules & Context`, entrypoints, cross-cutting файлы. Пофайловые детали — в `Key files` модуля.
- `src/billing/module-context/context.md` — что делает модуль, его контракты, подводные камни.
- `CONSTITUTION.md` — неоспоримые правила.

После этого обычный запрос идёт сразу в `/spk-do`; агент читает карту и контекст затронутого модуля вместо того, чтобы выводить архитектуру заново каждую сессию.

### Закрытие прямо в чате

Не обязательно вводить CLI-команды вручную. Когда работа готова, `speckeep check` печатает намерение, которое принимает:

```text
verdict:  ready
next:     speckeep archive export-report .
reply:    archive
```

Ответ `archive` означает: архивировать пакет, затем смерджить через PR или вручную. Если доступен `speckeep finish`, строка становится `reply: archive | finish`, а `finish` означает: архивировать, закоммитить снимок, смерджить `--no-ff` в базовую ветку, удалить локальную ветку. `archive` — безопасный выбор по умолчанию.

## 1. One-pass карточка, от начала до конца

Запрос:

```text
/spk-do Let a user export the current filtered report view as CSV.
```

Агент создаёт `feature/export-report`, пишет `specs/active/export-report/do.md` и после proof фиксирует снимок через `speckeep baseline export-report .`:

```md
# Export report as CSV

Status: in-progress
Mode: card
Context: .speckeep/constitution.summary.md, REPOSITORY_MAP.md, server/report_export/module-context/context.md
Baseline: worktree:1a2b3c4d

## Goal
Let a user export the current filtered report view as CSV.
Out: XLSX export and scheduled exports.

## Acceptance Criteria
- AC-001 Given a report with visible rows When the user clicks "Export CSV" Then a CSV with headers and those rows downloads.
- AC-002 Given an empty report When the user clicks "Export CSV" Then a headers-only CSV downloads without an error.

## Scope
- In: server/report_export/, client/report_table_toolbar/
- Out: server/report_filters/

## Tasks
- [x] T1.1 Serialize the filtered rows as CSV — Touches: server/report_export/handler.go
      Proof: code server/report_export/handler.go ExportHandler
- [x] T1.2 Wire the export endpoint — Touches: server/report_export/handler.go
      Proof: test server/report_export/handler_test.go TestExportCSV
- [ ] T1.3 Add the toolbar button — Touches: client/report_table_toolbar/README.md
- [ ] T1.4 Cover the empty state — Touches: tests/report_export/README.md

## Acceptance Coverage
- AC-001 -> T1.1, T1.2, T1.3
- AC-002 -> T1.1, T1.4
```

Правила, которые важны в этом файле:

- у каждого `[x]` есть строка `Proof: <kind> <path> [<anchor>]` прямо под ним; `trace`, `doctor` и `archive` читают только эти строки;
- `Touches:` — это план; `git diff --name-only` — факт; всё, что не объяснено, — нарушение scope;
- лимита на число задач и строк нет: дробите по независимому deliverable/контракту, а не по числу задач.

Проверяйте готовность по ходу работы:

```text
$ speckeep check export-report .
verdict:  ready
next:     /spk-do export-report
checks:   warnings=1  warning_categories=readiness=1
detail:   warning [readiness] open tasks remain in specs/active/export-report/do.md
```

Когда закрывается последняя задача, та же команда предлагает закрытие:

```text
hint:     card looks closeable — run `speckeep archive export-report .`

verdict:  ready
next:     speckeep archive export-report .
reply:    archive
```

Закройте её:

```text
$ speckeep archive export-report .
║ status: completed
║ mode: move
║ archive_dir: .../specs/archived/2026-12-04/export-report
```

`--compact` хранит только `summary.md` плюс git-указатель `snapshot.sha` вместо копирования всех артефактов; `--restore` возвращает файлы. Паркуйте или отклоняйте работу через `--status deferred|superseded|abandoned|rejected --reason "<why>"` — эти статусы пропускают proof-гейты, поэтому они не способ обойти отсутствующий `Proof:`.

## 2. Package-полоса (эскалация)

Эскалируйте только по реальным сигналам: несколько модулей или фич, изменение публичного контракта/API/схемы или backfill, безопасность, межсервисное согласование или AC, которые нельзя написать без выдумывания решений.

```text
/spk-package Support idempotency keys on POST /invoices across the billing API and the payment worker.
```

Полоса пишет:

- `spec.md` — цель, AC (`AC-*`), scope, открытые вопросы;
- `tasks.md` — `Surface Map`, задачи с `Touches:` и `Proof:`, `## Implementation Context`, `## Acceptance Coverage`;
- только по требованию: `plan.md` (реальные дизайн-выборы, migration/rollout), `data-model.md`, `contracts/api.md`, `research.md`.

Держите `spec.md` ≤ ~80 строк; в `tasks.md` столько задач, сколько нужно deliverable. Дробите package только по независимому deliverable/контракту, никогда по числу задач или сессий.

Когда артефакты готовы, полоса останавливается на чекпоинте: показывает `spec.md`/`tasks.md` и покрытие AC, затем ждёт явного «да» до написания кода.

Реализация следует той же дисциплине: одна фаза за раз, минимальный diff, только `Touches:`, `Proof:` под каждой закрытой задачей:

```md
- [x] T2.1 Store the idempotency key with the invoice — Touches: billing/idempotency.go
      Proof: code billing/idempotency.go StoreKey
- [x] T2.2 Reject a replay with the stored response — Touches: billing/idempotency.go
      Proof: test billing/idempotency_test.go TestReplayReturnsStored
```

Закрытие тем же способом: `speckeep check` → `speckeep archive` (или `finish` для локального merge).

## 3. Рецепты аудита

`/spk-audit` — одна независимая проверка с режимами. Она сообщает; она никогда не переписывает код и не расширяет scope.

| Режим | Когда использовать | Результат |
|---|---|---|
| `intent` | до написания: ясна ли и проверяема ли карточка/spec? | findings, без вердикта |
| `evidence` | перед закрытием: у каждого AC/задачи есть наблюдаемое доказательство? | `pass` / `concerns` / `blocked` |
| `diff` | изменение написано, и нужен ревью на стандарты | ≤10 findings |
| `loop` | пробелы в доказательствах должны стать follow-up задачами и повториться | без файла отчёта; жёсткая остановка после 2 раундов |
| `scope` | граница кажется размытой | findings |
| `challenge` | нужно атаковать допущения перед коммитом | findings + минимальные fix'ы |

Примеры:

```text
/spk-audit intent partner-scheduling
/spk-audit evidence export-report
/spk-audit diff export-report
/spk-audit loop partner-scheduling
```

По умолчанию для готовой карточки или пакета — `evidence` + `diff`; для черновика — `intent`.

`evidence` читает строки `Proof:`, а не аннотации в исходном коде. Он отмечает открытые задачи, отсутствующее или устаревшее доказательство, пробелы в покрытии и поверхности `Touches:`, которых не существует. При `workflow.verify: required` запускайте его перед `archive` и сохраняйте отчёт в `verify.md`; иначе достаточно `speckeep check` плюс `Proof:`.

## 4. Навигация и общий язык

```text
/spk-repo-map
/spk-module-context src/billing
/spk-glossary
```

- `REPOSITORY_MAP.md` должен оставаться честным, когда меняются entrypoints или top-level структура. Он экономит больше токенов, чем любая оптимизация промпта: агенты читают его раз за сессию вместо globbing и перечитывают только после изменения самой карты.
- `module-context/context.md` — на модуль: назначение, как он работает, контракты, подводные камни. `REPOSITORY_MAP.md` ссылается на него и никогда его не дублирует; изменения — в `module-context/changelog/`.
- `.speckeep/glossary.md` фиксирует доменный язык один раз (`Invoice`, `Reconciliation`, `Export run`), чтобы агент перестал выдумывать синонимы. Его создаёт только `/spk-glossary`.

## 5. Оформление сырой идеи

```text
/spk-grill Add a way for partners to schedule ingestion with retry overrides.
```

Агент опрашивает frontier design tree раундами (по 1–5 вопросов, у каждого рекомендуемый ответ), сам находит факты и останавливается, когда frontier пуст или после жёсткого лимита **3 раунда / 12 вопросов**. Он не пишет файлы; в конце — решённые решения, открытые вопросы и следующая полоса: `/spk-do` для обычной задачи, `/spk-package`, когда идея охватывает несколько фич, ломает контракт или требует межсервисной работы.

## 6. Конституция для brownfield-проекта

```text
/spk-constitution
```

Входы: запрос плюс минимальный контекст репозитория, нужный, чтобы сформулировать ограничения. Выход: `CONSTITUTION.md` (путь из `project.constitution_file`) и компактная сводка.

Правило — «минимум проверяемых правил», а не манифест: без заглушек `TBD`, без философии. Когда документация и код расходятся, побеждают код и его проектный манифест, а расхождение записывается как Known Debt.

## 7. Guard в CI

`speckeep guard` — машинный гейт: exit 0 только когда каждая активная фича готова к архивации.

```yaml
- name: speckeep guard
  run: |
    go build -o bin/speckeep ./src/cmd/speckeep
    ./bin/speckeep guard .
```

В сочетании с `archive` при merge это не даёт ветке уйти в merge с открытыми задачами или недоказанной работой.

## 8. Импорт и обновление

```bash
speckeep import openspec ./
speckeep import speckit ./
```

Существующие директории фич никогда не перезаписываются; они сообщаются как `skipped`. Импортированный `tasks.md` — best-effort: перезапустите `/spk-package <slug>`, когда хотите, чтобы он был пересобран в текущем формате.

Обновление бинарника не трогает project-local промпты и скиллы:

```bash
speckeep self check
speckeep self upgrade
speckeep refresh . --dry-run
speckeep refresh .
speckeep doctor .
```

В 2.0 `refresh` также удаляет снятый `sdd`-роутер, per-phase скиллы и legacy phase prompts. `doctor` сообщает об отсутствующих файлах как об ошибках, а об оставшихся артефактах — как о предупреждениях.

## 9. Попробовать без проекта

```bash
speckeep demo ./speckeep-demo --agents claude
cd speckeep-demo
speckeep check export-report .
speckeep trace export-report .
speckeep doctor .
```

Демо — это проработанная карточка, где две задачи намеренно оставлены открытыми — достаточно, чтобы сразу увидеть `check`, `trace` и подсказки закрытия.
