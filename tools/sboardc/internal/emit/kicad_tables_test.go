package emit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKiprojURIFromVariantSubfolder(t *testing.T) {
	repo := t.TempDir()
	boardDir := filepath.Join(repo, "boards", "cogs", "G-LED-5V")
	variantDir := filepath.Join(boardDir, "smt_0402")
	for _, d := range []string{
		filepath.Join(repo, "components", "symbols"),
		filepath.Join(repo, "components", "footprints", "sprocklets.pretty"),
		variantDir,
	} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, "components", "symbols", "sprocklets.kicad_sym"), []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}
	uri, err := kiprojURI(variantDir, repo, filepath.Join("components", "symbols", "sprocklets.kicad_sym"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(uri, "${KIPRJMOD}/../../../../components/symbols/sprocklets.kicad_sym") {
		t.Fatalf("unexpected sym uri: %s", uri)
	}
}

func TestVariantProjectDir(t *testing.T) {
	board := "/tmp/G-LED-5V"
	if VariantProjectDir(board, "tht") != board {
		t.Fatal("tht should stay in board root")
	}
	if got := VariantProjectDir(board, "smt_0402"); got != filepath.Join(board, "smt_0402") {
		t.Fatalf("smt dir = %q", got)
	}
}
