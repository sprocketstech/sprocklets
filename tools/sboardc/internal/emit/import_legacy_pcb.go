package emit

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// LegacyBoardSpec maps a new board name to its legacy KiCad sources.
type LegacyBoardSpec struct {
	BoardName  string
	LegacyDir  string // e.g. circuits/power/P-USB-CP under old repo
	LegacyName string // basename of legacy project (often same as legacy folder)
}

// LegacyBoardCatalog lists boards migrated from old/sprocklets/circuits.
var LegacyBoardCatalog = []LegacyBoardSpec{
	{BoardName: "P-USB-CP", LegacyDir: "circuits/power/P-USB-CP", LegacyName: "P-USB-CP"},
	{BoardName: "P-PGM-FT", LegacyDir: "circuits/power/P-PGM-FT", LegacyName: "P-PGM-FT"},
	{BoardName: "C-ESP-12", LegacyDir: "circuits/controllers/C-ESP-12", LegacyName: "C-ESP-12"},
	{BoardName: "G-TCL-KT", LegacyDir: "circuits/sensors/S-TCL-KT", LegacyName: "S-TCL-KT"},
	{BoardName: "S-SPC-01", LegacyDir: "circuits/structure/S-SPC-01", LegacyName: "S-SPC-01"},
	{BoardName: "S-CRN-01", LegacyDir: "circuits/structure/S-CRN-01", LegacyName: "S-CRN-01"},
	{BoardName: "S-CRN-02", LegacyDir: "circuits/structure/S-CRN-02", LegacyName: "S-CRN-02"},
	{BoardName: "S-TRM-01", LegacyDir: "circuits/structure/S-TRM-01", LegacyName: "S-TRM-01"},
	{BoardName: "S-TRM-02", LegacyDir: "circuits/structure/S-TRM-02", LegacyName: "S-TRM-02"},
}

// FindLegacySpec returns the catalog entry for a board name.
func FindLegacySpec(boardName string) (LegacyBoardSpec, bool) {
	for _, spec := range LegacyBoardCatalog {
		if spec.BoardName == boardName {
			return spec, true
		}
	}
	return LegacyBoardSpec{}, false
}

// MigrateLegacyBoard imports schematic and PCB from legacy into the new board directory.
func MigrateLegacyBoard(legacyRoot, newBoardDir, boardName string) error {
	spec, ok := FindLegacySpec(boardName)
	if !ok {
		return fmt.Errorf("unknown board %q", boardName)
	}
	legacyBase := filepath.Join(legacyRoot, spec.LegacyDir, spec.LegacyName)
	schSrc := legacyBase + ".kicad_sch"
	pcbSrc := legacyBase + ".kicad_pcb"
	schDst := filepath.Join(newBoardDir, boardName+".kicad_sch")
	pcbDst := filepath.Join(newBoardDir, boardName+".kicad_pcb")

	if err := ImportBoard(boardName, schSrc, schDst); err != nil {
		return fmt.Errorf("schematic: %w", err)
	}
	if err := ImportLegacyPCB(boardName, pcbSrc, pcbDst); err != nil {
		return fmt.Errorf("pcb: %w", err)
	}
	return nil
}

func readLegacyPCB(src string) (string, error) {
	data, err := os.ReadFile(src)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func writeImportedPCB(dst, s string) error {
	if err := os.WriteFile(dst, []byte(s), 0o644); err != nil {
		return err
	}
	return upgradePCB(dst)
}

func upgradePCB(path string) error {
	if _, err := exec.LookPath("kicad-cli"); err != nil {
		return nil
	}
	cmd := exec.Command("kicad-cli", "pcb", "upgrade", path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("kicad-cli pcb upgrade %s: %v: %s", path, err, out)
	}
	return nil
}

func replaceSamtec6PCB(s string) string {
	s = strings.ReplaceAll(s, `sprocklets_components:9159_socket_6way`, `sprocklets:SAMTEC_SSW-106-02-G-S-RA`)
	s = strings.ReplaceAll(s, `sprocklets_components:9159_plug_6way`, `sprocklets:SAMTEC_TSW-106-16-G-S-RA`)
	s = strings.ReplaceAll(s, `sprocklets:9159_socket_6way`, `sprocklets:SAMTEC_SSW-106-02-G-S-RA`)
	s = strings.ReplaceAll(s, `sprocklets:9159_plug_6way`, `sprocklets:SAMTEC_TSW-106-16-G-S-RA`)
	return s
}

func replaceSamtec8PlugPCB(s string) string {
	s = strings.ReplaceAll(s, `sprocklets_components:9159_plug_6way`, `sprocklets:SAMTEC_TSW-108-16-G-S-RA`)
	s = strings.ReplaceAll(s, `sprocklets:9159_plug_6way`, `sprocklets:SAMTEC_TSW-108-16-G-S-RA`)
	return s
}

func replaceSamtec8SocketPCB(s string) string {
	s = strings.ReplaceAll(s, `sprocklets_components:9159_socket_6way`, `sprocklets:SAMTEC_SSW-108-02-G-S-RA`)
	s = strings.ReplaceAll(s, `sprocklets:9159_socket_6way`, `sprocklets:SAMTEC_SSW-108-02-G-S-RA`)
	return s
}

func replaceCommonPCB(s string) string {
	s = strings.ReplaceAll(s, `sprocklets_components:`, `sprocklets:`)
	s = strings.ReplaceAll(s, `+3V3`, `+3.3V`)
	return s
}

func renameRefPCB(s, oldRef, newRef string) string {
	s = strings.ReplaceAll(s, `(fp_text reference "`+oldRef+`"`, `(fp_text reference "`+newRef+`"`)
	return s
}

// ImportLegacyPCB transforms a legacy .kicad_pcb for a named board.
func ImportLegacyPCB(boardName, src, dst string) error {
	s, err := readLegacyPCB(src)
	if err != nil {
		return err
	}

	switch boardName {
	case "P-USB-CP":
		s = renameRefPCB(s, "P2", "J1")
		s = renameRefPCB(s, "P1", "J2")
		s = renameRefPCB(s, "F1", "FH1")
		s = replaceSamtec8PlugPCB(s)
		s = strings.ReplaceAll(s, `sprocklets:CUI_UJC-HP-3-SMT-TR`, `Connector_USB:USB_C_Receptacle_HRO_TYPE-C-31-M-12`)
		s = strings.ReplaceAll(s, `Fuse:Fuse_0805_2012Metric`, `Fuse:Fuseholder_Clip-5x20mm_Littelfuse_521_Lateral_P17.00x5.00mm_D1.30mm_Horizontal`)
		s = strings.ReplaceAll(s, `Resistor_SMD:R_0805_2012Metric`, `Resistor_THT:R_Axial_DIN0207_L6.3mm_D2.5mm_P7.62mm_Horizontal`)
		s = strings.ReplaceAll(s, `LED_SMD:LED_0805_2012Metric`, `LED_THT:LED_D5.0mm-3`)
	case "P-PGM-FT":
		s = renameRefPCB(s, "J1", "J2")
		s = renameRefPCB(s, "P1", "J1")
		s = replaceSamtec8PlugPCB(s)
	case "C-ESP-12":
		for i := 4; i >= 1; i-- {
			s = renameRefPCB(s, fmt.Sprintf("J%d", i), fmt.Sprintf("JP%d", i))
		}
		s = renameRefPCB(s, "P1", "J1")
		s = renameRefPCB(s, "P3", "J2")
		s = renameRefPCB(s, "S1", "SW1")
		s = renameRefPCB(s, "S2", "SW2")
		s = replaceSamtec6PCB(s)
		s = replaceSamtec8SocketPCB(s)
		s = strings.ReplaceAll(s, `sprocklets:ESP8266`, `RF_Module:WEMOS_D1_mini_light`)
		s = strings.ReplaceAll(s, `Resistor_SMD:R_0805_2012Metric`, `Resistor_THT:R_Axial_DIN0207_L6.3mm_D2.5mm_P7.62mm_Horizontal`)
		s = strings.ReplaceAll(s, `sprocklets:B3U_1000P`, `Button_Switch_THT:SW_PUSH_6mm_H5mm`)
	case "G-TCL-KT":
		s = renameRefPCB(s, "J1", "J3")
		s = renameRefPCB(s, "P1", "J1")
		s = renameRefPCB(s, "P2", "J2")
		s = replaceSamtec6PCB(s)
		s = strings.ReplaceAll(s, `Package_SO:SOIJ-8_5.3x5.3mm_P1.27mm`, `Package_DIP:DIP-8_W7.62mm_Socket`)
	case "S-SPC-01", "S-CRN-01", "S-CRN-02":
		s = renameRefPCB(s, "P1", "J1")
		s = renameRefPCB(s, "P2", "J2")
		s = replaceSamtec6PCB(s)
	case "S-TRM-01", "S-TRM-02":
		s = renameRefPCB(s, "P1", "J1")
		s = replaceSamtec6PCB(s)
	default:
		return fmt.Errorf("no PCB importer for board %q", boardName)
	}

	s = replaceCommonPCB(s)
	return writeImportedPCB(dst, s)
}
