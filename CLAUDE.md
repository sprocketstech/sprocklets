# Sprocklets — instructions for Claude

Implementation repo for the Sprocklets modular hardware ecosystem: daisy-chained PCBs, 1″ wide
(power → controller → cogs) sharing a Samtec 6-pin I2C/CPGM bus. The normative spec is in
`../sprocklets_spec/`. Read it rather than paraphrasing from memory. **When the spec and this repo
disagree, the spec wins**: fix the implementation, or propose an explicit spec change. Don't follow
the code. This file is the only AI guidance for the repo; keep it current when rules change.

## Prime directives

1. **Never invent electrical facts.** Pinouts, pin mux, part numbers, MPN/Mouser numbers, device
   IDs and fuse values come from the spec, a `.part`, a schematic, or firmware. Cite which one.
   Label anything else "inferred".
2. **Spec wins, but say so out loud.** When you find a mismatch, report it and propose the
   implementation fix. Don't quietly "correct" either side.
3. **Hardware mistakes are expensive.** A wrong pin swap ships as a dead board. Check every
   connectivity change against the pinout tables, run `sboardc validate`, and say plainly what
   wasn't verified (ERC, DRC, PCB, bench test).
4. **The working tree is the user's.** Don't revert,
   clean, bulk-regenerate, or tidy files you weren't asked to touch. Back up files to the scratchpad
   before mechanical multi-file edits.

## Hard guardrails (do not, without explicit request)

- **Do not reroute ATtiny PB0/PB1/PB2/PB5** or load them with application circuits. They are
  I2C + CPGM at runtime *and* ISP at flash time. App GPIO is **PB3/PB4 only** (`MCU_PB3`/`MCU_PB4`).
- **`+3V3` is regulated only on power boards (`P-*`).** Never add a regulator to a controller (`C-*`)
  or a cog (`G-*`); they pass `+3V3` through unchanged. Only exception: USB-powered controllers (`C-ESP-12`,
  `C-ESP-H2`, and `C-RPI-01`, powered from the Pi's header) take `+3V3` from the host's own regulator. They have no PWR In, and their chain limit is 1 A
  (spec `controllers.md#usb-powered-controllers`). On a controller with PWR In (`C-ESP-12P`) never
  connect the module's 3V3 pin, and join its 5V pin to `+5V` only through the diode D1, which isolates module USB from the power board.
- **Connector genders: In = male `TSW-106-16` (`cog_in`), Out = female `SSW-106-02` (`cog_out`).**
  Power: `P-*` Out = male `TSW-108-16` (`pwr_out_8`), `C-*` PWR In = female `SSW-108-02` (`pwr_in_8`).
- **Male headers lie on the board, plastic ending exactly at the edge:** pad row 4.04 mm from the edge. Female sockets: pad row 10.03 mm from the edge
  (spec `hardware/mechanical.md#connector-position`).
- **No 8-pin power connector on `G-*` or `S-*`**, and no 6-pin chain header on a `P-*` output.
  Power boards connect only to the controller's PWR In.
- **All power boards use one Out pinout** (identical to PWR In); unused pins are NC, never repurposed.
- **The whole chain is limited to 2 A** on `+5V`. Every board on the power path (power, controller,
  each cog, structure) carries the downstream current through its `+5V`/`GND` traces, so those
  pass-through traces must be sized for 2 A (the 2 A net class, 1.34 mm minimum), not just for
  that board's own load. Power boards *should* provide a resettable fuse (PTC) on the input, except
  `P-PGM-FT`: as a bench programming adapter it needs no fuse and no TVS.
  `+3V3` is limited to 300 mA continuous (thermal) and counts inside the 2 A.
  Flag any design whose loads can exceed the budget.
- **No MCU, firmware or `.sprk` on `S-*`** structure boards. They are a pure 6-signal passthrough.
  `G-I2C-01` is a passive cog: no MCU, firmware or device ID. It includes `structure_passthrough` instead of `cog_base` and brings `SDA`/`SCL` out to a pin header and a Qwiic socket. The controllers' GPIO headers never carry the chain bus.
- **`G-RLY-01` J3 is isolated.** Keep all other copper at least 4 mm from J3, U2 pins 5–8 and their tracks, on both layers, and never put `+5V`
  or `GND` on J3 (spec `drivers.md#isolation`). No board is for mains: don't describe the isolation as a safety barrier, and keep the mains
  warnings on the board, in the spec and on the website.
- **Never reuse a device ID.** The registry is `../sprocklets_spec/protocol/device-ids.md`. Allocate
  there first, then declare the ID in the `.sprk`; the two must match.
- **Don't run `flash-firmware`, avrdude, or fuse programming** unless asked; it touches physical
  hardware. `hfuse` is `0xDD` (brown-out detection at 2.7 V; on the ATtiny85 that level is
  in `hfuse`, not `efuse`). Never set any other value: RSTDISBL kills ISP (PB5 is RESET/CPGM) and
  recovery needs HV programming.
- **Don't run `sboardc import`, `sboardc migrate`, or `scripts/migrate-boards*`** unless asked; they
  overwrite board sources. Never write into `../old/` (legacy, read-only reference).
- **Don't hand-edit derived files** (listed below), and never text-edit `.kicad_pcb` footprints.
  Footprint changes on a PCB go through KiCad's *Update PCB from Schematic* plus manual placement,
  which is the user's job.
- **`cog_base` owns J1, J2, U1, C1, R10.** Every cog schematic (except the passive `G-I2C-01`) must contain them; delta parts start at `C2`, `U2`, `J3`, and
  resistors use `R1`–`R9`. R10 (5.1 kΩ, `CPGM_OUT` to `GND`) holds the next cog in reset while this one is in reset.
- **Don't create `D-*` boards** or use `S-` for sensors. Cogs are `G-` only. No YAML for hardware source.

## Source of truth and data flow

```
<BOARD>.kicad_sch (tht, hand-authored in KiCad)  ──►  sboardc build
   ├─ REWRITES <BOARD>.sboard from the schematic netlist (delta only; keeps form / firmware / build)
   ├─ patches BOM fields (MFG, MFG_PART, MOUSER_PN, DESC, PKG, MOUNT) on the tht schematic from .part
   ├─ validates, then emits the variant projects + schematics (smt_0402)
   └─ writes bin/<BOARD>/<BOARD>-<variant>.bom.xlsx
```

| Kind | Files | Rule |
|------|-------|------|
| Source | tht `<BOARD>.kicad_sch`, all `.kicad_pcb` (edited in KiCad); `components/*.part`, `components/symbols/`, `components/footprints/`; `lib/*.sboard`; the `form`/`firmware`/`build` blocks of each `.sboard`; firmware sources and `.sprk` | edit |
| Derived, committed | `.sboard` connectivity, `smt_*/<BOARD>-smt_*.{kicad_sch,kicad_pro}`, `sym-lib-table`, `fp-lib-table` | never hand-edit; rebuild |
| Build output, ignored | `bin/`, `obj/`, generated `registers.h`/`init.cpp`/JSON/SDK headers | never edit |

Connectivity changes belong in the schematic. A hand edit to `.sboard` connections is lost on the
next build. When a change needs KiCad, say so; text-edit a schematic only for mechanical, verifiable
substitutions (e.g. renaming a symbol/footprint across instances). After that, run
`sboardc build` and diff the output. After any build, run `git diff --stat` and report what changed.

The derived `.sboard` files look lossy (e.g. `G-LED-5V.sboard`: Q1 only has EMITTER connected,
R1.1 floats, `MCU_PB3/PB4` unused). Check the schematic before reasoning about a circuit.

Exception: when the schematic yields no wires at all, `sboardc build` keeps the existing `.sboard`
connects (`extract.go`, `loadPreservedConnectivity`).

## Layout

| Path | Contents |
|------|----------|
| `components/*.part` | Named parts, per-variant BOM (`tht`, `smt_0805`, `smt_0402`, or `default`) |
| `components/symbols/sprocklets.kicad_sym` | Custom symbols. The 6-pin Samtec symbols carry role pinouts: `TSW-106-16` = In names, `SSW-106-02` = Out names |
| `components/footprints/sprocklets.{pretty,3dshapes}/` | Custom footprints (Samtec, logo, terminals) + STEP |
| `templates/kicad/sprocklet-<n>su/` | KiCad project templates, 2–12 su long: J1/J2, `+3V3` and `+5V` rails, GND zones, logo, outline. Their `.kicad_dru` and net classes come from `sboardc fab` |
| `lib/*.sboard` | Base fragments: `cog_base`, `controller_base`, `controller_usb_base`, `power_base`, `structure_passthrough`, `structure_terminator`. Changes affect every board |
| `boards/{cogs,controllers,power,structure}/<NAME>/` | Board folder: tht `.kicad_sch`/`.kicad_pcb`, `.sboard`, `smt_*/` variants |
| `boards/dev/<V-*>/` | Cog ISP programmer adapters `V-COG-P1`, `V-COG-P2` (spec `isp-programming.md`): plain KiCad projects, no `.sboard`, not built by `sboardc` and not on the website. `sboardc fab` and `check-drc` cover them |
| `boards/cogs/<G-*>/firmware/` | `<G-*>.sprk`, `platformio.ini`, `src/`, `test/` |
| `firmware/lib/{definitions,templates}/` | Shared sprk (`sprocklet.sprk`, `sprocklet_switch.sprk`) and sprkc templates |
| `firmware/common/libraries/` | `sprocklet` runtime (editable); `SprockletCore`: `main()`, `millis()` on Timer0, `analogRead()`, `random()` (no Arduino core: don't add `framework = arduino`); `SprockletWire`, our I2C target driver for the USI (its register writes follow the ATtiny85 datasheet step by step: test any change on a real bus); SprockletMocks. No GPL or LGPL code here or in the cogs: firmware is MIT |
| `firmware/sdk/sprocklets/` | Generated host headers (`sprkc sdk`) |
| `tools/sboardc`, `tools/sprkc` | Go compilers (`go.work`, Go 1.26) |

## Commands

Windows host; bash scripts have `.ps1` twins. Use `go run` if the binaries aren't installed.

```bash
go run ./tools/sboardc/cmd/sboardc validate ./components ./lib ./boards   # read-only — run often
go run ./tools/sboardc/cmd/sboardc build boards/<cat>/<B>/<B>.sboard      # one board; rewrites .sboard
go test ./tools/sboardc/... ./tools/sprkc/...                             # after compiler changes
./scripts/build-hardware <B>     # sboardc build + BOM + STEP export (needs kicad-cli)
./scripts/build-firmware <B>     # sprkc + PlatformIO attiny85 → bin/<B>/firmware.hex + manifest
./scripts/package-firmware <dir> # every built .hex + licence notices; CI publishes them as a release on a firmware-v* tag (only push one when asked)
./scripts/generate-sdk           # host headers, also copied into ../esphome-sprocklets (one file per device_version)
go run ./tools/sprkc/cmd/sprkc sync-host -check ../esphome-sprocklets   # are its headers and register maps current?
go run ./tools/sprkc/cmd/sprkc sync-host -check ../sprocklet_pi         # same for the Pi package's JSON maps
go run ./tools/sboardc/cmd/sboardc fab                                    # fab rules + net classes into every .kicad_pro/.kicad_dru (boards/ and templates/)
(cd ../sprocklets_website/src && npm run sync)   # update the website; last step of every board, .sprk or spec change (see Website)
./scripts/check-drc [<B>...]     # KiCad DRC (combined OSH Park + PCBWay rules) on every PCB → obj/drc/
pio test -e desktop              # unit tests (GoogleTest + SprockletMocks), from a firmware dir or firmware/common/libraries/sprocklet
```

`pio test -e desktop` needs a host `gcc`/`g++` on PATH; PlatformIO's `native` platform doesn't bundle
one. This Windows host has WinLibs MinGW-w64, so it runs directly. Desktop envs use `test_framework = googletest` and `-std=gnu++17` (GoogleTest
1.17 needs C++17). Test suites live in `test/test_<name>/`, each with its own `main()`.

Current baseline: `validate` passes with no warnings; all
`go test` packages pass. Desktop tests: `sprocklet` 23/23, `G-LED-WS` 22/22, `G-LED-5V` 7/7, `G-GPIO-01` 12/12, `G-DHT-01` 12/12, `G-SHT-01` 12/12, `G-DST-01` 26/26, `G-RLY-01` 16/16. If you
make any of these worse, say so.

## Spec essentials (verify against `../sprocklets_spec/hardware/connector-and-bus.md`)

**Chain In (male `TSW-106-16`)**: 1 `+5V` · 2 `GND` · 3 `SDA` · 4 `SCL` · 5 `+3V3` · 6 `CPGM`
**Chain Out (female `SSW-106-02`)**: 1 `+5V` · 2 `GND` · 3 `SDA` · 4 `SCL` · 5 `+3V3` · 6 `CPGM_OUT`
Mating is pin *n* ↔ pin *n* (so Out 6 `CPGM_OUT` → In 6 `CPGM`). Both Samtec right-angle parts sit on the top side at the
same rotation (270°), so their pad rows run the same way.

**Power Out (all `P-*`, male `TSW-108-16`) = Controller PWR In (female `SSW-108-02`)**, pin 1↔1:
1 `+5V` · 2 `GND` · 3 `+3V3` · 4 `TX` (ESP8266 TXD, out) · 5 `RX` (ESP8266 RXD, in) · 6 `GPIO0` · 7 `RST` · 8 `ADC` (optional divided
`+5V` sense, 0–1 V at the ESP8266 pin). `P-USB-CP` populates 1–3; `P-PGM-FT` populates 1–7
(DTR→`GPIO0`, RTS→`RST`; UART crossed over: FTDI RXD ← pin 4, FTDI TXD → pin 5); pin 8 optional on both.

**ATtiny85 fixed mux:** PB5=`CPGM`/RESET (In 6) · PB0=`SDA`/MOSI (In 3) · PB2=`SCL`/SCK (In 4) ·
PB1=`CPGM_OUT`/MISO (**Out 6**). VCC is `+3V3` (In 5), decoupled by `cog_base` C1 (100 nF, next to the pins). ISP needs **both** connectors, and the
programmer supplies target VCC on In 5: 3.3 V, or 5 V with the cog off the chain and no 3.3 V device wired to it.

**Bus:** I2C 100 kHz, 7-bit; pull-ups (5.1 kΩ to `+3V3`) only on the controller. Unaddressed cog
= `0x0A` (not `0x00`, the I2C general call, nor `0x77`, where common sensors sit); assigned `0x10 + position` in plug order, up to `0x76`, skipping addresses reserved in the host for other devices; reg `0xff` = set/read address (outside the register file, so registers are `0x00`–`0xfe`); registers are
big-endian. Header: `device_id` (0–1), `device_version` (2–3), `device_address` (4); device regs
start at 5. Max 15 data bytes per write. ESP8266 defaults: SDA=GPIO4, SCL=GPIO5, CPGM=GPIO2.

**Mechanical:** terminal blocks go on the outer long edge (top in KiCad, In on the left), wires facing out, so both rows of a chain folded by a right corner can be wired (spec `mechanical.md#terminal-blocks`). 1 su = 12.7 mm (0.5 in); straight boards are 2 su wide, corner boards (`S-RCN` turns right, `S-LCN` left) 4 su, and any whole number of su long (at least 2 with In and Out on opposite ends); 1.6 mm thick; board name and PCB version on the bottom silkscreen as `<NAME> v<N>`, `N` raised for each changed PCB sent to fab (spec `mechanical.md#pcb-requirements`); cogs are `{N}su_wtiny`
(In and Out on opposite short edges). Net classes: `Default` (signals) 0.2 mm, `1A` (`+3V3`) 0.51 mm,
`2A` (`+5V`/`GND`) 1.34 mm minimum on every pass-through and load path; vias 0.6/0.3 mm.

**Power budget:** 2 A maximum at the power board input for the entire chain (controller + all cogs +
their loads, including `+3V3` loads, since the regulator draws from `+5V`). `+3V3`: 300 mA continuous,
set by regulator heat (1.7 V drop). Reference regulators: LM1086CT-3.3 (tht, 10 µF tantalum out) and
AZ1117CH-3.3 (SMD, 10 µF ceramic out), same pinout, both with current limit and thermal shutdown.
Power boards *should* include a resettable fuse. Reference loads: ESP8266 80–170 mA; cog logic
< 10 mA each; WS2812 ~60 mA per LED at full white, so a full 70-LED RGB `G-LED-WS` strip (~4.3 A) does
**not** fit; the cog firmware limits it via its `powerLimit` register (default 1500 mA; 65535 = off, only for strips with their own supply). `G-LED-WS` limits: 70 RGB or 50 RGBW LEDs; colour order is the host's job.

**3D models:** never add a manufacturer's model unless its licence allows sharing it, and list it in `LICENSE.md`; otherwise draw one in
`components/footprints/sprocklets.3dshapes/generate_models.py`. The two Samtec `.step` files are CC BY-ND: never modify them.
**Samtec footprints** are drawn by `components/footprints/generate_samtec.py`; change them there. Don't add downloaded (SnapMagic, Ultra Librarian) symbols or footprints: their terms don't allow sharing the files.

**Fabrication rules:** every board must pass both OSH Park (2-layer) and PCBWay (2-layer, 1 oz). One
combined rule set takes the stricter value of each (spec `hardware/mechanical.md#fabrication-rules`):
track/clearance 0.1524 mm minimum, vias 0.6/0.3, plated pad holes ≥ 0.5 mm with a 0.25 mm ring, hole to
hole 0.5 mm between nets, copper to edge 0.5 mm, silk text 0.8 mm / 0.15 mm, mask expansion 0.0508 mm.
`tools/sboardc/fab.kicad_dru` is the single source (keep `internal/emit/assets/fab.kicad_dru` identical;
a test checks). `sboardc fab` (and `sboardc build`) writes it as each project's `.kicad_dru` and sets the
Board Setup floors, track/via presets and net classes (`Default`, `1A`, `2A` with patterns `+5V`, `+5VP`,
`GND`, `+3V3`, `+3.3V`) in every `.kicad_pro`; edit the source, not Board Setup, or the next build resets
it. `./scripts/check-drc` must pass before a board is ordered. Footprints must meet the rules too: a
1.27 mm-pitch TO-92 can't have a 0.25 mm ring, hence `sprocklets:TO-92_Inline_Wide_EBC`. DSL net
ampacity (`+5V 2A`) is still parsed but unused; net classes come from the fixed table in `fab.go`.

**Exact net names:** `+5V +3V3 GND SDA SCL CPGM CPGM_OUT` (chain); `TX RX GPIO0 RST ADC` (power).

## DSL reference (`.part` / `.sboard`)

Hand-written recursive-descent DSL, not YAML. `//` line comments.

**Fragments** (`lib/`, included, never top-level):

| Fragment | Provides |
|----------|----------|
| `cog_base` | J1 `cog_in` (male), J2 `cog_out` (female), U1 `attiny85`, C1 `100nfcapacitor`, R10 `5k1resistor`; bus nets + `MCU_PB3`/`MCU_PB4`. No regulator |
| `controller_base` | J1 `pwr_in_8` (8-pin PWR In), J2 `cog_out` (Chain Out); board adds ESP, pull-ups |
| `controller_usb_base` | J2 `cog_out` only, for controllers that only ever run from their host's supply (`C-ESP-H2`, `C-RPI-01`) |
| `power_base` | J1 `pwr_out_8`; exports `+5V GND +3V3 TX RX GPIO0 RST ADC`; board adds input connector, resettable fuse, `+3V3` regulator (`lm1086` / `az1117c`) |
| `structure_passthrough` | J1 `cog_in` + J2 `cog_out`, all six signals through |
| `structure_terminator` | J1 `cog_in` only (ends the chain at the last cog's Out socket) |
| `cog_chain_base` | *(planned)* chain passthrough, no MCU |

**Board** (connectivity derived from the schematic; hand-maintain `form`, `include`, `firmware`, `build`):

```
board G-LED-5V {
    form 3su_wtiny
    include cog_base
    nets {                             // every `net X` used in connect must be declared
        LED1
        SW1
    }
    components {
        J3 : terminal_4                // REF is the KiCad designator
        R1 : 1kresistor
    }
    connect {
        J3.LED+ -> net +5V             // logical pin names come from the .part
        R1.1 -> J3.LED-                // pin-to-pin needs no named net
    }
    firmware sprk "firmware/G-LED-5V.sprk"   // relative to the .sboard
    build tht { variant tht }
    build smt_0805 { variant smt_0805 }
}
```

Net ampacity: `+5V 2A`, `GND 2A`; default `500mA` if omitted (informational today).
Default builds: `tht`, `smt_0805`.

`build usb { variant tht omit J1 R4 D1 }` leaves parts out of the BOM; their footprints stay, with no DNP mark. A non-`tht` build with the same variant as `tht` shares the tht
schematic and PCB and only gets its own BOM (`G-I2C-01`'s `smt_0402`). Comments in a `.sboard` are lost on build.

**Publishing:** `build smt_0402 { variant smt_0402 omit J4 unpublished }` keeps a build off the website (`unpublished` comes last). A board with only
unpublished builds is left out of the website, `sync-host` (ESPHome and Pi) and `package-firmware`. By decision every through-hole build is published and every
surface-mount one (`smt_0402`, `G-SHT-01`, `C-ESP-12F`, `C-ESP-H2P`) is not; mark new surface-mount builds too, and publish one only when the user asks.
Readers of the flag: `sboardc`, `sprkc` (`internal/sdk/published.go`), `package-firmware`, the website's `sync.mjs`.

**Part**:

```
component 1kresistor {
    kind resistor
    value 1k
    tol 1%
    pin 1 A                            // pad number, logical name
    pin 2 B
    variant smt_0805 {                 // or: tht, default
        package "0805"
        footprint Resistor_SMD:R_0805_2012Metric
        symbol Device:R
        mount smd                      // smd | tht
        mfg Vishay
        mfg_part CRCW08051K00FKEAC
        mouser 71-CRCW08051K00FKEAC
        desc "RES 1K OHM 1/8W 1% 0805"
    }
}
```

`sboardc` checks: undeclared net, unknown designator/pin/part, include not found, duplicate
designator, part missing the build's variant, invalid ampacity, top-level board without `build`,
cog without `cog_base` + `firmware` (unless it includes `structure_passthrough`), missing `.sprk` (error); unused nets and duplicate merged
nets (warning). It does **not** yet check the pin mux (PB0–PB5).

**SMD build (`smt_0402`)**, for PCBWay: 0402 passives, SMD parts as small as practical. Samtec connectors and terminal blocks stay
through-hole; pin headers (not P-PGM-FT's J2) and IC sockets are left out with `omit` (spec `surface-mount.md`). A variant may set
`value` when its part has another name (AZ1117C for LM1086). `sboardc` changes a part's symbol for a variant only if the new one is
embedded in the schematic with the same pin positions; otherwise the drawn symbol stays. The schematic links pads by **pin number**, so
a variant's footprint must use the symbol's pin numbers: `Device:Q_NPN` has `E`/`B`/`C`, hence `sprocklets:SOT-883_EBC`. New
`smt_0402` PCBs start empty and need a layout in KiCad; `check-drc` reports `malformed outline` until then.

**Minimal BOM:** use the parts in `../sprocklets_spec/hardware/components.md`, one per value and build; one primary function per `G-*` board; every passive has a stated purpose; no
speculative parts; reuse a catalog part before adding one; never duplicate what `cog_base` provides.
Don't bulk-port legacy boards. Port them one at a time, on request.

## Workflows

**New cog (`G-*`)**:
1. Confirm the board has one primary function.
2. Allocate a `device_id` in the spec registry, then write the `.sprk`: that ID, `friendly` names, `readonly` on sensor/status
   registers, and the shared `sprocklet_switch.sprk` types for switches.
3. Reuse a `components/*.part` where one exists; a new `.part` needs full BOM fields for every build variant.
4. Draw the schematic in KiCad on the `cog_base` circuit (chain In/Out + ATtiny85). Put the delta
   circuit on PB3/PB4 and/or `+5V` only.
5. Give the `.sboard` `form {N}su_wtiny` (N = length in su), `include cog_base`, `firmware sprk "firmware/<G-*>.sprk"`
   and its `build` blocks.
6. Validate, build, and run the desktop tests.
7. Update the website ([below](#website)).

Keep timing work (PWM, effects, debounce, sampling) on the cog.

Before proposing a cog, check: `G-` prefix · `form {N}su_wtiny` · `include cog_base` · delta only on
PB3/PB4 or `+5V` · exact net names · no 8-pin connector · nothing duplicated from `cog_base` ·
registry-allocated `device_id` · load fits the 2 A chain budget · `+5V`/`GND` pass-through at the 2 A
class · host config lists cogs in physical plug order.

**New `.part`**: check `components/` for an existing match first. Use named parts (`10kresistor`),
not parameterized ones. Every variant needs `footprint`, `symbol`, `mount`, `mfg`, `mfg_part`,
`mouser` and `desc` (plus `package` for passives). Prefer stock KiCad libraries; use `sprocklets:`
only when pin names or geometry require it. Never invent MPN or Mouser numbers: leave a marked TODO
and tell the user.

**Firmware**: board code subclasses `Sprocklet<N>` and implements
`onBoot/onSetup/onLoop/onRegisterUpdate`. `onLoop` runs only after address programming. Readonly
registers are host-enforced only; firmware doesn't reject writes to them. The runtime's watchdog resets the
cog after 1 s without a `loop()`, so never block that long in a callback; wait with `sprocket_delay()`.

**Register change on an existing cog**: raise `device_version` in the `.sprk` and in the spec registry, unless that
version was never on a cog. Run `generate-sdk`: it adds `<G-*>.v<n>.h` to `../esphome-sprocklets` and keeps the old one.
Then add `RegistersV<n>.cpp` there and list it in `REGISTER_MAPS`, so ESPHome drives old and new cogs. `sync-host`
refuses changed registers without a new version. Then update the website ([below](#website)).

**Any other edit to an existing board** (schematic, PCB, BOM fields): validate, build, then update the website ([below](#website)).

**Spec changes**: propose them in `../sprocklets_spec/` as a separate, explicit step. The same fact
appears in several spec files, so update every occurrence. Then update the website ([below](#website)).

### Website

`../sprocklets_website` (https://sprocklets.sprockets.tech) publishes every board, the spec and the ESPHome and Raspberry Pi
guides. **A new or changed board isn't finished until the site matches it.** Update it, as the last step, after any change to:
a schematic or PCB, a `.sprk`, BOM fields, the spec, the `*-example.yaml` files or README of `../esphome-sprocklets`, the
README of `../sprocklet_pi`, or the `.scad` files of `../sprocklet_case` (the site's chain builder, `/build`, runs them).

```bash
cd ../sprocklets_website/src     # needs Node 22, Go and kicad-cli; run `npm ci` once
npm run sync                     # regenerates pinouts, registers, parts, pictures, spec and examples
npm run sync:check && npm run build && npm run check-links
```

- **Not sure whether the site is current?** Run `npm run sync:check`: it changes nothing and exits 1 if something is out of date.
- The pipeline doesn't sync. What `sync` changes must be committed in `sprocklets_website` along with the source change.
- **Unpublished board** (see *Publishing* above): `sync` leaves out its page, pictures, case data and the spec's `hardware/surface-mount.md`, and fails if a guide or another spec file names it (only the device ID registry may). Its hand-written
  `content/boards/<BOARD>.md` stays as a draft. To publish: remove the flag, move its spec text to the public files, sync, and add the board to the guides.
- **New board:** `sync` fails until `content/boards/<BOARD>.md` exists. Write it as `../sprocklets_website/README.md#adding-a-board`
  describes. A cog also goes in the component table and examples of `content/guides/esphome.md`.
- **Changed board:** reread its `content/boards/<BOARD>.md`. `sync` can't tell when the hand-written summary, connector
  titles or pin notes no longer fit. The same goes for limits quoted in `content/guides/`.
- **Changed footprint or 3D model:** run `npm run sync -- --force`, because pictures are only redone when a PCB or schematic changes.
- Set `status: tested` only when the user says the board passed its bench test.
- Never edit `content/generated/` or `public/boards/`: fix the source and sync again.
- Pushing the website repo's main branch publishes it. Don't push unless asked, and list the site changes in your report.

## Open items

| Topic | State |
|-------|-------|
| `C-ESP-12`, `C-ESP-12P` | Two boards with the same designators for shared parts, `build tht` only. **No parts under the module on either.** **C-ESP-12**: 5 su × 2 su, USB powered through F1, no J1/D1/R1/R4; M1/M2 in the left corners, clear of the module; F1 above J5 (GPIO header), R2 below it and R3 below J2, in one row 2.8 mm from the edge. **C-ESP-12P**: 6 su × 2 su, PWR In (J1), D1, R4, no F1 and no holes (the power board has them); the module starts right of J1 and its 3V3 pin is not connected; R2/R4 between antenna and J5, R3 above J5, D1 below it. Both pass `check-drc` and schematic parity. `+5V` must not go through a via (2 A). `GND` vias: only the few that join pour areas cut off by tracks; the one beside J5 pin 6 stops a DRC `starved_thermal` error. Not checked: mechanical fit |
| `C-ESP-H2` | 4 su × 2 su (50.8 × 25.4 mm), passes `check-drc` and schematic parity. M1/M2 in the left corners with F1 between them, then the module (USB at the top long edge, antenna at the bottom one), J1 (GPIO header), R1/R2 and J2. `+5V` must not go through a via. `+3V3` necks to 0.44 mm between pads. The U1 3D model is our own simplified one (`sprocklets.3dshapes/generate_models.py`), whose file name still says C6. Not checked: module fit. Host firmware: ESPHome with `zigbee:` or `openthread:` (no Wi-Fi), see `../esphome-sprocklets/esp-h2*-example.yaml` |
| G-LED-5V tht layout | 3 su × 2 su, 38.1 × 25.4 mm (2 su is too short), passes `check-drc` and schematic parity. In pad row 4.04 mm from the left edge, Out pad row 10.03 mm from the right edge, pins centred, pin 6 at top: the convention for every board (spec `mechanical.md#connector-position`). Offsets come from the Samtec footprints, not yet checked against Samtec drawings. U1 uses `sprocklets:DIP-8_W7.62mm_Socket_1.0mm` (1.0 mm holes: the Preci-Dip socket pins are 0.78 mm, too tight for the 0.8 mm holes of the stock KiCad footprint). J3 is at the top edge (spec `mechanical.md#terminal-blocks`), wholly on the board, its wire-entry face flush with that edge, U1 below it and C1 in the top left corner. J3's `+5V` comes from Out pin 1 on the back (1.34 mm), because it may not go through a via. `GND` is the two zones only (narrowest neck about 2.5 mm, keep the 1.34 mm minimum when editing), with no vias; the short `GND` stub on U1.4 stops a DRC `starved_thermal` error, so keep it |
| Cog layout style | Drawn by the user on G-LED-5V, reused on G-LED-WS and pre-routed in every template: `+3V3` leaves In pin 5 outward, loops over the top edge (0.51 mm, 0.9 mm from the edge) and enters Out pin 5 from outside; `+5V` runs along the bottom edge (1.34 mm, 1.17 mm from the edge). Terminal blocks are at the top edge, over the `+3V3` rail. `SCL`/`SDA`/`CPGM_OUT` run as a bundle (0.2 mm tracks at 0.3525 mm pitch, the tightest the 0.1524 mm clearance rule allows). `GND` is zones only; vias only where a signal or an SMD `GND` pad needs one |
| G-LED-WS layout | Through-hole, 4 su × 2 su (50.8 × 25.4 mm) for easy hand soldering, J3 at the top edge, passes `check-drc` and schematic parity. Single build (`build tht { variant tht }`). Level shifter is `tc4427a` (DIP-8), because `lv1t34` is SMD only. U1 and U2 both have sockets (`dip8_socket`: J4, J5, BOM only) and their notches point opposite ways. C3 (`100ufcapacitor`, 100 µF on `+5V`) is optional: it is on the BOM and may be left unfitted. All resistors lie flat (7.62 mm pitch): R10 below U1, R3 and R2 upright (in plan) on either side of U2, which is below J3. J3's `+5V` runs up the right side on the top (1.34 mm). One `GND` via, under U2, joins the back pour between `SCL` and `SDA`; without it DRC reports `starved_thermal`. Keep parts out from under U1 and U2, which may be soldered without a socket. `GND` crosses on the back zone. Not built or bench-tested |
| `P-*` and `S-*` layouts | Schematic parity is clean. Sizes: P-USB-CP 3 su, P-PGM-FT 2 su, S-SPC-02 2 su (the number is the length in su, and In and Out do not fit on 1 su), S-TRM-01/S-RCN-01/S-LCN-01 1 su, S-TRM-02/S-RCN-02/S-LCN-02 2 su; corners are 4 su wide. S-LCN-01 is not a mirrored S-RCN-01 (that would reverse the pins), and S-LCN-02 has the same routing on S-RCN-02's outline and holes: `+5V` is the outermost track, `GND` and `+3V3` run on the back, no vias. M3 holes 4.0 mm from both edges (spec `mechanical.md#mounting-holes`, with the exceptions). P-PGM-FT uses 0805 passives, so its build is `build tht { variant smt_0805 }`. Not built or bench-tested |
| `C-RPI-01` | J1 shrouded 2×4 header (`pi_header_2x4`) to Pi pins 1–8 by a 2×4 IDC cable (`pi_cable_2x4`, W1, BOM only), pin *n* ↔ *n*: 1 `+3V3`, 3 `SDA`, 4 Pi 5 V → F1 (`ptc_1a1`) → `+5V`, 5 `SCL`, 6 `GND`, 7 GPIO4 → `CPGM_OUT`; 2 and 8 NC. No pull-ups (the Pi's 1.8 kΩ serve), no PWR In, 1 A budget. Netlist checked with `kicad-cli`, ERC 0 errors. 3 su × 2 su (38.1 × 25.4 mm), which leaves room for the mounting holes (M1/M2 in the left corners), passes `check-drc` and schematic parity. J1 is rotated 180° in the lower left, its odd row (`+3V3`, `SDA`, `SCL`, GPIO4) facing J2; F1 lies along the top edge above it. `SDA`/`SCL`/`CPGM_OUT` on the top; `+3V3` and `GND` on the back. `PI_5V` (top, x = 14.9 mm from the left edge) runs up left of J1 to F1; `+5V` (top) runs from F1 over the top and down the right edge under J2 into pin 1. Keep `PI_5V` that far left: 0.6 mm further right the top `GND` zone cannot reach J1 pin 6 (DRC `starved_thermal`). Bottom silk: `C-RPI-01 v1` and logo. Not checked: J1 outline against the Samtec drawing, cable fit. Host software: `../sprocklet_pi` (Python), maps kept by `sprkc sync-host ../sprocklet_pi` |
| `G-I2C-01` | In `boards/cogs/`. 2 su × 2 su (25.4 × 25.4 mm), no mounting holes, ERC 0 errors, passes `check-drc` and schematic parity. J4 (Qwiic) at the top edge, J3 (pin header) along the bottom edge. No `GND` vias. Not built or bench-tested |
| `G-GPIO-01` | Firmware, schematic, layout and host support are done (spec `drivers.md`). 3 su × 2 su, no vias. ERC 0 errors, passes `check-drc` and schematic parity. J3 is at the top edge, U1, R1 and R2 below it, R10 in the bottom row; IO2, PB3 and PB4 run on the back. Narrowest `GND` neck about 2.5 mm, on the back: keep the 1.34 mm minimum when editing. Not built or bench-tested. Delta: J3 `terminal_4` (1 `GND`, 2 `+3V3`, 3 `IO1`, 4 `IO2`; never `+5V`), R1 between `MCU_PB4` and `IO1`, R2 between `MCU_PB3` and `IO2` (220 Ω). `3.3V MAX` is on both silkscreens. PWM on `IO1` only, by decision. `OCR1A` must stay 0: Timer1 holds `CPGM_OUT` high through OC1A |
| `G-DHT-01` | Firmware, schematic, layout and host support are done (spec `sensors.md`). 4 su × 2 su, no vias. ERC 0 errors, passes `check-drc` and schematic parity. Delta: U2 `dht22` (soldered in; a DHT11 fits too) and J3 `pin_header_1x3` for a 3-pin module share `MCU_PB3`, so only one may be fitted; R1 pull-up, C2. J3 at the top edge, U2 at the bottom one; the data line and the `+3V3` feed to U2 run on the back. Narrowest `GND` neck 2.1 mm front, 3 mm back. Timer1 is a free-running 1 µs clock and must not drive PB1 (`CPGM_OUT`). Not built or bench-tested |
| `smt_0402` builds | G-LED-5V, G-LED-WS, G-GPIO-01, G-DHT-01, C-RPI-01, P-USB-CP, P-PGM-FT: laid out by script on 2026-12-25 on the outlines of the through-hole boards; netlists match, `check-drc` and schematic parity pass, no `+5V` through a via. `GND` stitching vias are spread over the free area, unlike on the through-hole boards. P-USB-CP's M1/M2 are 3.8 mm from the long edges. G-I2C-01 shares its tht PCB. `C-ESP-12*`, `C-ESP-H2` and `S-*` have none: the first are replaced by the boards below, the last have only connectors. P-PGM-FT keeps its FTDI header J2 on the BOM. Not reviewed in KiCad by the user, built or bench-tested |
| `C-ESP-12F`, `C-ESP-H2P` | SMD controllers with bare modules and PWR In (spec `surface-mount.md`), single build `smt_0402`, 4 su × 2 su, no mounting holes. Schematics and layouts generated 2026-12-25; the schematics use net labels instead of wires. ERC 0 errors, `check-drc` and parity pass. The antenna end is at the top long edge. On C-ESP-H2P the `GND` pour is cut into many small areas joined by vias: check it for `unconnected_items` after any edit, and keep the row of `GND` vias above C2, which carries chain current. Not built or bench-tested |
| `G-SHT-01` | SHT40 cog (spec `surface-mount.md`), SMD only, 2 su × 2 su. Firmware, schematic and layout done, ERC 0 errors, `check-drc` and parity pass; unpublished, no host support (needed before it's published; the website's chain builder refuses it until then: `NO_HOST_SUPPORT` in its `chain.ts`). A rule area keeps copper pour out from under U2, on both layers: keep it. The sensor sits on its own software I2C bus, PB3 `SDA` and PB4 `SCL`: write DDRB and PORTB there one bit at a time, because the chain's I2C interrupt writes DDRB too. Not built or bench-tested |
| `G-DST-01` | DS18B20 cog, up to 8 remote probes on a 3-way terminal (spec `sensors.md`). Firmware, schematic, layouts and host support are done (`sprocklet_dst`; the Pi uses the generic `Cog`). 3 su × 2 su, made by script from G-GPIO-01 on 2026-12-28. ERC 0 errors, `check-drc` and schematic parity pass. J3 (`terminal_3`): 1 `GND`, 2 `+3V3`, 3 `DATA`; R1 pull-up (`5k1resistor`) on `DATA`, R2 (`220resistor`) from `DATA` to `MCU_PB3`, C2. `tht`: no vias; `MCU_PB3` and R1's `+3V3` run on the back, whose `GND` neck is about 2.5 mm: keep the 1.34 mm minimum when editing. The firmware waits for `SprockletWire.busy()` before each 1-Wire bit: keep that, it spares the chain's bus. Probe numbers are saved in EEPROM and freed only by the `forget` register (1–8, 255 = all), by decision. It has the sprk option `command`, so hosts never restore it after a reset. Not reviewed in KiCad by the user, built or bench-tested |
| `G-RLY-01` | Two isolated outputs for relay board inputs (spec `drivers.md`). Firmware, schematic, layout and host support are done (`sprocklet_relay`, `RLY01`). 4 su × 2 su, both builds made by script from G-GPIO-01 on 2026-12-28. ERC 0 errors, `check-drc` and schematic parity pass; no vias on `tht`. Delta: U2 `ltv827` (soldered in, no socket), R1 (PB4 → relay 1) and R2 (PB3 → relay 2) to its LEDs, J3 `terminal_4` (1 `1+`, 2 `1−`, 3 `2+`, 4 `2−`). Rule area `isolation` keeps the pour out from under J3 and U2: keep it. Measured distance 4.3 mm (`tht`) and 4.4 mm (`smt_0402`) on both layers; DRC doesn't check it, so measure after any edit. The `+3V3` rail runs below U2 (`smt_0402`: between its pad rows, with the signals), not along the top edge. `GND` neck 1.85 mm on the back, 1.15 mm on the front: keep the back one above 1.34 mm. `smt_0402` is unpublished, uses LTV-827S-TA1 and has stitching vias (`GND` neck 2.45 mm on the back). Not reviewed in KiCad by the user, built or bench-tested |
| `V-COG-P1`, `V-COG-P2` | In `boards/dev/`. P1 2 su, P2 1 su, no mounting holes, ERC clean, pass `check-drc` and schematic parity. P1's target supply net is `+5VD` (ISP header pin 2 to socket pin 5), by decision. Not built or bench-tested |
| Fab rules on PCBs | Of the 34 PCBs `check-drc` fails 1: P-USB-CP (tht), only for the 32 J2 contact errors the spec allows (order from OSH Park). Its `smt_0402` PCB passes |

Known electrical and firmware issues (point them out, don't fix unless asked) are tracked in `KNOWN_ISSUES.md`.
Keep it current: remove an entry when it's fixed, and add new findings there.

## Reporting

Give the file and line for every claim (`components/cog_in.part:12`), and say where each fact
came from (spec, schematic, `.part`, firmware, or inferred). When you finish a change, list what you
ran (validate, tests, build, website sync) and what you didn't (ERC, DRC, PCB update, hardware test).
