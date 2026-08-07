package emit

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func readLegacySch(src string) (string, error) {
	data, err := os.ReadFile(src)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func writeImportedSch(dst, s string) error {
	if err := os.WriteFile(dst, []byte(s), 0o644); err != nil {
		return err
	}
	return upgradeSchematic(dst)
}

func replaceSamtec6(s string) string {
	s = strings.ReplaceAll(s, `sprocklets_components:9159_socket_6way`, `sprocklets:SAMTEC_SSW-106-02-G-S-RA`)
	s = strings.ReplaceAll(s, `sprocklets_components:9159_plug_6way`, `sprocklets:SAMTEC_TSW-106-16-G-S-RA`)
	s = strings.ReplaceAll(s, `20-9159-Socket-6`, `SSW-106-02-G-S-RA`)
	s = strings.ReplaceAll(s, `10-9159-Plug-6`, `TSW-106-16-G-S-RA`)
	s = strings.ReplaceAll(s, `sprocklets:20-9159-Socket-6`, `sprocklets:SSW-106-02-G-S-RA`)
	s = strings.ReplaceAll(s, `sprocklets:10-9159-Plug-6`, `sprocklets:TSW-106-16-G-S-RA`)
	return s
}

func replaceSamtec8Plug(s string) string {
	s = strings.ReplaceAll(s, `sprocklets_components:9159_plug_6way`, `sprocklets:SAMTEC_TSW-108-16-G-S-RA`)
	s = strings.ReplaceAll(s, `10-9159-Plug-6`, `TSW-108-16-G-S-RA`)
	s = strings.ReplaceAll(s, `sprocklets:10-9159-Plug-6`, `sprocklets:TSW-108-16-G-S-RA`)
	return s
}

func renameRef(s, oldRef, newRef string) string {
	s = strings.ReplaceAll(s, `(reference "`+oldRef+`")`, `(reference "`+newRef+`")`)
	s = strings.ReplaceAll(s, `(property "Reference" "`+oldRef+`"`, `(property "Reference" "`+newRef+`"`)
	return s
}

// ImportPUSBCP migrates legacy P-USB-CP to the new DSL board.
func ImportPUSBCP(src, dst string) error {
	s, err := readLegacySch(src)
	if err != nil {
		return err
	}
	s = renameRef(s, "P2", "J1")
	s = renameRef(s, "P1", "J2")
	s = renameRef(s, "F1", "FH1")
	s = strings.ReplaceAll(s, `(title "FTDI Programmer")`, `(title "P-USB-CP (tht)")`)
	s = replaceSamtec8Plug(s)
	s = strings.ReplaceAll(s, `sprocklets_components:CUI_UJC-HP-3-SMT-TR`, `Connector_USB:USB_C_Receptacle_HRO_TYPE-C-31-M-12`)
	s = strings.ReplaceAll(s, `UJC-HP-3-SMT-TR`, `usb_c_tht`)
	s = strings.ReplaceAll(s, `Fuse:Fuse_0805_2012Metric`, `Fuse:Fuseholder_Clip-5x20mm_Littelfuse_521_Lateral_P17.00x5.00mm_D1.30mm_Horizontal`)
	s = strings.ReplaceAll(s, `PTSLR08056V150`, `fuseholder_5x20`)
	s = strings.ReplaceAll(s, `Resistor_SMD:R_0805_2012Metric`, `Resistor_THT:R_Axial_DIN0207_L6.3mm_D2.5mm_P7.62mm_Horizontal`)
	s = strings.ReplaceAll(s, `LED_SMD:LED_0805_2012Metric`, `LED_THT:LED_D5.0mm-3`)
	s = strings.ReplaceAll(s, `sprocklets_components:AP2115`, `sprocklets:AP2115`)
	s = strings.ReplaceAll(s, `(value "AP2115")`, `(value "ap2115")`)
	s = strings.ReplaceAll(s, `sprocklets_components:sprocklets_logo_small`, `sprocklets:sprocklets_logo_small`)
	return writeImportedSch(dst, s)
}

// ImportPPGMFT migrates legacy P-PGM-FT to the new DSL board.
func ImportPPGMFT(src, dst string) error {
	s, err := readLegacySch(src)
	if err != nil {
		return err
	}
	// FTDI header J1 must become J2 before P1 becomes J1.
	s = renameRef(s, "J1", "J2")
	s = renameRef(s, "P1", "J1")
	s = strings.ReplaceAll(s, `(title "FTDI Programmer")`, `(title "P-PGM-FT (tht)")`)
	s = replaceSamtec8Plug(s)
	s = strings.ReplaceAll(s, `(value "Conn_01x06_Male")`, `(value "ftdi_6pin")`)
	s = strings.ReplaceAll(s, `sprocklets_components:AP2115`, `sprocklets:AP2115`)
	s = strings.ReplaceAll(s, `(value "AP2115")`, `(value "ap2115")`)
	s = strings.ReplaceAll(s, `sprocklets_components:sprocklets_logo_small`, `sprocklets:sprocklets_logo_small`)
	return writeImportedSch(dst, s)
}

// ImportCESP12 migrates legacy C-ESP-12 to Wemos D1 Mini controller.
func ImportCESP12(src, dst string) error {
	s, err := readLegacySch(src)
	if err != nil {
		return err
	}
	for i := 4; i >= 1; i-- {
		s = renameRef(s, fmt.Sprintf("J%d", i), fmt.Sprintf("JP%d", i))
	}
	s = renameRef(s, "P1", "J1")
	s = renameRef(s, "P3", "J2")
	s = renameRef(s, "S1", "SW1")
	s = renameRef(s, "S2", "SW2")
	s = strings.ReplaceAll(s, `(title "ESP8266 Controller")`, `(title "C-ESP-12 (tht)")`)
	s = replaceSamtec6(s)
	s = strings.ReplaceAll(s, `sprocklets_components:9159_socket_6way`, `sprocklets:SAMTEC_SSW-108-02-G-S-RA`)
	s = strings.ReplaceAll(s, `20-9159-Socket-6`, `SSW-108-02-G-S-RA`)
	s = strings.ReplaceAll(s, `sprocklets:20-9159-Socket-6`, `sprocklets:SSW-108-02-G-S-RA`)
	s = strings.ReplaceAll(s, `(value "20-9159-Socket-6")`, `(value "pwr_in_8")`)
	s = strings.ReplaceAll(s, `(value "10-9159-Plug-6")`, `(value "cog_out")`)
	s = strings.ReplaceAll(s, `sprocklets_components:ESP8266`, `RF_Module:WEMOS_D1_mini_light`)
	s = strings.ReplaceAll(s, `(value "ESP-12F")`, `(value "wemos_d1_mini")`)
	s = strings.ReplaceAll(s, `Resistor_SMD:R_0805_2012Metric`, `Resistor_THT:R_Axial_DIN0207_L6.3mm_D2.5mm_P7.62mm_Horizontal`)
	s = strings.ReplaceAll(s, `sprocklets_components:B3U_1000P`, `Button_Switch_THT:SW_PUSH_6mm_H5mm`)
	s = strings.ReplaceAll(s, `(value "B3U-1000P")`, `(value "tactile_button")`)
	s = strings.ReplaceAll(s, `sprocklets_components:sprocklets_logo_small`, `sprocklets:sprocklets_logo_small`)
	return writeImportedSch(dst, s)
}

// ImportSTCLKT migrates legacy S-TCL-KT to G-TCL-KT cog.
func ImportSTCLKT(src, dst string) error {
	s, err := readLegacySch(src)
	if err != nil {
		return err
	}
	s = renameRef(s, "J1", "J3")
	s = renameRef(s, "P1", "J1")
	s = renameRef(s, "P2", "J2")
	s = strings.ReplaceAll(s, `(title "Thermocouple Thermometer")`, `(title "G-TCL-KT (tht)")`)
	s = replaceSamtec6(s)
	s = strings.ReplaceAll(s, `sprocklets_components:1776275-2`, `sprocklets:1776275-2`)
	s = strings.ReplaceAll(s, `(value "1776275-2")`, `(value "terminal_2")`)
	s = strings.ReplaceAll(s, `Package_SO:SOIJ-8_5.3x5.3mm_P1.27mm`, `Package_DIP:DIP-8_W7.62mm_Socket`)
	s = strings.ReplaceAll(s, `(value "ATtiny85-20SU")`, `(value "attiny85")`)
	s = strings.ReplaceAll(s, `sprocklets_components:sprocklets_logo_small`, `sprocklets:sprocklets_logo_small`)
	return writeImportedSch(dst, s)
}

// ImportStructurePassthrough migrates S-SPC-01 / S-CRN-* structure boards.
func ImportStructurePassthrough(src, dst, title string) error {
	s, err := readLegacySch(src)
	if err != nil {
		return err
	}
	s = renameRef(s, "P1", "J1")
	s = renameRef(s, "P2", "J2")
	if title != "" {
		s = strings.ReplaceAll(s, `(title "Chain Spacer")`, `(title "`+title+`")`)
		s = strings.ReplaceAll(s, `(title "Chain Corner")`, `(title "`+title+`")`)
	}
	s = replaceSamtec6(s)
	s = strings.ReplaceAll(s, `sprocklets_components:sprocklets_logo_small`, `sprocklets:sprocklets_logo_small`)
	return writeImportedSch(dst, s)
}

// ImportStructureTerminator migrates S-TRM-* terminator boards.
func ImportStructureTerminator(src, dst, title string) error {
	s, err := readLegacySch(src)
	if err != nil {
		return err
	}
	s = renameRef(s, "P1", "J1")
	if title != "" {
		s = strings.ReplaceAll(s, `(title "Chain Terminator")`, `(title "`+title+`")`)
	}
	s = replaceSamtec6(s)
	s = strings.ReplaceAll(s, `sprocklets_components:sprocklets_logo_small`, `sprocklets:sprocklets_logo_small`)
	return writeImportedSch(dst, s)
}

// ImportBoardByName routes legacy schematic import by new board name.
func ImportBoardByName(legacySrc, dst, boardName string) error {
	legacyBase := strings.ToUpper(strings.TrimSuffix(filepath.Base(legacySrc), ".kicad_sch"))
	switch boardName {
	case "P-USB-CP":
		if strings.Contains(legacyBase, "P-USB-CP") {
			return ImportPUSBCP(legacySrc, dst)
		}
	case "P-PGM-FT":
		if strings.Contains(legacyBase, "P-PGM-FT") {
			return ImportPPGMFT(legacySrc, dst)
		}
	case "C-ESP-12":
		if strings.Contains(legacyBase, "C-ESP-12") {
			return ImportCESP12(legacySrc, dst)
		}
	case "G-TCL-KT":
		if strings.Contains(legacyBase, "S-TCL-KT") {
			return ImportSTCLKT(legacySrc, dst)
		}
	case "S-SPC-01":
		if strings.Contains(legacyBase, "S-SPC-01") {
			return ImportStructurePassthrough(legacySrc, dst, "S-SPC-01 (tht)")
		}
	case "S-CRN-01":
		if strings.Contains(legacyBase, "S-CRN-01") {
			return ImportStructurePassthrough(legacySrc, dst, "S-CRN-01 (tht)")
		}
	case "S-CRN-02":
		if strings.Contains(legacyBase, "S-CRN-02") {
			return ImportStructurePassthrough(legacySrc, dst, "S-CRN-02 (tht)")
		}
	case "S-TRM-01":
		if strings.Contains(legacyBase, "S-TRM-01") {
			return ImportStructureTerminator(legacySrc, dst, "S-TRM-01 (tht)")
		}
	case "S-TRM-02":
		if strings.Contains(legacyBase, "S-TRM-02") {
			return ImportStructureTerminator(legacySrc, dst, "S-TRM-02 (tht)")
		}
	}
	return fmt.Errorf("no importer for board %q from %s", boardName, legacyBase)
}
