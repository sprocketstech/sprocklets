# Licence

Copyright (c) 2020-2026 Sprockets Technology

| What | Where | Licence |
|------|-------|---------|
| Hardware: schematics, PCBs, board definitions, parts, symbols, footprints, templates | `boards/` (except `firmware/` folders), `components/`, `lib/`, `templates/` | [CC BY-SA 4.0](LICENSES/CC-BY-SA-4.0.txt) |
| Firmware, register definitions and generated headers | `firmware/`, `boards/cogs/*/firmware/` | [MIT](LICENSES/MIT.txt) |
| Tools, scripts and everything else | `tools/`, `scripts/`, other files | [MIT](LICENSES/MIT.txt) |

## Exceptions

These files come from others and keep their own licence:

| Files | Origin | Licence |
|-------|--------|---------|
| `boards/cogs/G-LED-5V/firmware/lib/gled5v/candleEffect.h` | Mikey Sklar for Adafruit Industries, modified | MIT |
| `components/footprints/sprocklets.3dshapes/{SSW_106_02,TSW_106_16}_G_S_RA.step` | Samtec 3D models from CADENAS PARTsolutions, unmodified. Don't change them: the licence doesn't allow sharing modified copies | [CC BY-ND 4.0](https://creativecommons.org/licenses/by-nd/4.0/) |
| `docs/KiCAD_Custom_DRC_Rules_for_PCBWay/` | PCBWay design rules | The terms of its source |

**Compiled cog firmware** contains our MIT code and parts of two libraries that come with the AVR compiler: avr-libc
(modified BSD licence) and libgcc (GPL with the GCC Runtime Library Exception, which allows any use in compiled
programs). G-LED-5V also contains `candleEffect.h` above. Anyone who distributes compiled firmware, or a cog with the
firmware on it, must include the MIT and [avr-libc](LICENSES/avr-libc.txt) notices. `scripts/package-firmware` adds them.
