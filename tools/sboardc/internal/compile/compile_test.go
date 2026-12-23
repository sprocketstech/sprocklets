package compile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sprockets.tech/sprocklets/sboardc/internal/compile"
	"sprockets.tech/sprocklets/sboardc/internal/emit"
)

func TestBuildGLED5V(t *testing.T) {
	repoRoot, err := findRepoRoot(t)
	if err != nil {
		t.Skip(err)
	}
	out := t.TempDir()
	// The real board only builds tht; add an smt_0805 build here to cover variant output too.
	boardDir := filepath.Join(repoRoot, "boards", "cogs", "G-LED-5V")
	src, err := os.ReadFile(filepath.Join(boardDir, "G-LED-5V.sboard"))
	if err != nil {
		t.Fatal(err)
	}
	end := strings.LastIndex(string(src), "}")
	text := string(src[:end]) + "    build smt_0805 { variant smt_0805 omit J4 }\n}\n"
	srcDir := t.TempDir()
	board := filepath.Join(srcDir, "G-LED-5V.sboard")
	if err := os.WriteFile(board, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	sprk, err := os.ReadFile(filepath.Join(boardDir, "firmware", "G-LED-5V.sprk"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(srcDir, "firmware"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "firmware", "G-LED-5V.sprk"), sprk, 0o644); err != nil {
		t.Fatal(err)
	}
	baseSch := filepath.Join(repoRoot, "boards", "cogs", "G-LED-5V", "G-LED-5V.kicad_sch")
	if _, err := os.Stat(baseSch); err != nil {
		t.Skip("G-LED-5V.kicad_sch not present")
	}
	data, err := os.ReadFile(baseSch)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "G-LED-5V.kicad_sch"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := emit.WriteSymLibTable(out, repoRoot); err != nil {
		t.Fatal(err)
	}
	if err := emit.WriteFpLibTable(out, repoRoot); err != nil {
		t.Fatal(err)
	}
	binRoot := filepath.Join(t.TempDir(), "bin")
	if err := compile.Board(board, compile.Config{RepoRoot: repoRoot, BoardDir: out, BinRoot: binRoot}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"G-LED-5V.kicad_pro",
		"G-LED-5V.kicad_sch",
		"G-LED-5V.kicad_dru",
		"smt_0805/G-LED-5V-smt_0805.kicad_sch",
		"smt_0805/G-LED-5V-smt_0805.kicad_pro",
		"smt_0805/G-LED-5V-smt_0805.kicad_pcb",
		"smt_0805/G-LED-5V-smt_0805.kicad_dru",
		"smt_0805/sym-lib-table",
		"smt_0805/fp-lib-table",
		"../bin/G-LED-5V/G-LED-5V-tht.bom.xlsx",
		"../bin/G-LED-5V/G-LED-5V-0805.bom.xlsx",
	} {
		path := name
		if strings.HasPrefix(name, "../bin/") {
			path = filepath.Join(binRoot, strings.TrimPrefix(name, "../bin/"))
		} else {
			path = filepath.Join(out, name)
		}
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing %s: %v", name, err)
		}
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
