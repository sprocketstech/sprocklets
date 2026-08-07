# Component catalog

Hardware source of truth for Sprocklets boards:

| Path | Purpose |
|------|---------|
| `*.part` | Part definitions — variants, BOM fields, pin maps, KiCad `symbol` / `footprint` refs |
| `symbols/` | **Custom** KiCad symbols (`sprocklets.kicad_sym`) — only when stock libs are insufficient |
| `footprints/` | **Custom** KiCad footprints (`sprocklets.pretty/`) — Samtec, Phoenix, sockets, etc. |

`sboardc` reads `.part` files and emits KiCad schematics with full BOM properties on every instance.

## KiCad stock vs `sprocklets` custom

### Prefer KiCad built-in when

| Use stock | Example |
|-----------|---------|
| Generic passives | `Device:R`, `Resistor_SMD:R_0805_2012Metric` |
| LEDs | `Device:LED`, `LED_SMD:LED_0805_2012Metric` |
| Common semiconductors | `Device:Q_NPN`, `Package_TO_SOT_SMD:SOT-23` |
| Standard packages | `Package_SO:SOIC-8_3.9x4.9mm_P1.27mm`, `Package_DIP:DIP-8_W7.62mm` |
| MCUs in official libs | `MCU_Microchip_ATtiny:ATtiny85-20S` (when pin names match our DSL) |

**Pros**

- Maintained across KiCad releases; fewer broken symbols after upgrade
- ERC/simulation/3D models often included
- Less repo surface — BOM metadata lives in `.part`, not duplicated in symbol libs

**Cons / when stock breaks**

- Pin **names** may not match our DSL (`+5V`, `CPGM`, `BASE`) — mapping layer or custom symbol required
- Footprint renames happen on major KiCad bumps (pin KiCad version in CI/docs; run `kicad-cli` upgrade in build)
- Samtec chain connectors need correct pin order and graphics — use `sprocklets` symbols/footprints
- Manufacturer-specific terminals (Phoenix 1776275) — custom footprint

### Rule of thumb

1. **BOM fields** (`mfg`, `mfg_part`, `mouser`, `desc`, `package`) always in `.part` → copied to schematic properties by `sboardc` (single source of truth).
2. **Symbol** — stock KiCad lib ID in `.part` `symbol` field when pins align; else `sprocklets:…` in `components/symbols/`.
3. **Footprint** — stock `Library:Name` when KiCad ships it; else `sprocklets:Name` in `components/footprints/sprocklets.pretty/`.

## Schematic BOM properties

Every placed symbol gets hidden fields (legacy manufacturing convention):

- `MFG`, `MFG_PART`, `MOUSER_PN`, `DESC`, `PKG`, `Footprint`

Values come from the active build variant in the matching `.part` file.
