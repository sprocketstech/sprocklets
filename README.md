# Sprocklets

Implementation repository for the [Sprocklets modular hardware ecosystem](../sprocklets_spec/). Board descriptions are written in a small DSL, compiled to [atopile](https://atopile.io/) (`.ato`), and built to KiCad layouts, BOMs, and 3D models under `obj/`.

Normative specs (connectors, mechanical grid, protocol, naming) live in **`sprocklets_spec`**. This repo holds source DSL, the **`sboardc`** compiler (Go), firmware (YADL + PlatformIO), and build scripts.

---

## Quick start

### Prerequisites

Install these once on your machine:

| Tool | Purpose | Install |
|------|---------|---------|
| **Go** 1.22+ | `sboardc` compiler (same toolchain family as yadlc) | [go.dev/dl](https://go.dev/dl/) |
| **atopile** (`ato`) | KiCad project generation, ERC/DRC, BOM, 3D | `uv tool install atopile` ([docs](https://docs.atopile.io/atopile/quickstart/1-installation)) |
| **KiCad** 8+ | PCB layout, STEP export, panelization | OS package manager or [kicad.org](https://www.kicad.org/download/) |
| **PlatformIO** | Cog firmware (ATtiny85) | `pip install platformio` or VS Code extension |
| **yadlc** | Firmware register codegen from `.yadl` | `go install github.com/sprocketstech/yadl/cmd/yadlc@latest` |

Optional: **atopile VS Code/Cursor extension** — manages `ato` and provides 3D preview / GLB export.

### Clone and build tools

```bash
git clone <sprocklets-url> sprocklets
cd sprocklets

# sboardc compiler (when implemented)
go install ./tools/sboardc/...

# verify
sboardc version   # coming soon
ato --version
```

### Build a board

All generated artifacts go under **`obj/`** (gitignored). Source tree stays DSL + firmware only.

```bash
# Validate component library and board DSL
sboardc validate ./components ./boards

# Compile one board → obj/G-LED-5V/
sboardc compile boards/cogs/G-LED-5V/G-LED-5V.sboard -o obj/G-LED-5V

# Full pipeline: sboardc + atopile (smt + tht variants)
./scripts/build G-LED-5V

# Or manually after compile:
cd obj/G-LED-5V && ato build smt && ato build tht
```

Outputs per variant in `obj/<BOARD>/build/`:

- KiCad project (`.kicad_pcb`, `.kicad_sch`)
- Gerbers, BOM, pick-and-place
- 3D (GLB / STEP) for case builder

### Firmware (cogs)

```bash
cd firmware/G-LED-5V
make          # yadlc → registers.h, init.cpp; PlatformIO build
make upload   # ISP via cog chain fixture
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
- **Never hand-edit** emitted `.ato` — treat it like `registers.h` from yadlc.

### `sboardc` — AST-first compiler (like yadlc)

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
| Firmware | **yadlc** | `.yadl` | `registers.h`, `init.cpp`, JSON |

Board DSL links firmware: `firmware yadl "firmware/G-LED-5V/G-LED-5V.yadl"`.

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

    firmware yadl "firmware/G-LED-5V/G-LED-5V.yadl"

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
├── firmware/                # YADL + PlatformIO per G-* board
├── tools/
│   └── sboardc/             # Go compiler (lex, parse, ast, resolve, emit)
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
| [yadl](https://github.com/sprocketstech/yadl) | Firmware definition language + yadlc |
| [esphome-sprocklets](../old/esphome-sprocklets/) | ESPHome controller integration (legacy path) |

---

## Status

- **`sboardc`** — in development
- **Component library** — bootstrap in progress
- **First greenfield `G-*` board** — TBD (no legacy porting; one board at a time)
