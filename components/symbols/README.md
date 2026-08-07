# Custom KiCad symbols (`sprocklets`)

Use only when [KiCad stock symbols](../README.md) cannot represent our pin names or connector graphics.

| Symbol | Footprint (typical) | Part |
|--------|---------------------|------|
| `SSW-106-02-G-S-RA` | `sprocklets:SAMTEC_SSW-106-02-G-S-RA` | Cog In socket (pins `1`–`6`: +5V, GND, SDA, SCL, +3V3, CPGM) |
| `TSW-106-16-G-S-RA` | `sprocklets:SAMTEC_TSW-106-16-G-S-RA` | Cog Out plug (pins `1`–`6`: CPGM_OUT, +3V3, SCL, SDA, GND, +5V) |

Pin numbers are `1`–`6` (not zero-padded) so they match the Samtec footprint pad names.

Legacy schematic symbols (embedded by `sboardc` at build time) are under `tools/sboardc/internal/emit/embedded/`. Stock KiCad symbols (`Device:R`, `Device:Q_NPN`) are extracted from system libs and upgraded via `kicad-cli`.

Only **Samtec chain connectors** use custom `sprocklets` symbols/footprints. Passives, transistors, ATtiny85, and Phoenix terminals use KiCad stock symbols with custom footprints where needed.

`sboardc build` writes `sym-lib-table` next to each board, pointing here plus system KiCad libs.
