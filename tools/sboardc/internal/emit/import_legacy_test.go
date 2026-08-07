package emit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportDLED5VDesignators(t *testing.T) {
	repo := findRepo(t)
	src := filepath.Join(repo, "..", "old", "sprocklets", "circuits", "drivers", "D-LED-5V", "D-LED-5V.kicad_sch")
	if _, err := os.Stat(src); err != nil {
		t.Skip("legacy D-LED-5V schematic not available")
	}
	out := filepath.Join(t.TempDir(), "G-LED-5V.kicad_sch")
	if err := ImportDLED5V(src, out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, want := range []string{
		`"Reference" "J1"`,
		`"Reference" "J2"`,
		`"Reference" "J3"`,
		`"Value" "cog_in"`,
		`"Value" "cog_out"`,
		`"Value" "terminal_4"`,
		`"Value" "attiny85"`,
		`"Value" "2222a"`,
		`lib_id "sprocklets:SSW-106-02-G-S-RA"`,
		`lib_id "MCU_Microchip_ATtiny:ATtiny85-20P"`,
		`Resistor_THT:R_Axial_DIN0207`,
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in imported schematic", want)
		}
	}
	for _, bad := range []string{
		`"Reference" "P1"`,
		`"Reference" "P2"`,
	} {
		if strings.Contains(s, bad) {
			t.Fatalf("legacy ref still present: %q", bad)
		}
	}
}
