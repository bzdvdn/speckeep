#!/bin/sh

set -eu

SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
ROOT_DIR="$(CDPATH= cd -- "$SCRIPT_DIR/../.." && pwd)"
PROJECT_BIN="$ROOT_DIR/.speckeep/bin/speckeep"

if [ "${SPECKEEP_BIN:-}" != "" ]; then
  if command -v "$SPECKEEP_BIN" >/dev/null 2>&1; then
    exec "$SPECKEEP_BIN" "$@"
  fi
  if [ -x "$SPECKEEP_BIN" ]; then
    exec "$SPECKEEP_BIN" "$@"
  fi
  echo "ERROR: SPECKEEP_BIN is set but could not be resolved: $SPECKEEP_BIN" >&2
  echo "Set SPECKEEP_BIN to an executable path or command name, or add speckeep to PATH." >&2
  exit 1
fi

if [ -x "$PROJECT_BIN" ]; then
  exec "$PROJECT_BIN" "$@"
fi

if command -v speckeep >/dev/null 2>&1; then
  exec speckeep "$@"
fi

echo "ERROR: speckeep CLI not found." >&2
echo "Set SPECKEEP_BIN to an executable path or add speckeep to PATH." >&2
exit 1
