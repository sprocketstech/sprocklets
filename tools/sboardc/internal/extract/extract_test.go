package extract

import (
	"os"
	"path/filepath"
	"testing"
)

// A build rewrites the .sboard, so what is written by hand in its build blocks must survive.
func TestMergePreservedKeepsBuildLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "C-X.sboard")
	want := []string{"    build tht { variant tht }", "    build smt_0402 { variant smt_0402 omit J1 J2 unpublished }"}
	if err := os.WriteFile(path, []byte("board C-X {\n"+want[0]+"\n"+want[1]+"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var opts Options
	MergePreserved(path, &opts)
	if len(opts.BuildLines) != 2 || opts.BuildLines[0] != want[0] || opts.BuildLines[1] != want[1] {
		t.Fatalf("got %q", opts.BuildLines)
	}
}
