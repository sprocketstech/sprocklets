package emit

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ImportDLED5V copies a legacy D-LED-5V.kicad_sch to G-LED-5V.kicad_sch with
// cog_base designators and catalog-aligned fields (tht base variant).
func ImportDLED5V(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	s := string(data)

	// Designator renames: terminal J1→J3 before P1/P2 become J1/J2.
	s = strings.ReplaceAll(s, `(reference "J1")`, `(reference "J3")`)
	s = strings.ReplaceAll(s, `(property "Reference" "J1"`, `(property "Reference" "J3"`)
	s = strings.ReplaceAll(s, `(reference "P1")`, `(reference "J1")`)
	s = strings.ReplaceAll(s, `(property "Reference" "P1"`, `(property "Reference" "J1"`)
	s = strings.ReplaceAll(s, `(reference "P2")`, `(reference "J2")`)
	s = strings.ReplaceAll(s, `(property "Reference" "P2"`, `(property "Reference" "J2"`)

	s = strings.ReplaceAll(s, `(title "5V LED Driver")`, `(title "G-LED-5V (tht)")`)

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

	// Terminal block (was J1) → J3 / terminal_4.
	s = patchSymbolByUUID(s, "0000609cfef7", map[string]string{
		"lib_id":    "Connector_Generic:Conn_01x04",
		"Value":     "terminal_4",
		"Footprint": "sprocklets:1776275-4",
		"MFG":       "Phoenix",
		"MFG_PART":  "1776275-4",
		"MOUSER_PN": "571-1776275-4",
		"DESC":      "TERM BLOCK 4POS 3.5MM",
		"PKG":       "1776275-4",
	})

	// MCU → tht DIP socket.
	s = patchSymbolByUUID(s, "00005f1172db", map[string]string{
		"lib_id":    "MCU_Microchip_ATtiny:ATtiny85-20P",
		"Value":     "attiny85",
		"Footprint": "Package_DIP:DIP-8_W7.62mm_Socket",
		"MFG":       "Microchip",
		"MFG_PART":  "ATTINY85-20PU",
		"MOUSER_PN": "556-ATTINY85-20PU",
		"DESC":      "MCU 8-bit AVR 8K DIP-8",
		"PKG":       "DIP-8",
	})

	// Transistor → tht TO-92.
	s = patchSymbolByUUID(s, "00005f133f8a", map[string]string{
		"lib_id":    "Device:Q_NPN",
		"Value":     "2222a",
		"Footprint": "Package_TO_SOT_THT:TO-92_Inline",
		"MFG":       "Fairchild",
		"MFG_PART":  "PN2222A",
		"MOUSER_PN": "512-PN2222A",
		"DESC":      "NPN 2222A TO-92",
		"PKG":       "TO-92",
	})

	// Resistors → tht axial.
	s = patchSymbolByUUID(s, "0000609c4a67", map[string]string{
		"lib_id":    "Device:R",
		"Value":     "1k",
		"Footprint": "Resistor_THT:R_Axial_DIN0207_L6.3mm_D2.5mm_P7.62mm_Horizontal",
		"MFG":       "Yageo",
		"MFG_PART":  "CFR-25JB-52-1K",
		"MOUSER_PN": "603-CFR-25JB-52-1K",
		"DESC":      "RES 1K OHM 5% AXIAL",
		"PKG":       "axial",
	})

	s = patchSymbolByUUID(s, "0000609c2c49", map[string]string{
		"lib_id":    "Device:R",
		"Value":     "220",
		"Footprint": "Resistor_THT:R_Axial_DIN0207_L6.3mm_D2.5mm_P7.62mm_Horizontal",
		"MFG":       "Yageo",
		"MFG_PART":  "CFR-25JB-52-220R",
		"MOUSER_PN": "603-CFR-25JB-52-220R",
		"DESC":      "RES 220 OHM 5% AXIAL",
		"PKG":       "axial",
	})

	if err := os.WriteFile(dst, []byte(s), 0o644); err != nil {
		return err
	}
	return upgradeSchematic(dst)
}

func patchSymbolByUUID(src, uuid string, fields map[string]string) string {
	idx := indexUUID(src, uuid)
	if idx < 0 {
		return src
	}
	lineStart := findPlacedSymbolStart(src, idx)
	if lineStart < 0 {
		return src
	}
	open := lineStart
	for open < len(src) && src[open] != '(' {
		open++
	}
	if open >= len(src) {
		return src
	}
	end := findMatchingParen(src, open)
	if end < 0 {
		return src
	}
	block := src[lineStart:end]
	if sym, ok := fields["lib_id"]; ok {
		block = setLibID(block, sym)
	}
	for _, key := range []string{"Value", "Footprint", "MFG", "MFG_PART", "MOUSER_PN", "DESC", "PKG"} {
		if v, ok := fields[key]; ok {
			block = setProperty(block, key, v)
		}
	}
	return src[:lineStart] + block + src[end:]
}

func findPlacedSymbolStart(src string, before int) int {
	search := src[:before]
	// KiCad 6 legacy: "  (symbol (lib_id ..."
	if i := strings.LastIndex(search, "(symbol (lib_id"); i >= 0 {
		return i
	}
	// KiCad 8+: tab-indented symbol block with lib_id on next line.
	if i := strings.LastIndex(search, "\n\t(symbol"); i >= 0 {
		return i + 1
	}
	return -1
}

func indexUUID(src, shortID string) int {
	full := "00000000-0000-0000-0000-" + shortID
	for _, needle := range []string{
		`(uuid "` + full + `")`,
		`(uuid ` + full + `)`,
		`(uuid "` + shortID + `")`,
		`(uuid ` + shortID + `)`,
	} {
		if i := strings.Index(src, needle); i >= 0 {
			return i
		}
	}
	return -1
}

func upgradeSchematic(path string) error {
	if _, err := exec.LookPath("kicad-cli"); err != nil {
		return nil
	}
	cmd := exec.Command("kicad-cli", "sch", "upgrade", path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("kicad-cli sch upgrade %s: %v: %s", path, err, out)
	}
	return nil
}
