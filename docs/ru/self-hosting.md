# Self-Hosting и Разработка

## Разработка самого speckeep

Внутри репозитория speckeep сгенерированный `/.speckeep/` — локальный development output и остаётся в gitignore; `AGENTS.md` закоммичен и поддерживается вручную, поэтому самому репозиторию generated workspace не нужен. Smoke-тесты идут на одноразовом workspace от `speckeep demo`.

## Рекомендуемый локальный цикл

```bash
go test ./...
go build -o bin/speckeep ./src/cmd/speckeep
./bin/speckeep demo /tmp/speckeep-demo --agents claude
./bin/speckeep doctor /tmp/speckeep-demo
./bin/speckeep doctor /tmp/speckeep-demo --json
sh scripts/release-check.sh --quick
```

`release-check.sh` — тот же end-to-end гейт, что гоняет CI: статический анализ, Go-сьюты, demo workspace со всеми agent targets, readiness и trace фичи, archive-цикл, идемпотентность refresh и `doctor`.

## Текущее Покрытие Тестами

В репозитории уже есть unit-тесты для:

- загрузки config, defaults, save и path resolution
- инициализации проекта и lifecycle-операций для агентов
- health-check логики через `doctor`
- списка spec, чтения spec и создания файлов из шаблонов
- согласованности локализованных template assets
- генерации agent files
- CLI-поведения на уровне команд

## Зачем нужны `doctor` и `cleanup-agents`

Когда ты тестируешь несколько agent targets, в проекте легко остаются stale generated files. speckeep разделяет эти задачи:

- `remove-agent` обновляет config и удаляет файлы для выбранных включенных targets
- `cleanup-agents` удаляет leftover artifacts для targets, которые уже не включены
- `doctor` показывает missing files как `error`, а leftover artifacts как `warning`

## Источники истины

Главные источники истины в этом репозитории:

- `src/` для Go-кода
- `src/internal/templates/assets/lang/` для локализованных generated assets
- `README.md` для краткого позиционирования продукта
- `MVP.md` для текущей продуктовой модели
- `docs/` для расширенной документации
