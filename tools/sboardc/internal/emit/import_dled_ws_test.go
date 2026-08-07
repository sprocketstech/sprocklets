package emit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportDLEDWS(t *testing.T) {
	repo := findRepo(t)
	src := filepath.Join(repo, "..", "old", "sprocklets", "circuits", "drivers", "D-LED-WS", "D-LED-WS.kicad_sch")
	if _, err := os.Stat(src); err != nil {
		t.Skip("legacy D-LED-WS schematic not available")
	}
	out := filepath.Join(t.TempDir(), "G-LED-WS.kicad_sch")
	if err := ImportDLEDWS(src, out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, want := range []string{
		`"cog_in"`,
		`"cog_out"`,
		`"terminal_5"`,
		`"lv1t34"`,
		`"attiny85"`,
		`(property "Reference" "J3"`,
		`(property "Reference" "J1"`,
		`(property "Reference" "J2"`,
		`G-LED-WS (smt_0805)`,
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in imported schematic", want)
		}
	}
}
