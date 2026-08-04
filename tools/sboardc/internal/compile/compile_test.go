package compile_test

import (
	"os"
	"path/filepath"
	"testing"

	"sprockets.tech/sprocklets/sboardc/internal/compile"
)

func TestCompileExample(t *testing.T) {
	repoRoot, err := findRepoRoot(t)
	if err != nil {
		t.Skip(err)
	}
	out := t.TempDir()
	board := filepath.Join(repoRoot, "boards", "cogs", "G-EXAMPLE", "G-EXAMPLE.sboard")
	if err := compile.Board(board, compile.Config{RepoRoot: repoRoot, OutDir: out}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "G_EXAMPLE.ato")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "ato.yaml")); err != nil {
		t.Fatal(err)
	}
}

func findRepoRoot(t *testing.T) (string, error) {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "components")); err == nil {
			if _, err2 := os.Stat(filepath.Join(dir, "boards")); err2 == nil {
				return dir, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", os.ErrNotExist
		}
		dir = parent
	}
}
