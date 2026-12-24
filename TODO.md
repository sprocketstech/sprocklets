# Sprocklets hardware DSL — TODO

Track migration from legacy KiCad (`old/sprocklets`) to `.sboard` / `.part` + `sboardc` → KiCad schematics.

## When the DSL stabilizes

- [ ] **Write normative language spec** (`sprocklets_spec/hardware/sboard-dsl.md` or similar)
  - EBNF grammar (even if parser stays hand-written)
  - `component` / `board` syntax, `connect` endpoint rules
  - Include merge semantics, net declaration rules, ampacity syntax (`2A`, `500mA`)
  - Pin tables in `.part`, designator-as-ref convention
  - Base fragments vs top-level boards
  - Source-of-truth rule: reverse-engineer from legacy KiCad + firmware, not from generated artifacts
- [ ] Sync the DSL reference in `CLAUDE.md` with the normative spec
- [ ] Decide: stay on recursive-descent parser vs goyacc/ANTLR/participle (revisit only if grammar grows substantially)

## Base fragments (`lib/*.sboard`)

| Fragment | Status | Notes |
|----------|--------|-------|
| `cog_base` | done | Chain In/Out + ATtiny85 + C1 100 nF decoupling + R10 `CPGM_OUT` pull-down, no regulator |
| `controller_base` | done | 8-pin PWR In + 6-pin Chain Out |
| `controller_usb_base` | done | 6-pin Chain Out only (`C-ESP-H2`) |
| `power_base` | done | 8-pin Out plug only |
| `structure_passthrough` | done | 6-pin In + Out |
| `structure_terminator` | done | 6-pin In plug (male) only |
| `cog_chain_base` | todo | Chain passthrough, no MCU |

## Boards

Legacy KiCad under `../old/sprocklets/circuits/` (read-only). New names use `G-` for cogs (replaces `D-` and the sensor `S-`).
"Done" means schematic and layout pass `validate`, `check-drc` and schematic parity; none is bench-tested
(see `KNOWN_ISSUES.md`).

### Cogs (`boards/cogs/`)

| Board | Legacy source | Status |
|-------|---------------|--------|
| `G-LED-5V` | `drivers/D-LED-5V` | done |
| `G-LED-WS` | `drivers/D-LED-WS` | done |
| `G-I2C-01` | — | done (passive I2C breakout) |
| `G-GPIO-01` | — | done |
| `G-DHT-01` | — | done |
| `G-TCL-KT` | `sensors/S-TCL-KT` | todo, see [thermocouple cog](#thermocouple-cog-g-tcl-kt) |
| `G-EXAMPLE` | — | stub only |

### Controllers (`boards/controllers/`)

| Board | Legacy source | Status |
|-------|---------------|--------|
| `C-ESP-12` | `controllers/C-ESP-12` | done (USB powered) |
| `C-ESP-12P` | `controllers/C-ESP-12` | done (powered through PWR In) |
| `C-ESP-H2` | — | done |
| `C-RPI-01` | `controllers/C-RPI-01` | schematic and layout done, not built, see [Raspberry Pi adapter](#raspberry-pi-adapter-c-rpi-01) |

### Power (`boards/power/`)

| Board | Legacy source | Status |
|-------|---------------|--------|
| `P-USB-CP` | `power/P-USB-CP` | done |
| `P-PGM-FT` | `power/P-PGM-FT` | done (no fuse or TVS, by decision) |

### Structure (`boards/structure/`)

| Board | Legacy source | Status |
|-------|---------------|--------|
| `S-RCN-01` | `structure/S-CRN-01` | done |
| `S-RCN-02` | `structure/S-CRN-02` | done |
| `S-LCN-01` | none (new) | done |
| `S-LCN-02` | none (new) | done |
| `S-SPC-02` | `structure/S-SPC-01` | done |
| `S-TRM-01` | `structure/S-TRM-01` | done |
| `S-TRM-02` | `structure/S-TRM-02` | done |

### Dev / fixtures (low priority)

| Legacy | Notes |
|--------|-------|
| `dev/V-COG-P1` | ISP fixture: done, `boards/dev/V-COG-P1` |
| `dev/V-COG-P2` | MISO tap fixture: done, `boards/dev/V-COG-P2` |

## Thermocouple cog (`G-TCL-KT`)

Removed on 2026-12-17 because it was unfinished; start again from the legacy `S-TCL-KT`. Device ID `0xDE03` is
reserved for it in the spec registry.

- [ ] Choose the front end. The legacy board fed the thermocouple straight into the ATtiny85 ADC: about 1.3 °C per
      step at best, and no cold-junction compensation. It must fit on `PB3`/`PB4` only (inferred: rules out a
      3-wire SPI converter unless it shares pins).
- [ ] Schematic and layout on `cog_base` (`{N}su_wtiny`), `.sprk` with a readonly temperature register
- [ ] Cog firmware: sampling and calibration, desktop tests
- [ ] `sprocklet_*` sensor component in `esphome-sprocklets`, with its register map
- [ ] Spec: reference design in `hardware/sensors.md`, registry row to Active

## Raspberry Pi adapter (`C-RPI-01`)

The board itself. Spec: `hardware/controllers.md#c-rpi-01--raspberry-pi-adapter`.

- [x] Schematic on `controller_usb_base`: J1 2×4 header to Pi pins 1–8 by IDC cable (W1), F1 `ptc_1a1`, J2 Chain Out (2026-12-17)
- [x] Power path: the Pi's 5 V (through F1) and 3.3 V, 1 A chain budget, as USB-powered controllers. Spec updated
- [x] `CPGM` = GPIO4 (pin 7); pin map in the spec
- [x] Layout: 2 su × 2 su, `check-drc` and schematic parity clean, `C-RPI-01 v1` on the bottom silk (2026-12-18)
- [x] F1 3D model: Bourns MF-R110 STEP (2026-12-18)
- [x] Mounting holes: M1/M2, board lengthened to 3 su (2026-12-21)
- [ ] Verify `pi_header_2x4` Mouser number `200-TST10401GD` (from a search result, page not opened)
- [ ] Mouser number for `pi_cable_2x4` (Samtec IDSD-04-D-10.00): not found; DigiKey has SAM8816-ND
- [ ] Check the stock `IDC-Header_2x04_P2.54mm_Vertical` outline against the Samtec TST drawing
- [ ] Bench: Pi 3.3 V pin under chain load; I2C with the Pi 4 hardware controller vs `i2c-gpio` (clock stretching)

## Raspberry Pi tooling (`sprocklet_pi`)

Host software for `C-RPI-01`, the Pi counterpart of `esphome-sprocklets`.

- [x] Python package in `../sprocklet_pi` (2026-12-17): `smbus2` for I2C, libgpiod for `CPGM`
- [x] Bus access on Linux (one byte per read transaction, 15-byte writes) and `CPGM` on GPIO4
- [x] `chain.py`, a port of `Chain.cpp`, with the simulated-chain tests ported (`tests/test_chain.py`)
- [x] Register maps per `device_version` as JSON (`src/sprocklet_pi/maps/`); `sprkc sync-host ../sprocklet_pi` updates them
- [x] Fault reporting (`Controller.health()`)
- [x] Library, `sprocklet` command (scan, get, set, run, maps), YAML configuration, systemd example
- [ ] Run on a Pi with real cogs (nothing has touched hardware yet)
- [ ] Maybe MQTT for Home Assistant
- [ ] CI: tests and header check, as in `esphome-sprocklets`

## Tooling (`sboardc`)

- [x] Parse new DSL (`:`, `connect { }`, `nets { }`)
- [x] Merge `include` fragments
- [x] Emit `.kicad_pro` + per-build `.kicad_sch` (G-LED-5V)
- [x] Semantic validation:
  - undeclared net
  - unknown designator
  - unknown pin on part
  - unknown part type
  - include not found
  - duplicate designator
  - build variant missing on part
  - invalid ampacity (`2A`, `500mA`)
  - top-level boards require `build { }`
  - firmware `.sprk` path missing (error)
  - unused declared net (warning)
  - duplicate net name across merged fragments (warning)
- [ ] Optional future checks: spec pin-mux violations (PB0–PB5)
- [ ] Schematic layout (placement, wires — not just global labels)
- [ ] `sboardc fmt` (planned)

## Component catalog gaps

Add `.part` files as boards are converted (Samtec connectors, ESP-12, USB-C, terminals, level shifters, etc.). Reuse `components/*.part` — do not duplicate.
