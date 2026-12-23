package emit

import (
	"fmt"
	"os"
	"path/filepath"
)

// WriteSymLibTable writes sym-lib-table next to a KiCad project directory.
func WriteSymLibTable(projectDir, repoRoot string) error {
	symPath, err := kiprojURI(projectDir, repoRoot, filepath.Join("components", "symbols", "sprocklets.kicad_sym"))
	if err != nil {
		return err
	}
	content := fmt.Sprintf(`(sym_lib_table
  (version 7)
  (lib (name "Device")(type KiCad)(uri "${KICAD10_SYMBOL_DIR}/Device.kicad_sym")(options "")(descr ""))
  (lib (name "Connector")(type KiCad)(uri "${KICAD10_SYMBOL_DIR}/Connector.kicad_sym")(options "")(descr ""))
  (lib (name "Connector_Generic")(type KiCad)(uri "${KICAD10_SYMBOL_DIR}/Connector_Generic.kicad_sym")(options "")(descr ""))
  (lib (name "Connector_USB")(type KiCad)(uri "${KICAD10_SYMBOL_DIR}/Connector_USB.kicad_sym")(options "")(descr ""))
  (lib (name "Driver_FET")(type KiCad)(uri "${KICAD10_SYMBOL_DIR}/Driver_FET.kicad_sym")(options "")(descr ""))
  (lib (name "Fuse")(type KiCad)(uri "${KICAD10_SYMBOL_DIR}/Fuse.kicad_sym")(options "")(descr ""))
  (lib (name "RF_Module")(type KiCad)(uri "${KICAD10_SYMBOL_DIR}/RF_Module.kicad_sym")(options "")(descr ""))
  (lib (name "Switch")(type KiCad)(uri "${KICAD10_SYMBOL_DIR}/Switch.kicad_sym")(options "")(descr ""))
  (lib (name "LED")(type KiCad)(uri "${KICAD10_SYMBOL_DIR}/LED.kicad_sym")(options "")(descr ""))
  (lib (name "MCU_Microchip_ATtiny")(type KiCad)(uri "${KICAD10_SYMBOL_DIR}/MCU_Microchip_ATtiny.kicad_sym")(options "")(descr ""))
  (lib (name "Regulator_Linear")(type KiCad)(uri "${KICAD10_SYMBOL_DIR}/Regulator_Linear.kicad_sym")(options "")(descr ""))
  (lib (name "Resistor_THT")(type KiCad)(uri "${KICAD10_SYMBOL_DIR}/Resistor_THT.kicad_sym")(options "")(descr ""))
  (lib (name "power")(type KiCad)(uri "${KICAD10_SYMBOL_DIR}/power.kicad_sym")(options "")(descr ""))
  (lib (name "sprocklets")(type KiCad)(uri "%s")(options "")(descr ""))
)
`, symPath)
	return os.WriteFile(filepath.Join(projectDir, "sym-lib-table"), []byte(content), 0o644)
}

// WriteFpLibTable writes fp-lib-table next to a KiCad project directory.
func WriteFpLibTable(projectDir, repoRoot string) error {
	fpPath, err := kiprojURI(projectDir, repoRoot, filepath.Join("components", "footprints", "sprocklets.pretty"))
	if err != nil {
		return err
	}
	content := fmt.Sprintf(`(fp_lib_table
  (version 7)
  (lib (name "Button_Switch_THT")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/Button_Switch_THT.pretty")(options "")(descr ""))
  (lib (name "Connector_USB")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/Connector_USB.pretty")(options "")(descr ""))
  (lib (name "Fuse")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/Fuse.pretty")(options "")(descr ""))
  (lib (name "LED_THT")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/LED_THT.pretty")(options "")(descr ""))
  (lib (name "MountingHole")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/MountingHole.pretty")(options "")(descr ""))
  (lib (name "RF_Module")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/RF_Module.pretty")(options "")(descr ""))
  (lib (name "Resistor_THT")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/Resistor_THT.pretty")(options "")(descr ""))
  (lib (name "Resistor_SMD")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/Resistor_SMD.pretty")(options "")(descr ""))
  (lib (name "Package_DIP")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/Package_DIP.pretty")(options "")(descr ""))
  (lib (name "Package_SO")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/Package_SO.pretty")(options "")(descr ""))
  (lib (name "Package_TO_SOT_THT")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/Package_TO_SOT_THT.pretty")(options "")(descr ""))
  (lib (name "Package_TO_SOT_SMD")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/Package_TO_SOT_SMD.pretty")(options "")(descr ""))
  (lib (name "LED_SMD")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/LED_SMD.pretty")(options "")(descr ""))
  (lib (name "Capacitor_SMD")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/Capacitor_SMD.pretty")(options "")(descr ""))
  (lib (name "Diode_THT")(type KiCad)(uri "${KICAD10_FOOTPRINT_DIR}/Diode_THT.pretty")(options "")(descr ""))
  (lib (name "sprocklets")(type KiCad)(uri "%s")(options "")(descr ""))
)
`, fpPath)
	return os.WriteFile(filepath.Join(projectDir, "fp-lib-table"), []byte(content), 0o644)
}

func kiprojURI(projectDir, repoRoot, relToRepo string) (string, error) {
	target := filepath.Join(repoRoot, relToRepo)
	rel, err := filepath.Rel(projectDir, target)
	if err != nil {
		return "", err
	}
	return "${KIPRJMOD}/" + filepath.ToSlash(rel), nil
}
