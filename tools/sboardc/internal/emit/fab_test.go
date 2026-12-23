package emit

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func repoRootForTest(t *testing.T) string {
	_, file, _, _ := runtime.Caller(0)
	// tools/sboardc/internal/emit/fab_test.go -> repo root
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", ".."))
}

func TestEmbeddedFabRulesMatchRepoCopy(t *testing.T) {
	repoCopy, err := os.ReadFile(filepath.Join(repoRootForTest(t), "tools", "sboardc", "fab.kicad_dru"))
	if err != nil {
		t.Fatal(err)
	}
	norm := func(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }
	if !bytes.Equal(norm(repoCopy), norm(fabDesignRules)) {
		t.Fatal("tools/sboardc/fab.kicad_dru and internal/emit/assets/fab.kicad_dru differ; copy the repo file over the asset")
	}
}

func TestWriteFabDesignRulesPrefersRepoCopy(t *testing.T) {
	repo := t.TempDir()
	src := filepath.Join(repo, "tools", "sboardc")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	const body = "(version 1)\n# from repo\n"
	if err := os.WriteFile(filepath.Join(src, "fab.kicad_dru"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := WriteFabDesignRules(dir, "G-LED-5V", repo); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "G-LED-5V.kicad_dru"))
	if string(got) != body {
		t.Fatalf("dru = %q", got)
	}
	// no repo copy -> embedded
	if err := WriteFabDesignRules(dir, "X", ""); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(filepath.Join(dir, "X.kicad_dru"))
	if !strings.Contains(string(got), "OSH Park") {
		t.Fatalf("embedded dru missing header: %q", got[:40])
	}
}

func classByName(t *testing.T, doc map[string]any, name string) map[string]any {
	for _, c := range doc["net_settings"].(map[string]any)["classes"].([]any) {
		if m := c.(map[string]any); m["name"] == name {
			return m
		}
	}
	t.Fatalf("no net class %q", name)
	return nil
}

func TestApplyFabProjectSettings(t *testing.T) {
	doc := map[string]any{}
	src := `{
	  "board": {"design_settings": {"rules": {"min_track_width": 0.25, "max_error": 0.005},
	                                "defaults": {"silk_text_thickness": 0.1, "silk_text_size_h": 1.0, "silk_text_size_v": 0.6}}},
	  "net_settings": {
	    "classes": [{"name": "Default", "track_width": 0.25, "via_diameter": 0.8, "via_drill": 0.4, "priority": -1},
	                {"name": "LED", "track_width": 0.8}],
	    "netclass_patterns": [{"netclass": "LED", "pattern": "/LED*"}, {"netclass": "Default", "pattern": "+5V"}]
	  }
	}`
	if err := json.Unmarshal([]byte(src), &doc); err != nil {
		t.Fatal(err)
	}
	ApplyFabProjectSettings(doc)
	ApplyFabProjectSettings(doc) // idempotent

	rules := doc["board"].(map[string]any)["design_settings"].(map[string]any)["rules"].(map[string]any)
	if rules["min_track_width"] != 0.1524 || rules["min_via_diameter"] != 0.6 || rules["max_error"] != 0.005 {
		t.Fatalf("rules = %v", rules)
	}
	defs := doc["board"].(map[string]any)["design_settings"].(map[string]any)["defaults"].(map[string]any)
	if defs["silk_text_thickness"] != 0.15 || defs["silk_text_size_v"] != 1.0 || defs["silk_text_size_h"] != 1.0 {
		t.Fatalf("defaults = %v", defs)
	}
	if d := classByName(t, doc, "Default"); d["track_width"] != 0.2 || d["via_diameter"] != 0.6 || d["via_drill"] != 0.3 {
		t.Fatalf("Default = %v", d)
	}
	if c := classByName(t, doc, "2A"); c["track_width"] != 1.34 {
		t.Fatalf("2A = %v", c)
	}
	if c := classByName(t, doc, "1A"); c["track_width"] != 0.51 {
		t.Fatalf("1A = %v", c)
	}
	if c := classByName(t, doc, "LED"); c["track_width"] != 0.8 {
		t.Fatal("user class LED should be kept")
	}
	pats := doc["net_settings"].(map[string]any)["netclass_patterns"].([]any)
	got := map[string]string{}
	for _, p := range pats {
		m := p.(map[string]any)
		if _, dup := got[m["pattern"].(string)]; dup {
			t.Fatalf("duplicate pattern %v", m["pattern"])
		}
		got[m["pattern"].(string)] = m["netclass"].(string)
	}
	want := map[string]string{"/LED*": "LED", "+5V": "2A", "+5VP": "2A", "GND": "2A", "+3V3": "1A", "+3.3V": "1A"}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("pattern %s -> %q, want %q (all: %v)", k, got[k], v, got)
		}
	}
}

func TestApplyFabToProjectKeepsCRLF(t *testing.T) {
	dir := t.TempDir()
	pro := filepath.Join(dir, "B.kicad_pro")
	if err := os.WriteFile(pro, []byte("{\r\n  \"meta\": {\"filename\": \"B.kicad_pro\"}\r\n}\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ApplyFabToProject(pro, ""); err != nil {
		t.Fatal(err)
	}
	out, _ := os.ReadFile(pro)
	if bytes.Count(out, []byte("\n")) != bytes.Count(out, []byte("\r\n")) {
		t.Fatal("line endings not preserved")
	}
	if _, err := os.Stat(filepath.Join(dir, "B.kicad_dru")); err != nil {
		t.Fatal("dru not written")
	}
}
