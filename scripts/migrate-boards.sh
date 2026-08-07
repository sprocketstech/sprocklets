#!/usr/bin/env bash
# Import legacy KiCad projects into new board directories, then build.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
# shellcheck source=lib/board-hardware.sh
source "$SCRIPT_DIR/lib/board-hardware.sh"
LEGACY_ROOT="${LEGACY_ROOT:-$ROOT/../old/sprocklets}"

BOARDS=("$@")
if [[ ${#BOARDS[@]} -eq 0 ]]; then
  BOARDS=(
    P-USB-CP P-PGM-FT C-ESP-12 G-TCL-KT
    S-SPC-01 S-CRN-01 S-CRN-02 S-TRM-01 S-TRM-02
  )
fi

echo "==> migrate from $LEGACY_ROOT"
run_sboardc migrate --legacy "$LEGACY_ROOT" "${BOARDS[@]}"

for board in "${BOARDS[@]}"; do
  echo "==> build $board"
  "$ROOT/scripts/build-hardware" "$board" || {
    echo "warning: build failed for $board (schematic/PCB may need manual fixes)" >&2
  }
done

echo "==> done"
