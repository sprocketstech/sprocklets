# Shared helpers for cog firmware build/flash scripts.
# shellcheck shell=bash

board_firmware_root() {
  local lib_dir
  lib_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
  echo "$(cd "$lib_dir/../.." && pwd)"
}

find_firmware_project() {
  local root="$1"
  local board="$2"
  local candidate
  for candidate in \
    "$root/boards/cogs/$board/firmware" \
    "$root/boards/controllers/$board/firmware" \
    "$root/boards/power/$board/firmware" \
    "$root/boards/structure/$board/firmware"
  do
    if [[ -d "$candidate" ]]; then
      echo "$candidate"
      return 0
    fi
  done
  return 1
}

firmware_obj_dir() {
  echo "$(board_firmware_root)/obj/$1/firmware"
}

firmware_bin_dir() {
  echo "$(board_firmware_root)/bin/$1"
}

firmware_hex_path() {
  echo "$(firmware_bin_dir "$1")/firmware.hex"
}

firmware_manifest_path() {
  echo "$(firmware_bin_dir "$1")/firmware.manifest"
}

read_manifest_var() {
  local manifest="$1"
  local key="$2"
  grep -E "^${key}=" "$manifest" | head -1 | cut -d= -f2- | tr -d '\r'
}

parse_platformio_fuse() {
  local ini="$1"
  local key="$2"
  grep -E "^[[:space:]]*board_fuses\.${key}[[:space:]]*=" "$ini" 2>/dev/null | head -1 | sed -E 's/.*=[[:space:]]*//; s/[[:space:]]*(;.*)?$//'
}

write_firmware_manifest() {
  local board="$1"
  local project_dir="$2"
  local env_name="${3:-attiny85}"
  local bin_dir manifest ini
  bin_dir="$(firmware_bin_dir "$board")"
  manifest="$(firmware_manifest_path "$board")"
  ini="$project_dir/platformio.ini"
  mkdir -p "$bin_dir"

  local lfuse hfuse efuse
  lfuse="$(parse_platformio_fuse "$ini" lfuse)"
  hfuse="$(parse_platformio_fuse "$ini" hfuse)"
  efuse="$(parse_platformio_fuse "$ini" efuse)"

  local mcu part
  mcu="$(grep -E '^[[:space:]]*board_build\.mcu[[:space:]]*=' "$ini" 2>/dev/null | head -1 | sed -E 's/.*=[[:space:]]*//; s/[[:space:]]*(;.*)?$//' || true)"
  if [[ -z "$mcu" ]]; then
    mcu="$(grep -E '^[[:space:]]*board[[:space:]]*=' "$ini" 2>/dev/null | head -1 | sed -E 's/.*=[[:space:]]*//; s/[[:space:]]*(;.*)?$//' || true)"
  fi
  mcu="${mcu:-attiny85}"
  case "$mcu" in
    attiny85) part=t85 ;;
    *) part="$mcu" ;;
  esac

  local programmer
  programmer="$(grep -E '^[[:space:]]*upload_protocol[[:space:]]*=' "$ini" 2>/dev/null | head -1 | sed -E 's/.*=[[:space:]]*//; s/[[:space:]]*(;.*)?$//' || true)"
  programmer="${programmer:-usbasp}"

  cat >"$manifest" <<EOF
board=$board
env=$env_name
mcu=$mcu
avrdude_part=$part
programmer=$programmer
lfuse=$lfuse
hfuse=$hfuse
efuse=$efuse
hex=firmware.hex
elf=firmware.elf
EOF
}

firmware_build_dir() {
  local obj_dir="$1"
  local env_name="${2:-attiny85}"
  local candidate
  for candidate in \
    "$obj_dir/build/$env_name" \
    "$obj_dir/$env_name"
  do
    if [[ -f "$candidate/firmware.hex" ]]; then
      echo "$candidate"
      return 0
    fi
  done
  return 1
}

copy_firmware_artifacts() {
  local board="$1"
  local obj_dir="$2"
  local env_name="${3:-attiny85}"
  local bin_dir build_dir
  bin_dir="$(firmware_bin_dir "$board")"
  build_dir="$(firmware_build_dir "$obj_dir" "$env_name" || true)"
  mkdir -p "$bin_dir"

  if [[ -z "$build_dir" ]]; then
    echo "error: missing firmware.hex under $obj_dir (run build-firmware first)" >&2
    return 1
  fi
  cp -f "$build_dir/firmware.hex" "$bin_dir/firmware.hex"
  if [[ -f "$build_dir/firmware.elf" ]]; then
    cp -f "$build_dir/firmware.elf" "$bin_dir/firmware.elf"
  fi
}

find_avrdude() {
  if [[ -n "${AVRDUDE:-}" && -x "$AVRDUDE" ]]; then
    echo "$AVRDUDE"
    return 0
  fi
  if command -v avrdude &>/dev/null; then
    command -v avrdude
    return 0
  fi
  local pio_home="${PLATFORMIO_CORE_DIR:-$HOME/.platformio}"
  local candidate="$pio_home/packages/tool-avrdude/bin/avrdude"
  if [[ -x "$candidate" ]]; then
    echo "$candidate"
    return 0
  fi
  echo "error: avrdude not found (install PlatformIO AVR platform or set AVRDUDE)" >&2
  return 1
}

# ensure_sprkc builds the Go sprkc binary into obj/tools/.
# SPRKC overrides only when set to a path other than the local build output.
ensure_sprkc() {
  local root out
  root="$(board_firmware_root)"
  out="$root/obj/tools/sprkc"
  case "$(uname -s 2>/dev/null || true)" in
    MINGW*|MSYS*|CYGWIN*|Windows_NT) out="${out}.exe" ;;
  esac
  if [[ -n "${SPRKC:-}" && "$SPRKC" != "$out" ]]; then
    if [[ -x "$SPRKC" ]] || command -v "$SPRKC" &>/dev/null 2>&1; then
      return 0
    fi
    echo "error: SPRKC=$SPRKC not found" >&2
    return 1
  fi
  mkdir -p "$(dirname "$out")"
  echo "==> go build sprkc -> $out"
  (cd "$root" && go build -o "$out" ./tools/sprkc/cmd/sprkc)
  SPRKC="$out"
  export SPRKC
}

# run_sprkc invokes sprkc (builds from tools/sprkc when needed).
run_sprkc() {
  ensure_sprkc
  "$SPRKC" "$@"
}
