# Report Export

## Purpose
Renders the current filtered report view as a downloadable CSV.

## Responsibilities
Owns CSV serialization and the export HTTP handler.
Does not own report filtering or the table UI.

## How it works
1. The toolbar calls the export endpoint with the active filter state.
2. The handler reads the filtered rows and writes a CSV response.
3. Headers are always written; an empty result writes headers only.

## Key files
- `server/report_export/handler.go` — export handler

## Public contracts
- `ExportHandler` — the export HTTP entrypoint

## Gotchas
- Empty results must still produce a headers-only CSV.
- Keep filter parsing in `server/report_filters/`.
