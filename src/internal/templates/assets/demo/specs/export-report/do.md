# Export report as CSV

Status: in-progress
Mode: card
Context: .speckeep/constitution.summary.md, REPOSITORY_MAP.md, server/report_export/module-context/context.md
Baseline: HEAD

## Goal
Let a user export the current filtered report view as CSV.
Out: XLSX export and scheduled exports.

## Acceptance Criteria
- AC-001 Given a report with visible rows When the user clicks "Export CSV" Then a CSV with headers and those rows downloads.
- AC-002 Given an empty report When the user clicks "Export CSV" Then a headers-only CSV downloads without an error.

## Scope
- In: server/report_export/, client/report_table_toolbar/, tests/report_export/
- Out: server/report_filters/

## Tasks
- [x] T1.1 Serialize the filtered rows as CSV — Touches: server/report_export/handler.go
      Proof: code server/report_export/handler.go ExportHandler
- [x] T1.2 Wire the export endpoint — Touches: server/report_export/handler.go
      Proof: code server/report_export/handler.go ExportHandler
- [ ] T1.3 Add the toolbar button — Touches: client/report_table_toolbar/README.md
- [ ] T1.4 Cover the empty state — Touches: tests/report_export/README.md
      Proof: test tests/report_export/README.md

## Acceptance Coverage
- AC-001 -> T1.1, T1.2, T1.3
- AC-002 -> T1.1, T1.4
