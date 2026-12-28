package codegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sprockets.tech/sprocklets/sprkc/internal/resolve"
)

// Hosts must know which registers are commands; all others stay without the flag.
func TestCommandOption(t *testing.T) {
	root := filepath.Join("..", "..", "..", "..")
	src := filepath.Join(t.TempDir(), "x.sprk")
	err := os.WriteFile(src, []byte(`import "sprocklet.sprk";
<<sprocklet>>
entity X (device_id = 1, device_version = 1)
{
    a: uint8 = 0 (friendly="a", description="a");
    b: uint8 = 0 (command = true, friendly="b", description="b");
}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	prog, err := resolve.Program(src, resolve.Config{IncludePaths: []string{filepath.Join(root, "firmware", "lib", "definitions")}})
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "x.json")
	if err := WriteFile(prog, filepath.Join(root, "firmware", "lib", "templates", "json.tmpl"), out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	a, b, _ := strings.Cut(string(data), `"name": "b"`)
	if strings.Contains(a, "command") || !strings.Contains(b, `"command": true`) {
		t.Errorf("command flag missing or misplaced:\n%s", data)
	}
}
