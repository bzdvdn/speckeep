# Repository Map

## Entry Points
- `server/report_export/handler.go` — HTTP handler for the report export action

## Top-Level Code
- `server/report_export/` — CSV export handler
- `server/report_filters/` — report filter parsing
- `client/report_table_toolbar/` — report table toolbar and export action
- `tests/report_export/` — export parity and empty-state tests

## Modules & Context
- `server/report_export/` — CSV export handler; see `server/report_export/.agent/context.md` and `.agent/changelog/`
- `server/report_filters/` — filter parser; no context yet
- `client/report_table_toolbar/` — toolbar UI; no context yet

## Where To Edit
- CSV export behavior — `server/report_export/handler.go`
- Export button — `client/report_table_toolbar/`
- Export tests — `tests/report_export/`
