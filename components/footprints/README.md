# Custom KiCad footprints (`sprocklets.pretty`)

Samtec chain connectors, TE terminals, DIP sockets, and other parts not covered by KiCad stock `*.pretty` libraries.

Prefer stock footprints in `.part` files when available, e.g. `Resistor_SMD:R_0805_2012Metric`.

Use `sprocklets:TO-92_Inline_Wide_EBC` for THT `Device:Q_NPN` (PN2222A): pad names `E`/`B`/`C` match the symbol pin numbers (stock `TO-92_Inline*` uses numeric pads and will not net correctly), and the 2.54 mm pitch (leads formed outward) leaves room for the 0.25 mm annular ring the fab rules require; the 1.27 mm pitch version cannot meet it.

Every footprint must pass the combined OSH Park + PCBWay rules (`sprocklets_spec/hardware/mechanical.md#fabrication-rules`). `sprocklets:USB_C_Receptacle_HRO_TYPE-C-31-M-12` is the stock footprint with its shield pads widened to 1.1 mm for that reason.

`sprocklets:USB_C_Receptacle_GCT_USB4085` is the stock footprint with 0.69 mm contact pads (stock 0.70 mm misses the 0.1524 mm clearance) and 1.1 mm wide shield pads. Its 0.40 mm contact holes still break the PCBWay hole, ring and hole-to-hole rules; see `KNOWN_ISSUES.md`.

Use `sprocklets:SOT-23_EBC` for SMT `Device:Q_NPN` (MMBT2222A) — same `B`/`E`/`C` pad names; stock `Package_TO_SOT_SMD:SOT-23` uses numeric pads `1`/`2`/`3`.

The four `SAMTEC_*` footprints are our own, drawn by `generate_samtec.py`: change the script, not the files. They use unmodified CADENAS STEP models (CC BY-ND 4.0: never edit or re-export the files). The footprint's `(model ...)` block positions them: SSW rotate `(0,180,0)` offset `(-6.35, 1.4, 1.4) mm`; TSW rotate `(0,180,180)` offset `(-6.4, -1.5, 1.8) mm`. A silk rectangle marks the through-hole pad row; the larger outline is the connector body (off-board when placed on a cog edge).

The other models in `sprocklets.3dshapes` (TE terminals, Bourns fuse, Waveshare module) are our own simplified ones, drawn by `sprocklets.3dshapes/generate_models.py`. Don't add a manufacturer's model unless its licence allows sharing it; draw one there instead.

`sboardc build` writes `fp-lib-table` next to each board pointing here plus system KiCad footprint libs.
