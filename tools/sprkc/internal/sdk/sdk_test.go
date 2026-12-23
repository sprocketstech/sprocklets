package sdk_test

import (
	"os"
	"path/filepath"
	"testing"

	"sprockets.tech/sprocklets/sprkc/internal/codegen"
	"sprockets.tech/sprocklets/sprkc/internal/resolve"
	"sprockets.tech/sprocklets/sprkc/internal/sdk"
)

func TestGenerateSDKHeaderGolden(t *testing.T) {
	root := repoRoot(t)
	sprk := filepath.Join(root, "boards", "cogs", "G-LED-5V", "firmware", "G-LED-5V.sprk")
	tmpl := filepath.Join(root, "firmware", "lib", "templates", "sdk.tmpl")
	golden := filepath.Join(root, "tools", "sprkc", "testdata", "golden", "G-LED-5V.h")
	defs := filepath.Join(root, "firmware", "lib", "definitions")

	prog, err := resolve.Program(sprk, resolve.Config{IncludePaths: []string{defs}})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if len(prog.LocalEnums) != 2 {
		t.Fatalf("local enums: got %d, want 2", len(prog.LocalEnums))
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
		t.Fatalf("output mismatch with golden/G-LED-5V.h")
	}
}

func TestGenerateAll(t *testing.T) {
	root := repoRoot(t)
	out := t.TempDir()
	if err := sdk.Generate(sdk.Config{RepoRoot: root, OutDir: out}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"switch.h", "G-LED-5V.h", "G-EXAMPLE.h"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Fatalf("missing %s: %v", name, err)
		}
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := wd
	for {
		if _, err := os.Stat(filepath.Join(dir, "tools", "sprkc")); err == nil {
			if _, err2 := os.Stat(filepath.Join(dir, "components")); err2 == nil {
				return dir
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repo root not found")
		}
		dir = parent
	}
}
