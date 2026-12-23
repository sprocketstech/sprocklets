package codegen_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sprockets.tech/sprocklets/sprkc/internal/codegen"
	"sprockets.tech/sprocklets/sprkc/internal/resolve"
)

// An int16 takes two registers and is marked as signed for the hosts.
func TestInt16(t *testing.T) {
	sprk := filepath.Join(t.TempDir(), "G-X.sprk")
	src := `<<sprocklet>>
entity GX (device_id = 0x0001, device_version = 0x0001)
{
    temperature: int16 = 0 (friendly="temperature", description="t");
    after: uint8 = 0 (friendly="after", description="a");
}
`
	if err := os.WriteFile(sprk, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	prog, err := resolve.Program(sprk, resolve.Config{})
	if err != nil {
		t.Fatal(err)
	}
	templates := filepath.Join("..", "..", "..", "..", "firmware", "lib", "templates")
	for tmpl, wants := range map[string][]string{
		"registers.tmpl": {"GX_AFTER_REGISTER = 7;", "int16_t temperature()", "setRegister<int16_t>"},
		"json.tmpl":      {`"signed": true`, `"number": 7`},
		"sdk.tmpl":       {"GX_AFTER_REGISTER 7", "(int16)"},
	} {
		got, err := codegen.Generate(prog, filepath.Join(templates, tmpl))
		if err != nil {
			t.Fatalf("%s: %v", tmpl, err)
		}
		for _, want := range wants {
			if !strings.Contains(string(got), want) {
				t.Errorf("%s: no %q in:\n%s", tmpl, want, got)
			}
		}
		if n := strings.Count(string(got), `"signed"`); n > 1 {
			t.Errorf("%s: %d registers are signed, want only the int16", tmpl, n)
		}
	}
}
