package codegen_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sprockets.tech/sprocklets/sprkc/internal/codegen"
	"sprockets.tech/sprocklets/sprkc/internal/resolve"
)

func generateWithRegister(t *testing.T, option, tmpl string) (string, error) {
	t.Helper()
	src := `<<sprocklet>>
entity DTEST (device_id = 0x0001, device_version = 0x0001)
{
    first: uint16 (friendly="first");
    second: uint8 (` + option + `friendly="second");
    third: uint8 (friendly="third");
}
`
	path := filepath.Join(t.TempDir(), "G-TEST.sprk")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	prog, err := resolve.Program(path, resolve.Config{})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(testdataRoot(t))))
	out, err := codegen.Generate(prog, filepath.Join(root, "firmware", "lib", "templates", tmpl))
	return string(out), err
}

func TestRegisterOptionReservesGap(t *testing.T) {
	want := map[string][]string{
		"registers.tmpl": {"DTEST_FIRST_REGISTER = 5;", "DTEST_SECOND_REGISTER = 20;", "DTEST_THIRD_REGISTER = 21;", "DTEST_REGISTER_SIZE = 22;"},
		"sdk.tmpl":       {"DTEST_FIRST_REGISTER 5", "DTEST_SECOND_REGISTER 20", "DTEST_THIRD_REGISTER 21"},
		"json.tmpl":      {`"number": 5`, `"number": 20`, `"number": 21`},
	}
	for tmpl, lines := range want {
		got, err := generateWithRegister(t, "register = 20, ", tmpl)
		if err != nil {
			t.Fatalf("%s: %v", tmpl, err)
		}
		for _, line := range lines {
			if !strings.Contains(got, line) {
				t.Errorf("%s: missing %q in\n%s", tmpl, line, got)
			}
		}
	}
}

func TestRegisterOptionRejectsOverlap(t *testing.T) {
	if _, err := generateWithRegister(t, "register = 6, ", "registers.tmpl"); err == nil {
		t.Fatal("register 6 overlaps the uint16 at 5-6; want an error")
	}
}
