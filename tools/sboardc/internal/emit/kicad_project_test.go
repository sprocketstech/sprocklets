package emit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVariantProjectBase(t *testing.T) {
	if got := VariantProjectBase("G-LED-5V", "tht"); got != "G-LED-5V" {
		t.Fatalf("tht base = %q", got)
	}
	if got := VariantProjectBase("G-LED-5V", "smt_0805"); got != "G-LED-5V-smt_0805" {
		t.Fatalf("smt base = %q", got)
	}
}

func TestWriteVariantKiCadProjectLinksSchematic(t *testing.T) {
	dir := t.TempDir()
	template := `{
  "meta": {"filename": "G-LED-5V.kicad_pro", "version": 3},
  "schematic": {"net_format_name": "Pcbnew", "top_level_sheets": []},
  "sheets": []
}`
	if err := os.WriteFile(filepath.Join(dir, "G-LED-5V.kicad_pro"), []byte(template), 0o644); err != nil {
		t.Fatal(err)
	}
	uuid := "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	if err := WriteVariantKiCadProject(dir, dir, "G-LED-5V", "smt_0805", "G-LED-5V-smt_0805.kicad_sch", uuid); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "G-LED-5V-smt_0805.kicad_pro"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	meta := doc["meta"].(map[string]any)
	if meta["filename"] != "G-LED-5V-smt_0805.kicad_pro" {
		t.Fatalf("meta.filename = %v", meta["filename"])
	}
	sheets := doc["schematic"].(map[string]any)["top_level_sheets"].([]any)
	top := sheets[0].(map[string]any)
	if top["filename"] != "G-LED-5V-smt_0805.kicad_sch" {
		t.Fatalf("sch filename = %v", top["filename"])
	}
	if top["uuid"] != uuid {
		t.Fatalf("uuid = %v", top["uuid"])
	}
	base := VariantProjectBase("G-LED-5V", "smt_0805")
	for _, ext := range []string{".kicad_pro", ".kicad_sch", ".kicad_pcb"} {
		if !strings.HasPrefix(base+ext, "G-LED-5V-smt_0805") {
			t.Fatalf("basename mismatch for %s", ext)
		}
	}
}
