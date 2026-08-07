package emit

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"sprockets.tech/sprocklets/sboardc/internal/resolve"
)

func TestPatchSchematicSMT0805(t *testing.T) {
	repo := findRepo(t)
	cat, err := resolve.LoadCatalog(filepath.Join(repo, "components"), filepath.Join(repo, "lib"))
	if err != nil {
		t.Fatal(err)
	}
	prog, err := resolve.ResolveBoard(filepath.Join(repo, "boards/cogs/G-LED-5V/G-LED-5V.sboard"), cat)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(repo, "boards/cogs/G-LED-5V/G-LED-5V.kicad_sch")
	out := filepath.Join(t.TempDir(), "G-LED-5V-smt_0805.kicad_sch")
	if err := PatchSchematic(base, prog, "smt_0805", "smt_0805", out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if !strings.Contains(s, `Resistor_SMD:R_0805_2012Metric`) {
		if !strings.Contains(s, `Resistor_THT:R_Axial`) {
			t.Fatal("expected THT or SMT footprint for R1")
		}
		t.Fatalf("R1 footprint not patched to SMT 0805")
	}
	if strings.Contains(s, "(lib_symbols") {
		if !strings.Contains(s, `symbol "MCU_Microchip_ATtiny:ATtiny85-20S"`) {
			t.Fatal("SMT schematic should embed ATtiny85-20S in lib_symbols")
		}
	} else {
		t.Fatal("SMT schematic should keep embedded lib_symbols")
	}
	if !strings.Contains(s, `lib_id "MCU_Microchip_ATtiny:ATtiny85-20S"`) {
		t.Fatal("U1 lib_id should be ATtiny85-20S for smt_0805")
	}
	if !strings.Contains(s, `"Footprint" "Package_SO:SOIC-8_3.9x4.9mm_P1.27mm"`) {
		t.Fatal("U1 footprint should be SOIC-8 for smt_0805")
	}
	tht, err := os.ReadFile(base)
	if err != nil {
		t.Fatal(err)
	}
	thtUUID := ""
	if m := regexp.MustCompile(`(?m)^\t\(uuid "([^"]+)"\)`).FindStringSubmatch(string(tht)); len(m) >= 2 {
		thtUUID = m[1]
	}
	if m := regexp.MustCompile(`(?m)^\t\(uuid "([^"]+)"\)`).FindStringSubmatch(s); len(m) >= 2 && m[1] == thtUUID {
		t.Fatalf("smt schematic should have unique root uuid, got same as tht: %s", thtUUID)
	}
}

func TestSyncTHTBOMOnly(t *testing.T) {
	repo := findRepo(t)
	cat, err := resolve.LoadCatalog(filepath.Join(repo, "components"), filepath.Join(repo, "lib"))
	if err != nil {
		t.Fatal(err)
	}
	prog, err := resolve.ResolveBoard(filepath.Join(repo, "boards/cogs/G-LED-5V/G-LED-5V.sboard"), cat)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(repo, "boards/cogs/G-LED-5V/G-LED-5V.kicad_sch")
	before, err := os.ReadFile(base)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "bom.kicad_sch")
	if err := os.WriteFile(out, before, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SyncTHTBOM(out, prog, "tht"); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	s := string(after)
	if !strings.Contains(s, `"Footprint" "Resistor_THT:R_Axial_DIN0207`) {
		t.Fatal("tht footprint should be unchanged on placed resistors")
	}
}

func findRepo(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "components")); err == nil {
			if _, err2 := os.Stat(filepath.Join(dir, "tools", "sboardc")); err2 == nil {
				return dir
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repo root not found")
		}
		dir = parent
	}
}
