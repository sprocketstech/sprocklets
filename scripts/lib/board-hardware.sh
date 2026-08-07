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

ensure_sboardc() {
  if [[ -n "${SBARDC:-}" ]] && command -v "$SBARDC" &>/dev/null 2>&1; then
    return 0
  fi
  if command -v sboardc &>/dev/null; then
    SBARDC=sboardc
    export SBARDC
  fi
}

# run_sboardc invokes sboardc from PATH or via go run in the repo.
run_sboardc() {
  ensure_sboardc
  local root
  root="$(board_hardware_root)"
  if [[ -n "${SBARDC:-}" ]] && command -v "$SBARDC" &>/dev/null 2>&1; then
    "$SBARDC" "$@"
    return
  fi
  (cd "$root" && go run ./tools/sboardc/cmd/sboardc "$@")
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
