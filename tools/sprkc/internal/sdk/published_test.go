package sdk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUnpublished(t *testing.T) {
	root := t.TempDir()
	for name, builds := range map[string]string{
		"G-BOTH": "build tht { variant tht }\n build smt_0402 { variant smt_0402 omit J1 unpublished }",
		"G-SMD":  "build tht { variant smt_0402 unpublished }",
		"G-THT":  "build tht { variant tht } // not unpublished",
	} {
		dir := filepath.Join(root, "boards", "cogs", name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".sboard"), []byte("board "+name+" {\n "+builds+"\n}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Unpublished(root)
	if err != nil || len(got) != 1 || !got["G-SMD"] {
		t.Fatalf("got %v, %v", got, err)
	}
}
