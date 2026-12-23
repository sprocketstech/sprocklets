package emit

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ImportDLEDWS copies a legacy D-LED-WS.kicad_sch to G-LED-WS.kicad_sch with
// cog_base designators and catalog-aligned fields (smt_0805 base variant).
func ImportDLEDWS(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	s := string(data)

	// Designator renames: strip terminal J1→J3 before P1/P2 become J1/J2.
	s = strings.ReplaceAll(s, `(reference "J1")`, `(reference "J3")`)
	s = strings.ReplaceAll(s, `(property "Reference" "J1"`, `(property "Reference" "J3"`)
	s = strings.ReplaceAll(s, `(reference "P1")`, `(reference "J1")`)
	s = strings.ReplaceAll(s, `(property "Reference" "P1"`, `(property "Reference" "J1"`)
	s = strings.ReplaceAll(s, `(reference "P2")`, `(reference "J2")`)
	s = strings.ReplaceAll(s, `(property "Reference" "P2"`, `(property "Reference" "J2"`)

	s = strings.ReplaceAll(s, `(title "WS 2812 Driver")`, `(title "G-LED-WS (smt_0805)")`)

	// Chain In (was P1) → cog_in / Samtec TSW (male).
	s = patchSymbolByUUID(s, "00005f10cb1b", map[string]string{
		"lib_id":    "sprocklets:TSW-106-16-G-S-RA",
		"Value":     "cog_in",
		"Footprint": "sprocklets:SAMTEC_TSW-106-16-G-S-RA",
		"MFG":       "Samtec",
		"MFG_PART":  "TSW-106-16-G-S-RA",
		"MOUSER_PN": "200-TSW-106-16-G-S-RA",
		"DESC":      "CONN SOCKET SMD 6POS 2.54MM",
		"PKG":       "TSW-106-16-G-S-RA",
	})

	// Chain Out (was P2) → cog_out / Samtec SSW (female).
	s = patchSymbolByUUID(s, "00005f10f48c", map[string]string{
		"lib_id":    "sprocklets:SSW-106-02-G-S-RA",
		"Value":     "cog_out",
		"Footprint": "sprocklets:SAMTEC_SSW-106-02-G-S-RA",
		"MFG":       "Samtec",
		"MFG_PART":  "SSW-106-02-G-S-RA",
		"MOUSER_PN": "200-SSW-106-02-G-S-RA",
		"DESC":      "CONN HEADER SMD 6POS 2.54MM",
		"PKG":       "SSW-106-02-G-S-RA",
	})

	// Strip terminal (was J1) → J3 / terminal_5.
	s = patchSymbolByUUID(s, "0000609b0155", map[string]string{
		"lib_id":    "sprocklets:1776275-5",
		"Value":     "terminal_5",
		"Footprint": "sprocklets:1776275-5",
		"MFG":       "Phoenix",
		"MFG_PART":  "1776275-5",
		"MOUSER_PN": "571-1776275-5",
		"DESC":      "TERM BLOCK 5POS 3.5MM",
		"PKG":       "1776275-5",
	})

	// MCU → SOIC-8 (catalog smt_0805).
	s = patchSymbolByUUID(s, "00005f1172db", map[string]string{
		"lib_id":    "MCU_Microchip_ATtiny:ATtiny85-20S",
		"Value":     "attiny85",
		"Footprint": "Package_SO:SOIC-8_3.9x4.9mm_P1.27mm",
		"MFG":       "Microchip",
		"MFG_PART":  "ATTINY85-20SU",
		"MOUSER_PN": "556-ATTINY85-20SU",
		"DESC":      "MCU 8-bit AVR 8K SOIC-8",
		"PKG":       "SOIC-8",
	})

	// Level shifter → lv1t34.
	s = patchSymbolByUUID(s, "a54d4316-458f-408f-b0b9-7183676667d4", map[string]string{
		"lib_id":    "sprocklets:74LV1T34",
		"Value":     "lv1t34",
		"Footprint": "sprocklets:SC-74A-5",
		"MFG":       "Nexperia",
		"MFG_PART":  "74LV1T34GV-Q100H",
		"MOUSER_PN": "771-74LV1T34GV-Q100H",
		"DESC":      "SINGLE SUPPLY TRANSLATING BUFFER 74LV SERIES",
		"PKG":       "SC-74A-5",
	})

	// Series resistor on WS2812 data line.
	s = patchSymbolByUUID(s, "0000609fc0f2", map[string]string{
		"lib_id":    "Device:R",
		"Value":     "220",
		"Footprint": "Resistor_SMD:R_0805_2012Metric",
		"MFG":       "Vishay",
		"MFG_PART":  "CRCW0805220RFKEA",
		"MOUSER_PN": "71-CRCW0805-220-E3",
		"DESC":      "RES 220 OHM 1% 0805",
		"PKG":       "0805",
	})

	if err := os.WriteFile(dst, []byte(s), 0o644); err != nil {
		return err
	}
	return upgradeSchematic(dst)
}

// ImportLegacySchematic picks the importer from the source filename.
func ImportLegacySchematic(src, dst string) error {
	base := strings.ToUpper(strings.TrimSuffix(filepath.Base(src), ".kicad_sch"))
	switch {
	case strings.Contains(base, "D-LED-5V"):
		return ImportDLED5V(src, dst)
	case strings.Contains(base, "D-LED-WS"):
		return ImportDLEDWS(src, dst)
	default:
		return fmt.Errorf("no importer for %s (use: sboardc import --board <name> <legacy.kicad_sch>)", base)
	}
}

// ImportBoard imports a legacy schematic into a named new board directory.
func ImportBoard(boardName, legacySrc, dst string) error {
	return ImportBoardByName(legacySrc, dst, boardName)
}
