package codegen_test

import (
	"os"
	"path/filepath"
	"testing"

	"sprockets.tech/sprocklets/sprkc/internal/codegen"
	"sprockets.tech/sprocklets/sprkc/internal/resolve"
)

func TestGenerateRegistersGolden(t *testing.T) {
	root := testdataRoot(t)
	sprk := filepath.Join(root, "dled5v", "D-LED-5V.sprk")
	tmpl := filepath.Join(root, "registers.tmpl")
	golden := filepath.Join(root, "golden", "registers.h")
	defs := filepath.Join(root, "definitions")

	prog, err := resolve.Program(sprk, resolve.Config{IncludePaths: []string{defs}})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if len(prog.Entities) != 1 {
		t.Fatalf("entities: got %d, want 1", len(prog.Entities))
	}
	if len(prog.Enums) != 3 {
		t.Fatalf("enums: got %d, want 3", len(prog.Enums))
	}

	got, err := codegen.Generate(prog, tmpl)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if resolve.NormalizeWS(string(got)) != resolve.NormalizeWS(string(want)) {
		t.Fatalf("output mismatch with golden/registers.h")
	}
}

func testdataRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := wd
	for {
		candidate := filepath.Join(dir, "testdata")
		if st, err := os.Stat(candidate); err == nil && st.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("testdata not found")
		}
		dir = parent
	}
}
