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
- [ ] Sync `.cursor/rules/sboard-dsl.mdc` with normative spec
- [ ] Decide: stay on recursive-descent parser vs goyacc/ANTLR/participle (revisit only if grammar grows substantially)

## Base fragments (`lib/*.sboard`)

| Fragment | Status | Notes |
|----------|--------|-------|
| `cog_base` | done | Chain In/Out + ATtiny85, no LDO |
| `cog_chain_base` | todo | Chain passthrough, no MCU |
| `power_base` | todo | 8-pin Out plug only |
| `controller_base` | todo | 8-pin PWR In + 6-pin Chain Out |
| `structure_passthrough` | todo | 6-pin In + Out |
| `structure_terminator` | todo | Out socket only |

## Boards to convert

Legacy KiCad under `../old/sprocklets/circuits/`. New names use `G-` for cogs (replaces `D-` / sensor `S-TCL`).

### Cogs (`boards/cogs/`)

| New board | Legacy source | Status |
|-----------|---------------|--------|
| `G-LED-5V` | `drivers/D-LED-5V` | **done** |
| `G-LED-WS` | `drivers/D-LED-WS` | todo |
| `G-TCL-KT` | `sensors/S-TCL-KT` | todo |
| `G-EXAMPLE` | — | stub only |

### Controllers (`boards/controllers/`)

| New board | Legacy source | Status |
|-----------|---------------|--------|
| `C-ESP-12` | `controllers/C-ESP-12` | todo |
| `C-RPI-01` | `controllers/C-RPI-01` | todo |

### Power (`boards/power/`)

| New board | Legacy source | Status |
|-----------|---------------|--------|
| `P-USB-CP` | `power/P-USB-CP` | todo |
| `P-PGM-FT` | `power/P-PGM-FT` | todo |

### Structure (`boards/structure/`)

| New board | Legacy source | Status |
|-----------|---------------|--------|
| `S-CRN-01` | `structure/S-CRN-01` | todo |
| `S-CRN-02` | `structure/S-CRN-02` | todo |
| `S-SPC-01` | `structure/S-SPC-01` | todo |
| `S-TRM-01` | `structure/S-TRM-01` | todo |
| `S-TRM-02` | `structure/S-TRM-02` | todo |

### Dev / fixtures (low priority)

| Legacy | Notes |
|--------|-------|
| `dev/V-COG-P1` | ISP fixture — convert only if still needed |
| `dev/V-COG-P2` | MISO tap fixture |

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
