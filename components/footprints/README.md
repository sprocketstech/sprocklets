# Custom KiCad footprints (`sprocklets.pretty`)

Samtec chain connectors, Phoenix terminals, DIP sockets, and other parts not covered by KiCad stock `*.pretty` libraries.

Prefer stock footprints in `.part` files when available, e.g. `Resistor_SMD:R_0805_2012Metric`.

Use `sprocklets:TO-92_Inline_EBC` for THT `Device:Q_NPN` (PN2222A) — pad names `E`/`B`/`C` match the symbol pin numbers; stock `TO-92_Inline` uses numeric pads and will not net correctly.

Use `sprocklets:SOT-23_EBC` for SMT `Device:Q_NPN` (MMBT2222A) — same `B`/`E`/`C` pad names; stock `Package_TO_SOT_SMD:SOT-23` uses numeric pads `1`/`2`/`3`.

Samtec chain footprints use CADENAS STEP models with transforms baked in: SSW rotate `(0,180,0)` offset `(-6.35, 1.4, 1.4) mm`; TSW rotate `(0,180,180)` offset `(-6.4, -1.5, 1.8) mm`. A silk rectangle marks the through-hole pad row; the larger outline is the connector body (off-board when placed on a cog edge).

`sboardc build` writes `fp-lib-table` next to each board pointing here plus system KiCad footprint libs.
