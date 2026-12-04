# Demo kit

This folder contains reproducible demo assets for `speckeep` 2.0.

## Record the quick GIF

Prerequisites:

- `go`
- `vhs` (https://github.com/charmbracelet/vhs)
- `ttyd` and `ffmpeg` on `PATH` (VHS uses both to record the terminal)

From the repository root:

```bash
bash demo/scripts/record-quick.sh
```

Outputs:

- `demo/speckeep-demo.gif`

Temporary workspace:

- `demo/_work/` (gitignored)

The tape lands a 2.0 demo workspace with:

- a single `specs/active/export-report/task.md` card;
- `REPOSITORY_MAP.md` and `server/report_export/CONTEXT.md`;
- the 8-skill pack (`spk-do`, `spk-package`, `spk-audit`, `spk-grill`,
  `spk-repo-map`, `spk-module-context`, `spk-constitution`, `spk-glossary`);
- `speckeep check` / `trace` output over the card proofs.

The checked-in `speckeep-demo.gif` is re-recorded from this tape.
