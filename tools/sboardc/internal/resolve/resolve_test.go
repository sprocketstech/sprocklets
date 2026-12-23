package resolve_test

import (
	"path/filepath"
	"testing"

	"sprockets.tech/sprocklets/sboardc/internal/resolve"
)

func TestMergeGLED5V(t *testing.T) {
	repo := repoRoot(t)
	cat, err := resolve.LoadCatalog(
		filepath.Join(repo, "components"),
		filepath.Join(repo, "lib"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if frag := cat.Fragments["cog_base"]; frag == nil {
		t.Fatal("missing cog_base fragment")
	} else {
		t.Logf("cog_base nets: %d", len(frag.Nets))
		for _, n := range frag.Nets {
			t.Logf("  %q", n.Name)
		}
	}
	boardPath := filepath.Join(repo, "boards", "cogs", "G-LED-5V", "G-LED-5V.sboard")
	prog, err := resolve.ResolveBoard(boardPath, cat)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("nets: %d components: %d wires: %d", len(prog.Board.Nets), len(prog.Board.Components), len(prog.Board.Connect))
	for _, n := range prog.Board.Nets {
		t.Logf("net %q", n.Name)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..", "..", "..")
}
