# sboardc

Go compiler: KiCad tht schematic + `.sboard` DSL → validated `.sboard` + per-variant `.kicad_sch`.

```
<board>.kicad_sch (tht, hand-authored in KiCad)
        │
        └─► sboardc build <board>.sboard
                 ├─► update <board>.sboard from schematic netlist
                 ├─► sync BOM fields (MFG, MFG_PART, …) on tht schematic
                 ├─► validate .sboard
                 └─► emit <board>-smt_0805.kicad_sch, <board>-smt_0402.kicad_sch
```

## Commands

```bash
go install ./cmd/sboardc

sboardc validate ./components ./lib
sboardc build boards/cogs/G-LED-5V/G-LED-5V.sboard
./scripts/build G-LED-5V
```

## Workflow

1. **Author** `boards/cogs/<G-*>/<G-*>.kicad_sch` in KiCad (tht base). Layout the PCB from this schematic.
2. **Build** — `sboardc build`:
   - Reads the schematic netlist and writes/updates `<G-*>.sboard` (delta only: skips `J1`/`J2`/`U1` from `cog_base`). Preserves `form`, `firmware`, and `build` blocks already in the `.sboard`.
   - Patches **BOM fields only** on the tht schematic (`MFG`, `MFG_PART`, `MOUSER_PN`, `DESC`, `PKG`) from `.part` catalogs — footprints, symbols, values, and wiring are not changed.
   - Validates the `.sboard` and generates SMT variant schematics (footprints + full BOM per variant).

## G-LED-5V

- `include cog_base` — chain connectors + ATtiny85
- Delta: 4-pos terminal, `2222a` (Q1), R1/R2 — legacy D-LED-5V circuit
- Outputs per variant (KiCad requires matching basenames in each project folder):
  - **tht:** `G-LED-5V/G-LED-5V.{kicad_pro,kicad_sch,kicad_pcb}` (hand-maintained sch/pcb)
  - **smt_0805:** `G-LED-5V/smt_0805/G-LED-5V-smt_0805.{kicad_pro,kicad_sch,kicad_pcb}`
  - **smt_0402:** `G-LED-5V/smt_0402/G-LED-5V-smt_0402.{kicad_pro,kicad_sch,kicad_pcb}`
- Open the variant `.kicad_pro` in KiCad, then **Tools → Update PCB from Schematic**
- PCB layout is hand-edited in KiCad (not generated)

## Semantic checks (`ResolveBoard`)

During `build`, the resolver validates:

- **undeclared net** — `net X` must appear in `nets { }` (merged includes)
- **unknown designator** — `REF.PIN` must match a `components { REF : ... }` entry
- **unknown pin** — pin must exist on the referenced `.part`
- **unknown part type** — `components` entry must resolve in the catalog
- **include not found** — `include` name must exist in `lib/`
- **duplicate designator** — same ref twice across merged fragments
- **build variant** — each used part must define the build's `variant` (or `default`)
- **invalid ampacity** — net ampacity must look like `2A` or `500mA`
- **board policy** — top-level boards need `build { }`; cogs need `cog_base` + `firmware`
- **firmware sprk** — path is relative to the `.sboard` file (e.g. `firmware/G-LED-5V.sprk` in `boards/cogs/G-LED-5V/`)
- **warnings** (stderr) — unused declared nets; duplicate net names across merged includes; unmapped schematic parts (e.g. logo)
