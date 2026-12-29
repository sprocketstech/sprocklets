# Known issues (electrical)

From the schematic review on 2026-11-28 (`kicad-cli` netlist export + ERC on every tht schematic).
Fixed in that pass, and so not listed here: blank power-symbol Values that shorted all rails together
(P-PGM-FT, P-USB-CP, S-RCN-01/02, S-TRM-01/02); the stale 6-pin, reversed J1 symbol on both power
boards (now the 8-pin library symbol, pin 1↔1); the P-PGM-FT FTDI header wiring; the C-ESP-12 I2C
pull-ups (now 5.1 kΩ); the unwired G-LED-WS base circuit.

Sources are noted as (spec), (schematic), (`.part`), (firmware) or (inferred).

## Design gaps

| Board | Issue |
|-------|-------|
| C-ESP-12 | `+3V3` comes from the D1 mini's ME6211 in SOT-23-5. The spec allows 300 mA, but that is about 0.5 W in a very small package, so it may run too hot (inferred). Measure it at the bench before relying on more than about 150 mA |
| C-ESP-12P | D1 isolates module USB from the power board, but leaves about 4.2 V on the module's USB connector while the power board is on (D1 mini V4 schematic: VBUS is tied to the 5V pin). A switched-off computer may draw a small current, and USB-C to USB-C may not connect (inferred). Bench-check the module's 5V pin under Wi-Fi load and the current into an unpowered USB port |
| C-ESP-12P | The module feed through D1 has no fuse of its own and relies on the power board's. P-PGM-FT has none (below) |
| C-ESP-12, C-ESP-12P | Mechanical fit has only been checked in the KiCad 3D view, whose module model has no sockets. Before ordering, print the layout 1:1 and check the module, the socket height, and that a USB plug clears the two screw heads (C-ESP-12) or J1 (C-ESP-12P) |
| C-ESP-12P | The USB cable passes above J1 and the attached power board, so tall parts near the output edge of P-USB-CP (TO-220 regulator, fuse holder) may block it |
| C-ESP-12, C-ESP-12P | The GPIO header J5 is close to the module's antenna end (about 3 mm on C-ESP-12, 11 mm on C-ESP-12P), F1, R2 and R3 (C-ESP-12) or R2, R4 and D1 (C-ESP-12P) are close to it too, and tracks pass on both sides of the antenna. Wi-Fi range may drop, more so with wires on J5 (inferred): measure signal strength on the first board |
| C-ESP-H2 | No Wi-Fi: use Zigbee or Thread. ESPHome 2026.12 does not expose lights or text sensors over Zigbee, so lights need a template switch and number. Both examples compile; neither has run on a board, and I2C next to either radio stack is untested |
| P-PGM-FT | Auto-flash needs an adapter with DTR on header pin 2 and RTS on pin 6. They drive `GPIO0` and `RST` through R2 and R3 (1 kΩ). A standard TTL-232R cable has CTS# (an input) on pin 2, so it can reset the ESP but not select flash mode. `ftdi_6pin.part` still names that cable, and its Mouser number (768-FT232RL) looks like the bare chip's: pick the real adapter or header |
| P-PGM-FT | The ESP is held in reset while the host asserts RTS alone or with DTR (inferred; no two-transistor interlock). Serial monitors must leave both off (PlatformIO `monitor_rts = 0`, `monitor_dtr = 0`). A 5 V-logic adapter would drive the ESP RXD at 5 V: use a 3.3 V one (inferred) |
| P-USB-CP | F1 is now a PTC (`ptc_2a5`, Bourns MF-R250). It holds 2.5 A at 23 °C, 2.08 A at 40 °C and 1.93 A at 50 °C, so in a hot enclosure fit the MF-R300, which has the same outline. It adds up to 0.14 V of drop at 2 A (0.07 Ω after a trip), which makes the LM1086 input margin below tighter. The 1.2 mm lead stagger in the footprint is inferred, and the Mouser number is a TODO |
| P-USB-CP | J2 (GCT USB4085, all through-hole) has 0.40 mm contact holes with a 0.145 mm ring at 0.85 mm pitch (GCT drawing rev B). That meets OSH Park's minimums but breaks the PCBWay ones in `fab.kicad_dru` (0.5 mm hole, 0.25 mm ring, 0.5 mm hole to hole), and no pad change can fix it. The spec allows this one exception (`mechanical.md#fabrication-exceptions`): order from OSH Park. `check-drc` still reports it |
| P-USB-CP | U1 (LM1086CT-3.3) needs 4.75 V in for full-load regulation (TI SNVS039J). Check the 3.3 V rail at the bench with a long USB cable and full chain load (inferred) |
| G-LED-WS | C3 (100 µF bulk capacitor) is optional and small for a long strip, which may still need a larger one at the strip (inferred). Check fit with a 1:1 print. Bench-check the data signal and power-up behaviour |
| C-RPI-01 | `+3V3` comes from the Pi's 3.3 V header pin. Raspberry Pi publishes no limit for it; 50 mA is the usual figure, which is about five cogs (inferred). Measure before longer chains |
| C-RPI-01 | The cable's Pi end is not keyed. Turned round or moved along, it puts the Pi's 5 V on GPIO pins (spec warns). Not fixable on this board: the Pi header has no shroud |
| C-RPI-01 | The BCM283x I2C controller of the Pi 1–4 has a known clock-stretching fault, and the ATtiny85 (USI) and G-LED-WS stretch the clock (inferred risk). `sprocklet_pi` README gives the `i2c-gpio` workaround. Untested on hardware |
| C-ESP-H2P | KiCad's footprint for this module's antenna (ESP32-C6-MINI-1, same outline) keeps 15 mm clear beside it. The board has no copper for 6.3 mm on either side, because the chain connectors are in the way, so range may drop (inferred). Measure signal strength on the first board |
| C-ESP-12F, C-ESP-H2P | No mounting holes: the module and connectors fill the board. They are held by the power board and the case |
| G-RLY-01 | LTV-827 without a rank mark guarantees 50 % current transfer at 5 mA (Lite-On BNS-OD-C131/A4), so about 3.7 mA with 7.5 mA in the LED (calculated, 25 °C, no ageing). Sellers give 2–5 mA for relay board inputs, so a weak part on a demanding board may not switch. Rank C is safe, but no stock was found. Bench-check with several relay boards: 5 V `JD-VCC`, 12 V and 24 V, low and high trigger |
| G-RLY-01 | The outputs withstand only 6 V reversed (same datasheet), and nothing protects them against swapped wires at 12 V or 24 V |
| All `smt_0402` layouts, G-DST-01 (both), G-RLY-01 (both), C-ESP-12F, C-ESP-H2P, G-SHT-01 | Placed and routed by script (2026-12-25, G-DST-01 and G-RLY-01 2026-12-28), checked by DRC, parity and a calculation of the 2 A path (about 0.7–4 mΩ in `GND`, 6–18 mΩ in `+5V`), but never built. Look them over in KiCad, and compare a 1:1 print with real parts before ordering |
| P-USB-CP, `smt_0402` | U1 (AZ1117CH-3.3, SOT-223) loses about 0.5 W at 300 mA (1.7 V drop) into its copper area. Measure its temperature at full `+3V3` load (inferred) |
| `tc4427a.part` | Minimum supply is 4.5 V, so check `+5V` at this board on long or heavily loaded chains |

## Firmware and protocol

From the firmware review on 2026-12-16 (code reading, AVR builds, desktop tests; nothing bench-tested).
The controller firmware (`../esphome-sprocklets`) was reviewed and largely rewritten on 2026-12-17.

| Where | Issue |
|-------|-------|
| Controller and cogs must be updated together | Since 2026-12-20 the spec, the cog firmware, `esphome-sprocklets` and `sprocklet_pi` program addresses at `0x0A` (`0x77` from 2026-12-17, `0x00` before), and G-LED-WS has new registers (still `device_version` 1, as nothing is released). A controller or cog with older firmware doesn't work with the new ones |
| Other I2C devices next to the chain in ESPHome | `sprocklet` now offers the chain as an I2C bus with reserved addresses, and takes the ESP8266's shared `Wire` state back when there is a second bus. Compiled and tested against simulated cogs only: try a sensor on `G-I2C-01`, and a second bus on the C-ESP-12 GPIO header, on real boards. The chain runs at 100 kHz and allows 10 ms of clock stretching, so a sensor that needs a slower bus or stretches longer won't work on it |
| `sprocklet_pi` has no reserved addresses | It always assigns `0x10 + position`, so another device on the Pi's bus must stay above the last cog's address (spec `protocol/i2c.md#reserved-addresses` says a host should let the user reserve them) |
| `esphome-sprocklets` not tested on hardware | Addressing, recovery and fault counting pass a simulated-chain test (`tests/chain_test.cpp`). The light and switch code is only compiled, with ESPHome 2026.12.1. Try it on a real chain, including pulling a cog and a brown-out |
| New I2C and LED drivers and startup code | `SprockletWire`, `ws_strip` and `SprockletCore` replaced TinyWireS, light_ws2812 and the Arduino core on 2026-12-23. All four cogs pass a simulated bus at 10 and 100 kHz (repeated START, back-to-back writes, broken transfers, traffic during LED frames), and the clock and analog readings are right there, but nothing has run on a chip. The simulator had to be corrected to match the datasheet's USI description, so it can't prove the driver right. Before relying on it, look at SDA and SCL on a logic analyser with a real controller: START hold, a repeated START followed by a read, and a START during an LED frame |
| G-LED-WS signal timing | 1 = 750 ns high, 0 = 250 ns high, every bit 1375 ns, measured in simulation on the 2026-12-23 build. The ATtiny's internal oscillator tolerance moves these, and 750 ns is the SK6812RGBW maximum. Check on a scope and with real strips |
| G-LED-WS frame time | Interrupts are off for about 2.3 ms while 70 LEDs are sent (`millis()` can lose a tick), and SCL is stretched if a transfer starts then. The ESPHome controller allows 10 ms of stretching |
| G-LED-5V effects | Breathe, candle and sparkle ignore `ledBrightness` |
| G-GPIO-01 firmware | Built and desktop-tested only, never run on a chip. At the bench, check PWM at 0, 1, 254 and 255, analog accuracy, and that the next cog keeps running while modes change. `sprocklet_gpio` (ESPHome) is only compiled for the ESP8266, and `GPIO01` (`sprocklet_pi`) only runs against simulated cogs |
| G-DHT-01 firmware | Built and tested against simulated waveforms only, never with a chip or sensor. At the bench, check a DHT22 and a DHT11, below 0 °C too (the DHT11 sign bit is from one datasheet only), and the bus while a reading is taken: the cog can hold SCL for up to 5.5 ms. `sprocklet_dht` is only compiled for the ESP8266, and `DHT01` (`sprocklet_pi`) only runs against simulated cogs |
| G-SHT-01 firmware | Built and tested against a simulated sensor only. At the bench, check the sensor bus on a logic analyser, and that the chain's bus keeps working while the sensor is read. No host component yet |
| G-DST-01 firmware | Built and tested against simulated probes only. At the bench, check several DS18B20 at once, a long cable, a DS18S20 (its decoding follows the Linux driver, not its data sheet), and SCL while probes are read. `SprockletWire.busy()` was added for it and only reads USI flags; check that too. Check that probe numbers survive power cuts, also during the first reading (EEPROM). `sprocklet_dst` (ESPHome) is only compiled and run against a simulated cog |
| G-RLY-01 firmware | Built and desktop-tested only, never run on a chip. At the bench, check that both relays stay off from power-up to the first command and during a controller restart, and check the interlock pause and pulse length on a scope. `sprocklet_relay` (ESPHome) is only compiled for the ESP8266, and `RLY01` (`sprocklet_pi`) only runs against simulated cogs |
| `lib/led-5v/` in G-LED-5V | Duplicate generated `registers.h`/`init.cpp`; the build uses `lib/gled5v/` |

## Schematic / catalog hygiene

| Where | Issue |
|-------|-------|
| `sboardc` part matching | A value with no catalog part is matched by footprint alone: P-PGM-FT C1/C2 at 4.7 µF became 10 µF and 100 nF (2026-12-16). It should be an error. P-PGM-FT now uses 10 µF for both, as the spec's parts list asks; the AP2115 datasheet only names 4.7 µF, so check output stability at the bench |
| P-USB-CP | Pre-fuse rail renamed `VBUS` and post-fuse `+5VP` renamed `+5V`, so the Out net matches the spec name and `power_base` |
| SMD parts | Mouser numbers of most new `smt_0402`, module and SHT40 parts are marked TODO. PCBWay buys by manufacturer number, so this doesn't block an order there. PCBWay asks for at least 100 of each 0402 part or smaller (its assembly guidelines) |
| `sprocklets:USB_C_Receptacle_GCT_USB4105` | KiCad's footprint, changed to meet the fab rules: shell pads 1.1 mm wide, power pads 0.02 mm shorter. Passes DRC on a test board. Check a 1:1 print against a real part |
| Omitted parts | `omit` leaves a part off the BOM, but the schematic and PCB don't mark it as not fitted. Tell PCBWay which designators stay empty: G-DHT-01 U2 and J3, C-ESP-12F J5, C-ESP-H2P J3, G-I2C-01 J3 |
| `dht22.part` | Check the G-DHT-01 layout 1:1 against a real sensor: the outline is KiCad's AM2302 footprint |
| `dip8_socket.part` | Mouser number came from a search result, not the live product page: confirm before ordering |
| `terminal_3.part` | The footprint and 3D model follow the 2- and 4-way ones, not a TE drawing: compare a 1:1 print with a real part |
| G-LED-5V | `terminal_4.part` pin names (1 LED+, 2 LED−, 3 SW1, 4 SW2) don't match the wiring (1 GND, 2 SW, 3 +5V, 4 LED−), so the `.sboard` reads `J3.LED+ -> net GND` (`G-LED-5V.sboard:19-22`). The circuit is right; rename the part pins |
| G-GPIO-01 | Uses the same `terminal_4.part`, so its `.sboard` reads `J3.LED+ -> net GND`, `J3.SW1 -> net IO1`. The schematic is right (netlist checked by pin number) |
| G-RLY-01 | Uses it too: its `.sboard` reads `J3.LED+ -> net OUT1P`. The schematic is right (netlist checked by pin number) |
| `ltv827.part` | Mouser number of the surface-mount part, `859-LTV-827S-TA1`, is from an aggregator listing, product page not opened: confirm before ordering. The through-hole one is confirmed |
| `ptc_1a1.part` | Mouser number `652-MFR110` is from the listing URL, page not opened: confirm before ordering. The footprint's 1.0 mm drill and its pad offsets (5.1 mm along, 1.2 mm across) are inferred. Bourns' STEP model puts the lead ends 4.8 mm along and 2.5 mm across, so the leads may not drop into the holes. Check the Bourns MF-R110 drawing before ordering. The 3D model is placed as a best fit between the two (`Fuse_Bourns_MF-R110.kicad_mod`) |
| All boards except C-RPI-01, C-ESP-12, C-ESP-12P, C-ESP-H2, G-I2C-01 | No `<NAME> v<N>` on the bottom silkscreen (spec `mechanical.md#pcb-requirements`, board marking, added 2026-12-18). Add it in KiCad before each board's next fab order |
| `0rlink.part` | No board uses it since C-ESP-12 was split (2026-12-21). Delete it if it stays unused |
| `1n4001.part`, `socket_8.part` | Mouser numbers follow the series pattern: confirm them before ordering |
| `esp32_h2_zero.part` | Check the footprint against a real module before ordering, above all the antenna keepout depth (4.7 mm, inferred) |
| 8-pin Samtec footprints | Silkscreen fixed (2026-12-15), but both still reference the 6-pin STEP models |
| `tactile_button.part` | B3U-1000P is a surface-mount button on a 6 mm through-hole footprint (inferred from the Omron series; check the datasheet). No board uses this part now |
| `ftdi_6pin.part` | Mouser `768-FT232RL` is the FT232RL chip, not a 1×6 header |
| `blue_led.part` | LTL-4231 (tht) is a green 3 mm LED on a 5 mm, 3-pin footprint (distributor listings) |
| P-PGM-FT | Still uses the AP2115; move to the reference regulator in the spec |
| Legacy symbols | Many schematics embed `sprocklets:` symbols no longer in the library (`R_0805_10K_125mW`, `AP2115`, `usb_c_tht`, …): ERC `lib_symbol_issues` / `lib_symbol_mismatch`. |
