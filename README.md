# Sprocklets

Implementation repository for the [Sprocklets modular hardware ecosystem](../sprocklets_spec/). Each board is drawn as a KiCad schematic (tht base). **`sboardc`** derives a `.sboard` DSL description from that schematic, validates it against the `.part` component catalog, patches BOM fields, and generates the SMT variant schematics. PCB layout is hand-edited in KiCad.

Normative specs (connectors, mechanical grid, protocol, naming) live in **`sprocklets_spec`** — where the spec and this repo disagree, **the spec wins**. This repo holds the component catalog, board DSL, **`sboardc`** and **`sprkc`** compilers (Go), firmware (`.sprk` + PlatformIO), and build scripts.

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

`sboardc build` reads the tht schematic and writes into the board folder:

| Output | Notes |
|--------|--------|
| `G-LED-5V.sboard` | **Rewritten** from the schematic netlist (delta only; `form`, `firmware`, `build` blocks preserved) |
| `G-LED-5V.kicad_sch` | tht schematic — **source**; only BOM fields are patched from `.part` |
| `smt_0402/<BOARD>-smt_0402.{kicad_pro,kicad_sch}` | SMD variant (generated), only for boards with a `build smt_0402`. Its empty `.kicad_pcb` is created once, for you to lay out |
| `sym-lib-table`, `fp-lib-table` | Point at `components/symbols` and `components/footprints` (generated) |
| `bin/G-LED-5V/G-LED-5V-<variant>.bom.xlsx` | BOM spreadsheets |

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

CI builds the firmware of every cog on each push. To publish it as a GitHub release, push a tag:

```bash
git tag firmware-v1 && git push origin firmware-v1
```

The website's chain builder links to the files of the latest release. If you make a release of anything else, pass
`--latest=false`, or those links break.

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
| **`S-`** | Structure — bus passthrough, no MCU | `S-RCN`, `S-LCN` |
| **`C-`** | Controller | `C-ESP-12` |
| **`P-`** | Power | `P-USB-CP` |

See [sprocklets_spec/hardware](../sprocklets_spec/hardware/README.md) for electrical and mechanical requirements.

---

## Architecture

### Source vs generated

```
<BOARD>.kicad_sch (tht, hand-authored) ─┐
components/*.part                      ─┼─► sboardc build ─┬─► <BOARD>.sboard (derived)
lib/*.sboard (base fragments)          ─┘                  ├─► BOM fields patched on <BOARD>.kicad_sch
                                                           ├─► smt_*/<BOARD>-smt_*.kicad_{pro,sch}
                                                           └─► bin/<BOARD>/*.bom.xlsx
```

- **Source (edit):** tht `<BOARD>.kicad_sch` and all `.kicad_pcb` (in KiCad), `components/*.part`, `components/symbols/`, `components/footprints/`, `lib/*.sboard`, and the `form` / `firmware` / `build` blocks of each `.sboard`
- **Derived (committed, never hand-edit):** `.sboard` connectivity, SMT variant `.kicad_sch`/`.kicad_pro`, `sym-lib-table`, `fp-lib-table` — change the schematic or `.part` and rebuild
- **Build outputs (gitignored):** `bin/`, `obj/`

### `sboardc` — hardware DSL compiler

| Phase | Responsibility |
|-------|----------------|
| **Extract** | tht `.kicad_sch` netlist → `.sboard` (delta) |
| **Parse** | `.part` and `.sboard` → AST |
| **Resolve** | `include` merge, component refs, nets, build variants |
| **Validate** | Unknown parts/pins, dangling nets, cog policy, missing `.sprk` |
| **Emit** | BOM patch on tht schematic; per-variant `.kicad_pro` + `.kicad_sch`; BOM `.xlsx` |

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

Derived from the schematic by `sboardc build`. It describes only what is **unique** to the board and includes the standard cog infrastructure; hand-maintain only the `form`, `firmware`, and `build` blocks:

```
board G-LED-5V {
    form 3su_wtiny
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
    build smt_0402 { variant smt_0402 omit J4 unpublished }
}
```

`include cog_base` expands to chain In (male `TSW-106-16`) / Out (female `SSW-106-02`) + ATtiny85 + C1 100 nF decoupling + R10 5.1 kΩ `CPGM_OUT` pull-down per [sprocklets_spec](../sprocklets_spec/hardware/connector-and-bus.md). `+3V3` is regulated **only on power boards** and passed through the controller and every cog — no regulator on `C-*` or `G-*` boards. The exception is a controller powered from its module's USB connector (`C-ESP-12`, `C-ESP-H2`).

### Builds that differ only in fitted parts

`omit` leaves parts out of a build. Such a build shares the tht schematic and PCB and gets its own BOM:

```
    build tht { variant tht omit R1 F1 }       // PWR In build
    build usb { variant tht omit J1 R4 D1 }    // USB-powered build
```

### Unpublished builds

`unpublished` at the end of a `build` keeps that build off the website. When every build of a board has it, the whole
board is left out of the website, `esphome-sprocklets`, `sprocklet_pi` and the firmware release. Remove the word to publish.
`sboardc build` keeps it. Now every surface-mount build is unpublished:

```bash
grep -rw unpublished boards --include=*.sboard
```

## Board templates

`templates/kicad/` has KiCad project templates for boards 2 to 12 su long and 2 su wide (1 su = 12.7 mm): Chain In and Out headers, `+3V3` and `+5V` rails, GND zones on both layers, logo and board outline.

1. In KiCad, open **Preferences → Configure Paths** and set `KICAD_USER_TEMPLATE_DIR` to `<repo>/templates/kicad` (once).
2. Choose **File → New Project from Template**, then a `sprocklet-<n>su` template.
3. Create the project in `boards/cogs/` or `boards/structure/`. The library paths are relative and need that depth.
4. For a cog, add U1, C1 and R10 from the `cog_base` circuit, then your own circuit.

---

## Repository layout

```
sprocklets/
├── README.md
├── components/              # *.part catalog + symbols/ + footprints/
├── templates/kicad/         # KiCad project templates, 2–12 su
├── lib/                     # Shared .sboard fragments (cog_base, etc.)
├── boards/
│   ├── cogs/                # G-* boards (*.sboard + firmware/)
│   ├── structure/           # S-* boards
│   ├── controllers/         # C-* boards
│   ├── power/               # P-* boards
│   └── dev/                 # V-* cog ISP programmer adapters (KiCad only)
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
- **Variants** — `smt_0402`, `smt_0805`, `tht` with full BOM fields (`mfg`, `mfg_part`, `mouser`, `desc`, `footprint`).
- **Minimal BOM** — prefer single-function cog boards; reuse `components/` entries; no redundant passives.
- **Spec alignment** — connectors, net names, and form factors must match `sprocklets_spec`.

---

## 3D and case builder

After layout, `./scripts/build-hardware` (or `scripts/export-step`) exports STEP to `bin/<board>/<board>-{tht,0805}.step`:

```bash
kicad-cli pcb export step -o bin/G-LED-5V/G-LED-5V-tht.step --subst-models --no-dnp -f boards/cogs/G-LED-5V/G-LED-5V.kicad_pcb
```

- **STEP** — mechanical CAD / case design
- **GLB** — web preview (KiCad or external tools)

Case builder (separate project) imports STEP plus connector positions from spec.

---

## AI-assisted development

[`CLAUDE.md`](CLAUDE.md) holds the guardrails for AI-assisted work: spec essentials (connectors, pinouts, ATtiny mux, power budget), repo workflow and source-of-truth rules, minimal-BOM discipline, and a `.part` / `.sboard` DSL reference.

---

## Related repositories

| Repo | Contents |
|------|----------|
| [sprocklets_spec](../sprocklets_spec/) | Connectors, mechanical, protocol, cog firmware docs |
| [sprkc](tools/sprkc/) | `.sprk` compiler — register maps → `registers.h`, JSON, SDK |
| [esphome-sprocklets](../esphome-sprocklets/) | ESPHome controller integration. Holds copies of the headers in `firmware/sdk/sprocklets/`, one per `device_version`; `generate-sdk` updates them |

---

## Status

- **`sboardc`** — v0.2: parse/validate/emit KiCad schematics; `cog_base` = chain connectors + ATtiny85
- **`sprkc`** — v0.1: `build` + `sdk` for registers/init/json and host headers
- **`G-LED-5V`** — first end-to-end reference board (hardware DSL + firmware)

---

## License

Hardware is CC BY-SA 4.0. Firmware and tools are MIT, except for a few third-party files. See [LICENSE.md](LICENSE.md).
