# Sprocklets

Implementation repository for the [Sprocklets modular hardware ecosystem](../sprocklets_spec/). Board descriptions are written in a small DSL (`.part` / `.sboard`), compiled to KiCad schematics by **`sboardc`**, with PCB layout hand-edited in KiCad.

Normative specs (connectors, mechanical grid, protocol, naming) live in **`sprocklets_spec`**. This repo holds the component catalog, board DSL, **`sboardc`** and **`sprkc`** compilers (Go), firmware (`.sprk` + PlatformIO), and build scripts.

---

## Quick start

### Prerequisites

| Tool | Purpose | Install |
|------|---------|---------|
| **Go** 1.26+ | `sboardc` / `sprkc` compilers | [go.dev/dl](https://go.dev/dl/) |
| **KiCad** 10 | Schematic review, PCB layout, STEP export | [kicad.org](https://www.kicad.org/download/) |
| **PlatformIO** | Cog firmware (ATtiny85) | `pip install platformio` or VS Code extension |

`kicad-cli` is optional — used for ERC/netlist cross-checks when available. `sboardc build` does not modify tht schematic footprints or run `sch upgrade`.

### Clone and build tools

```bash
git clone <sprocklets-url> sprocklets
cd sprocklets

go install ./tools/sboardc/...
go install ./tools/sprkc/...

sboardc version
sprkc version
```

### Build a board

```bash
sboardc validate ./components ./lib ./boards
./scripts/build G-LED-5V              # hardware + firmware
./scripts/build-hardware G-LED-5V     # hardware only (sboardc + BOM + STEP)
```

`sboardc build` writes next to the `.sboard` source:

| Output | Notes |
|--------|--------|
| `G-LED-5V.kicad_pro` | Single project file (tht schematic) |
| `G-LED-5V.kicad_sch` | tht variant schematic |
| `G-LED-5V-smt_0805.kicad_sch` | SMD 0805 variant |
| `G-LED-5V-smt_0402.kicad_sch` | SMD 0402 variant |
| `sym-lib-table`, `fp-lib-table` | Point at `components/symbols` and `components/footprints` |

PCB layout (`.kicad_pcb`) is **not** generated — create and maintain it in KiCad.

```bash
# Open in KiCad (tht is the default project)
kicad boards/cogs/G-LED-5V/G-LED-5V.kicad_pro
```

### Firmware (cogs)

`./scripts/build` runs firmware after hardware. Outputs:

| Path | Contents |
|------|----------|
| `obj/<board>/firmware/` | PlatformIO build tree (intermediate) |
| `bin/<board>/firmware.hex` | Flash image |
| `bin/<board>/firmware.manifest` | Fuse bytes + avrdude settings |
| `bin/<board>/<board>.json` | sprk host schema |

```bash
./scripts/build-firmware G-LED-5V
./scripts/flash-firmware G-LED-5V          # fuses + flash (bash)
./scripts/flash-firmware.ps1 G-LED-5V      # Windows / PowerShell
```

Set `AVRDUDE_PORT` or `UPLOAD_PORT` for your USBasp. Use `--skip-fuses` if fuses are already programmed.

```bash
# Or codegen only:
sprkc build boards/cogs/G-LED-5V/firmware
```

### Host SDK headers

```bash
./scripts/generate-sdk
# or: sprkc sdk
```

Generates `sprocklets.h`, `switch.h`, and `G-*.h` register/enum defines for controllers and ESPHome.

---

## Board taxonomy

| Prefix | Role | Example |
|--------|------|---------|
| **`G-`** | Cog — chain MCU board (drivers and sensors) | `G-LED-5V` |
| **`S-`** | Structure — bus passthrough, no MCU | `S-CRN` |
| **`C-`** | Controller | `C-ESP-12` |
| **`P-`** | Power | `P-USB-CP` |

See [sprocklets_spec/hardware](../sprocklets_spec/hardware/README.md) for electrical and mechanical requirements.

---

## Architecture

### Source vs generated

```
components/*.part          ─┐
lib/*.sboard (fragments)   ─┼─► sboardc build ─► boards/cogs/<G-*>/*.kicad_sch
boards/**/*.sboard         ─┘                  └── <G-*>.kicad_pro
```

- **Edit:** `components/*.part`, `boards/**/*.sboard`, `lib/*.sboard`, hand-edited `.kicad_pcb`
- **Generated (gitignored):** `.kicad_sch`, `.kicad_pro` under `boards/cogs/<G-*>/`
- **Never hand-edit** generated schematics — fix the DSL and rebuild

### `sboardc` — hardware DSL compiler

| Phase | Responsibility |
|-------|----------------|
| **Parse** | `.part` and `.sboard` → AST |
| **Resolve** | `include` merge, component refs, nets, build variants |
| **Validate** | Unknown parts/pins, dangling nets, cog policy, missing `.sprk` |
| **Emit** | KiCad `.kicad_pro` + per-variant `.kicad_sch` with BOM properties |

CLI: `sboardc validate`, `sboardc build`, `sboardc version`.

### Firmware (parallel track)

| Layer | Tool | Source | Output |
|-------|------|--------|--------|
| Hardware | **sboardc** | `.sboard` / `.part` | KiCad schematics |
| Firmware | **sprkc** | `.sprk` | `registers.h`, `init.cpp`, JSON |

Board DSL links firmware (path relative to the `.sboard` file): `firmware sprk "firmware/G-LED-5V.sprk"`.

---

## DSL overview

Two file kinds, one language (not YAML).

### Component catalog — `components/`

- `*.part` — named parts, variants, BOM fields, KiCad symbol/footprint refs
- `symbols/` — custom KiCad symbols (`sprocklets.kicad_sym`) when stock libs are insufficient
- `footprints/` — custom footprints (`sprocklets.pretty/`)

See [components/README.md](components/README.md) for stock vs custom KiCad library strategy.

### Board — `boards/cogs/<G-*>/<G-*>.sboard`

Only describe what is **unique** to this board; include standard cog infrastructure:

```
board G-LED-5V {
    form 1su_wtiny
    include cog_base

    nets { LED1_5; SW1 }

    components {
        J3 : terminal_4
        Q1 : 2222a
        R1 : 1kresistor
        R2 : 220resistor
    }

    connect { ... }

    firmware sprk "firmware/G-LED-5V.sprk"

    build tht { variant tht }
    build smt_0805 { variant smt_0805 }
    build smt_0402 { variant smt_0402 }
}
```

`include cog_base` expands to chain In/Out + ATtiny85 per [sprocklets_spec](../sprocklets_spec/hardware/connector-and-bus.md). No LDO on standard cogs — `+3V3` is chain passthrough.

---

## Repository layout

```
sprocklets/
├── README.md
├── components/              # *.part catalog + symbols/ + footprints/
├── lib/                     # Shared .sboard fragments (cog_base, etc.)
├── boards/
│   ├── cogs/                # G-* boards (*.sboard + firmware/)
│   ├── structure/           # S-* boards
│   ├── controllers/         # C-* boards
│   └── power/               # P-* boards
├── firmware/                # shared libs, sprkc templates, SDK output
├── tools/
│   ├── sboardc/             # hardware DSL → KiCad
│   └── sprkc/               # cog register-map compiler
└── scripts/
    ├── build                # sboardc wrapper
    ├── build-firmware       # sprkc + PlatformIO
    └── generate-sdk         # sprkc sdk
```

---

## Component library principles

- **Named parts** — `10kresistor`, `1kresistor`, `blue_led` (not generic parameterized entries in v1).
- **Variants** — `smt_0805`, `smt_0402`, `tht` with full BOM fields (`mfg`, `mfg_part`, `mouser`, `desc`, `footprint`).
- **Minimal BOM** — prefer single-function cog boards; reuse `components/` entries; no redundant passives.
- **Spec alignment** — connectors, net names, and form factors must match `sprocklets_spec`.

---

## 3D and case builder

After layout, `./scripts/build-hardware` (or `scripts/export-step`) exports STEP to `bin/<board>/<board>-{tht,0805,0402}.step`:

```bash
kicad-cli pcb export step -o bin/G-LED-5V/G-LED-5V-tht.step --subst-models --no-dnp -f boards/cogs/G-LED-5V/G-LED-5V.kicad_pcb
```

- **STEP** — mechanical CAD / case design
- **GLB** — web preview (KiCad or external tools)

Case builder (separate project) imports STEP plus connector positions from spec.

---

## AI-assisted development

Cursor rules in [`.cursor/rules/`](.cursor/rules/) define guardrails for AI-assisted work:

| Rule | Scope |
|------|--------|
| `sprocklets-spec.mdc` | Normative spec: connectors, pinouts, ATtiny mux, mechanical, bus |
| `sprocklets.mdc` | Repo workflow, naming, minimal BOM |
| `sboard-dsl.mdc` | `.part` / `.sboard` authoring |

---

## Related repositories

| Repo | Contents |
|------|----------|
| [sprocklets_spec](../sprocklets_spec/) | Connectors, mechanical, protocol, cog firmware docs |
| [sprkc](tools/sprkc/) | `.sprk` compiler — register maps → `registers.h`, JSON, SDK |
| [esphome-sprocklets](../old/esphome-sprocklets/) | ESPHome controller integration (legacy path) |

---

## Status

- **`sboardc`** — v0.2: parse/validate/emit KiCad schematics; `cog_base` = chain connectors + ATtiny85
- **`sprkc`** — v0.1: `build` + `sdk` for registers/init/json and host headers
- **`G-LED-5V`** — first end-to-end reference board (hardware DSL + firmware)
