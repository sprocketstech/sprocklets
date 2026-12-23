package parser_test

import (
	"os"
	"path/filepath"
	"testing"

	"sprockets.tech/sprocklets/sprkc/internal/resolve"
)

func TestParseDLED5V(t *testing.T) {
	root := testdataRoot(t)
	sprk := filepath.Join(root, "dled5v", "D-LED-5V.sprk")
	defs := filepath.Join(root, "definitions")

	prog, err := resolve.Program(sprk, resolve.Config{IncludePaths: []string{defs}})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got, want := len(prog.Entities), 1; got != want {
		t.Fatalf("entities: got %d, want %d", got, want)
	}
	ent := prog.Entities[0]
	if ent.Name != "DLED5V" {
		t.Fatalf("entity name: got %q", ent.Name)
	}
	if got, want := len(ent.Properties), 9; got != want {
		t.Fatalf("properties: got %d, want %d", got, want)
	}
	if got, want := len(prog.Enums), 3; got != want {
		t.Fatalf("enums: got %d, want %d", got, want)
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
