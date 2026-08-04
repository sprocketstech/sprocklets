# Sprocklets

Implementation repository for the [Sprocklets modular hardware ecosystem](../sprocklets_spec/). Board descriptions are written in a small DSL, compiled to [atopile](https://atopile.io/) (`.ato`), and built to KiCad layouts, BOMs, and 3D models under `obj/`.

Normative specs (connectors, mechanical grid, protocol, naming) live in **`sprocklets_spec`**. This repo holds source DSL, the **`sboardc`** and **`sprkc`** compilers (Go), firmware (`.sprk` + PlatformIO), and build scripts.

---

## Quick start

### Prerequisites

Install these once on your machine:

| Tool | Purpose | Install |
|------|---------|---------|
| **Go** 1.26+ | `sboardc` / `sprkc` compilers | [go.dev/dl](https://go.dev/dl/) |
| **atopile** (`ato`) | KiCad project generation, ERC/DRC, BOM, 3D | See [Installing atopile](#installing-atopile) below |
| **KiCad** 8+ | PCB layout, STEP export, panelization | OS package manager or [kicad.org](https://www.kicad.org/download/) |
| **PlatformIO** | Cog firmware (ATtiny85) | `pip install platformio` or VS Code extension |
| **sprkc** | Cog register-map codegen from `.sprk` | `go install ./tools/sprkc/...` (from repo root) |

### Installing atopile

atopile’s web docs moved into the editor; use one of these paths to get the `ato` CLI (required by `./scripts/build`).

**Option A — VS Code / Cursor extension (easiest)**

1. Install the [atopile extension](https://marketplace.visualstudio.com/items?itemName=atopile.atopile) in VS Code or Cursor.
2. Allow the extension to finish its `uv` setup when prompted.
3. Confirm: `ato --version`

The extension also provides 3D preview and GLB export. Quickstart and language reference live in the editor sidebar.

**Option B — `uv` (CLI-only, Linux and other platforms)**

```bash
# Install uv if needed: https://docs.astral.sh/uv/getting-started/installation/
curl -LsSf https://astral.sh/uv/install.sh | sh

uv tool install atopile
# On first install, uv may print a command to add its bin dir to PATH — run it.

ato --version
```

**Option C — Homebrew (macOS)**

```bash
brew install atopile/tap/atopile
ato --version
```

Sprocklets targets atopile **0.14+** (see generated `ato.yaml` in `obj/`). KiCad is separate — install it when you need to open or route the generated PCB.

### Clone and build tools

```bash
git clone <sprocklets-url> sprocklets
cd sprocklets

# sboardc + sprkc (each tool is its own Go module; go.work wires them from repo root)
go install ./tools/sboardc/...
go install ./tools/sprkc/...

# verify
sboardc version
sprkc version
ato --version
```

### Build a board

All generated artifacts go under **`obj/`** (gitignored). Source tree stays DSL + firmware only.

```bash
go install ./tools/sboardc/...
go install ./tools/sprkc/...

sboardc version
sboardc validate ./components ./lib ./boards
sboardc compile boards/cogs/G-EXAMPLE/G-EXAMPLE.sboard -o obj/G-EXAMPLE

# Full pipeline: sboardc + atopile (smt + tht variants)
./scripts/build G-EXAMPLE

# Or manually after compile:
cd obj/G-EXAMPLE && ato build smt && ato build tht
```

Outputs per variant in `obj/<BOARD>/build/`:

- KiCad project (`.kicad_pcb`, `.kicad_sch`)
- Gerbers, BOM, pick-and-place
- 3D (GLB / STEP) for case builder

### Firmware (cogs)

```bash
sprkc generate registers \
  -include firmware/lib/definitions \
  -o firmware/G-LED-5V/lib/registers.h \
  firmware/G-LED-5V/G-LED-5V.sprk
# PlatformIO build/upload in firmware/G-LED-5V/
```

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
boards/cogs/G-*.sboard     ─┼─► sboardc (Go) ─► obj/<board>/*.ato
lib/*.sboard (fragments)   ─┘         │
                                      ▼
                              atopile (ato build) ─► obj/<board>/build/
```

- **Never commit** `obj/` — it is entirely generated.
- **Never hand-edit** emitted `.ato` — treat it like `registers.h` from sprkc.

### `sboardc` — AST-first compiler (like sprkc)

```
  Lex/parse     Parse        Typed        Resolve        Emit
 .part      →  AST      →   checks    →  imports,   →  .ato
 .sboard                    validate     nets,          ato.yaml
                                         variants
```

| Phase | Responsibility |
|-------|----------------|
| **Parse** | `.part` and `.sboard` → AST |
| **Resolve** | Component refs, `include cog_base`, nets, build variants |
| **Validate** | Unknown parts, dangling nets, spec constraints |
| **Emit** | `.ato` + generated `ato.yaml` into `obj/` |

CLI: `sboardc compile`, `sboardc validate`, `sboardc fmt` (planned).

### atopile

External toolchain. Reads generated `obj/<board>/` and produces KiCad + manufacturing data. Two build targets per cog board:

- **`smt`** — production (0805/0402 SMD)
- **`tht`** — through-hole (prototyping, hand assembly)

### Firmware (parallel track)

| Layer | Tool | Source | Output |
|-------|------|--------|--------|
| Hardware | **sboardc** | `.sboard` / `.part` | `.ato` → KiCad / 3D |
| Firmware | **sprkc** | `.sprk` | `registers.h`, `init.cpp`, JSON |

Board DSL links firmware: `firmware sprk "firmware/G-LED-5V/G-LED-5V.sprk"`.

---

## DSL overview

Two file kinds, one language (not YAML).

### Component catalog — `components/*.part`

Named parts with variants and BOM metadata:

```
component 800kresistor {
    kind     resistor
    value    800k
    tol      1%

    variant smt_0805 {
        package   "0805"
        footprint Resistor_SMD:R_0805_2012Metric
        mfg       Yageo
        mfg_part  RC0805FR-07800KL
        mouser    603-RC0805FR-07800KL
        desc      "RES 800K OHM 1% 0805"
    }

    variant tht { ... }
}
```

Reuse existing parts — do not invent duplicate entries for the same value/package.

### Board — `boards/cogs/<G-*>/<G-*>.sboard`

Only describe what is **unique** to this board; include standard cog infrastructure:

```
board G-LED-5V {
    form 1su_wtiny
    include cog_base

    use 800kresistor from LED_ANODE to +5V
    use green_led    from LED_CATHODE to GND

    firmware sprk "firmware/G-LED-5V/G-LED-5V.sprk"

    build smt { variant smt_0805 }
    build tht { variant tht }
}
```

`include cog_base` expands to ATtiny85, LDO, chain connectors per [sprocklets_spec](../sprocklets_spec/hardware/connector-and-bus.md).

---

## Repository layout

```
sprocklets/
├── README.md
├── components/              # *.part — component library (source)
├── lib/                     # Shared .sboard fragments (cog_base, etc.)
├── boards/
│   ├── cogs/                # G-* boards (*.sboard)
│   ├── structure/           # S-* boards
│   ├── controllers/         # C-* boards
│   └── power/               # P-* boards
├── firmware/                # .sprk + PlatformIO per G-* board
├── tools/
│   ├── sboardc/             # hardware DSL compiler
│   └── sprkc/               # cog register-map compiler
├── scripts/
│   └── build                # sboardc + atopile wrapper
└── obj/                     # gitignored — all generated output
```

---

## Component library principles

- **Named parts** — `800kresistor`, `10kresistor`, `1uFcap` (not generic parameterized entries in v1).
- **Variants** — `smt_0805`, `smt_0402`, `tht` with full BOM fields (`mfg`, `mfg_part`, `mouser`, `desc`, `footprint`).
- **Minimal BOM** — prefer single-function cog boards; reuse `components/` entries; no redundant passives; check `cog_base` before adding decoupling caps.
- **Spec alignment** — connectors, net names, and form factors must match `sprocklets_spec`.

---

## 3D and case builder

Per build variant, export assembled board geometry from atopile / KiCad:

- **STEP** — mechanical CAD / case design
- **GLB** — web preview

Case builder (separate project) imports STEP plus connector positions from spec.

Panelization (rails, fiducials, V-score) is a **KiCad post-step** after `ato build` — rules in legacy `circuits/notes.txt`, to be codified in spec.

---

## AI-assisted development

Cursor rules in [`.cursor/rules/`](.cursor/rules/) define guardrails for AI-assisted work:

| Rule | Scope |
|------|--------|
| `sprocklets-spec.mdc` | Normative spec: connectors, pinouts, ATtiny mux, mechanical, bus (always on) |
| `sprocklets.mdc` | Repo workflow, naming, minimal BOM (always on) |
| `sboard-dsl.mdc` | `.part` / `.sboard` authoring |

Read these before generating or editing board DSL.

---

## Related repositories

| Repo | Contents |
|------|----------|
| [sprocklets_spec](../sprocklets_spec/) | Connectors, mechanical, protocol, cog firmware docs |
| [sprkc](tools/sprkc/) | `.sprk` compiler — register maps → `registers.h`, JSON, SDK |
| [esphome-sprocklets](../old/esphome-sprocklets/) | ESPHome controller integration (legacy path) |

---

## Status

- **`sboardc`** — v0.1 bootstrap (lex/parse/AST/resolve/stub emit); see `tools/sboardc/`
- **`sprkc`** — v0.1 bootstrap (parse `.sprk`, `generate registers`); see `tools/sprkc/`
- **Example board** — `G-EXAMPLE` for compile/validate smoke tests
- **First production `G-*` board** — TBD
