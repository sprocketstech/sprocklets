# Shared helpers for board hardware build/export scripts.
# shellcheck shell=bash

board_hardware_root() {
  local lib_dir
  lib_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
  echo "$(cd "$lib_dir/../.." && pwd)"
}

find_board_sboard() {
  local root="$1"
  local board="$2"
  local sub candidate
  for sub in cogs controllers power structure; do
    candidate="$root/boards/$sub/$board/$board.sboard"
    if [[ -f "$candidate" ]]; then
      echo "$candidate"
      return 0
    fi
  done
  return 1
}

# list_all_boards prints sorted board names (one per line) under boards/{cogs,controllers,power,structure}/.
list_all_boards() {
  local root="$1"
  local sub board_dir name
  for sub in cogs controllers power structure; do
    [[ -d "$root/boards/$sub" ]] || continue
    for board_dir in "$root/boards/$sub"/*; do
      [[ -d "$board_dir" ]] || continue
      name="$(basename "$board_dir")"
      [[ -f "$board_dir/$name.sboard" ]] || continue
      echo "$name"
    done
  done | sort -u
}

# board_has_schematic returns 0 when the tht base schematic exists for a board.
board_has_schematic() {
  local root="$1"
  local board="$2"
  local sboard
  sboard="$(find_board_sboard "$root" "$board")" || return 1
  [[ -f "$(dirname "$sboard")/$board.kicad_sch" ]]
}

# ensure_sboardc builds the Go sboardc binary into obj/tools/.
# SBARDC overrides only when set to a path other than the local build output.
ensure_sboardc() {
  local root out
  root="$(board_hardware_root)"
  out="$root/obj/tools/sboardc"
  case "$(uname -s 2>/dev/null || true)" in
    MINGW*|MSYS*|CYGWIN*|Windows_NT) out="${out}.exe" ;;
  esac
  if [[ -n "${SBARDC:-}" && "$SBARDC" != "$out" ]]; then
    if [[ -x "$SBARDC" ]] || command -v "$SBARDC" &>/dev/null 2>&1; then
      return 0
    fi
    echo "error: SBARDC=$SBARDC not found" >&2
    return 1
  fi
  mkdir -p "$(dirname "$out")"
  echo "==> go build sboardc -> $out"
  (cd "$root" && go build -o "$out" ./tools/sboardc/cmd/sboardc)
  SBARDC="$out"
  export SBARDC
}

# run_sboardc invokes sboardc (builds from tools/sboardc when needed).
run_sboardc() {
  ensure_sboardc
  "$SBARDC" "$@"
}

board_bin_dir() {
  echo "$(board_hardware_root)/bin/$1"
}

variant_bin_suffix() {
  case "$1" in
    tht) echo tht ;;
    smt_0805) echo 0805 ;;
    smt_0402) echo 0402 ;;
    smt_*) echo "${1#smt_}" ;;
    *) echo "$1" ;;
  esac
}

board_pcb_path() {
  local board_dir="$1"
  local board="$2"
  local build="$3"
  if [[ "$build" == "tht" ]]; then
    echo "$board_dir/$board.kicad_pcb"
  else
    echo "$board_dir/$build/$board-$build.kicad_pcb"
  fi
}

board_step_path() {
  local bin_dir="$1"
  local board="$2"
  local build="$3"
  echo "$bin_dir/$board-$(variant_bin_suffix "$build").step"
}

list_board_builds() {
  local sboard="$1"
  grep -E '^[[:space:]]*build[[:space:]]+' "$sboard" | awk '{print $2}'
}

remove_legacy_bom_files() {
  local bin_dir="$1"
  local board="$2"
  rm -f "$bin_dir/$board.bom.xlsx"
  local sub
  for sub in tht 0805 0402 smt_0805 smt_0402; do
    rm -f "$bin_dir/$sub/$board.bom.xlsx"
    rm -f "$bin_dir/$sub/$board-$sub.bom.xlsx"
  done
}

remove_legacy_step_files() {
  local bin_dir="$1"
  local board="$2"
  rm -f "$bin_dir/$board.step"
  rm -f "$bin_dir/tht/$board.step"
  rm -f "$bin_dir/0805/$board.step"
  rm -f "$bin_dir/0402/$board.step"
}
