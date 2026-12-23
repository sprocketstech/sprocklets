package resolve_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sprockets.tech/sprocklets/sboardc/internal/resolve"
)

const testFirmware = `firmware/G-TEST.sprk`

func TestSemanticsGLED5V(t *testing.T) {
	prog := resolveProgram(t, "G-LED-5V")
	if len(prog.PinNets) == 0 {
		t.Fatal("expected pin net map")
	}
}

func TestUndeclaredNet(t *testing.T) {
	err := resolveSourceErr(t, `board G-TEST {
    form 2su_wtiny
    include cog_base
    connect { net UNDECLARED -> net MCU_PB3 }
    firmware sprk "`+testFirmware+`"
    build tht { variant tht }
}`)
	if err == nil || !strings.Contains(err.Error(), "undeclared net") {
		t.Fatalf("expected undeclared net error, got %v", err)
	}
}

func TestUnknownDesignator(t *testing.T) {
	err := resolveSourceErr(t, `board G-TEST {
    form 2su_wtiny
    include cog_base
    connect { X9.1 -> net MCU_PB3 }
    firmware sprk "`+testFirmware+`"
    build tht { variant tht }
}`)
	if err == nil || !strings.Contains(err.Error(), "unknown designator") {
		t.Fatalf("expected unknown designator error, got %v", err)
	}
}

func TestUnknownPin(t *testing.T) {
	err := resolveSourceErr(t, `board G-TEST {
    form 2su_wtiny
    include cog_base
    components { R1 : 1kresistor }
    connect { R1.ZZZ -> net MCU_PB3 }
    firmware sprk "`+testFirmware+`"
    build tht { variant tht }
}`)
	if err == nil || !strings.Contains(err.Error(), "no pin") {
		t.Fatalf("expected unknown pin error, got %v", err)
	}
}

func TestIncludeNotFound(t *testing.T) {
	err := resolveSourceErr(t, `board S-TEST {
    include missing_base
    build tht { variant tht }
}`)
	if err == nil || !strings.Contains(err.Error(), "include not found") {
		t.Fatalf("expected include not found error, got %v", err)
	}
}

func TestUnknownPartType(t *testing.T) {
	err := resolveSourceErr(t, `board G-TEST {
    form 2su_wtiny
    include cog_base
    components { R9 : not_a_part }
    firmware sprk "`+testFirmware+`"
    build tht { variant tht }
}`)
	if err == nil || !strings.Contains(err.Error(), "unknown part type") {
		t.Fatalf("expected unknown part type error, got %v", err)
	}
}

func TestMissingFirmwareSprk(t *testing.T) {
	err := resolveSourceErr(t, `board G-TEST {
    form 2su_wtiny
    include cog_base
    firmware sprk "firmware/missing.sprk"
    build tht { variant tht }
}`, false)
	if err == nil || !strings.Contains(err.Error(), "firmware sprk file not found") {
		t.Fatalf("expected missing sprk error, got %v", err)
	}
}

func TestUnusedDeclaredNetWarning(t *testing.T) {
	prog := resolveSourceProg(t, `board G-TEST {
    form 2su_wtiny
    include cog_base
    nets { SPARE }
    firmware sprk "`+testFirmware+`"
    build tht { variant tht }
}`)
	found := false
	for _, w := range prog.Warnings {
		if strings.Contains(w, `unused declared net "SPARE"`) {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected unused net warning, got %v", prog.Warnings)
	}
}

func TestDuplicateNetWarning(t *testing.T) {
	prog := resolveSourceProg(t, `board G-TEST {
    form 2su_wtiny
    include cog_base
    nets { MCU_PB3 }
    firmware sprk "`+testFirmware+`"
    build tht { variant tht }
}`)
	found := false
	for _, w := range prog.Warnings {
		if strings.Contains(w, "duplicate net") && strings.Contains(w, "MCU_PB3") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected duplicate net warning, got %v", prog.Warnings)
	}
}

func resolveProgram(t *testing.T, board string) *resolve.Program {
	t.Helper()
	repo := repoRoot(t)
	cat := loadCatalog(t, repo)
	boardPath := filepath.Join(repo, "boards", "cogs", board, board+".sboard")
	prog, err := resolve.ResolveBoard(boardPath, cat)
	if err != nil {
		t.Fatal(err)
	}
	return prog
}

func resolveSourceErr(t *testing.T, src string, stubFirmware ...bool) error {
	t.Helper()
	prog, err := resolveSource(t, src, stubFirmware...)
	if prog != nil {
		t.Fatal("expected error, got program with warnings", prog.Warnings)
	}
	return err
}

func resolveSourceProg(t *testing.T, src string) *resolve.Program {
	t.Helper()
	prog, err := resolveSource(t, src)
	if err != nil {
		t.Fatal(err)
	}
	return prog
}

func resolveSource(t *testing.T, src string, stubFirmware ...bool) (*resolve.Program, error) {
	t.Helper()
	repo := repoRoot(t)
	cat := loadCatalog(t, repo)
	dir := t.TempDir()
	path := filepath.Join(dir, "G-TEST.sboard")
	if err := writeFile(path, src); err != nil {
		t.Fatal(err)
	}
	if len(stubFirmware) == 0 || stubFirmware[0] {
		ensureFirmwareStub(t, dir, src)
	}
	return resolve.ResolveBoard(path, cat)
}

func ensureFirmwareStub(t *testing.T, dir, src string) {
	t.Helper()
	const marker = `firmware sprk "`
	i := strings.Index(src, marker)
	if i < 0 {
		return
	}
	rest := src[i+len(marker):]
	j := strings.Index(rest, `"`)
	if j < 0 {
		return
	}
	rel := rest[:j]
	sprkPath := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(sprkPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sprkPath, []byte("// stub\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func loadCatalog(t *testing.T, repo string) *resolve.Catalog {
	t.Helper()
	cat, err := resolve.LoadCatalog(
		filepath.Join(repo, "components"),
		filepath.Join(repo, "lib"),
	)
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

func TestPassiveCogNeedsNoFirmware(t *testing.T) {
	resolveSourceProg(t, `board G-TEST {
    form 2su_wtiny
    include structure_passthrough
    build tht { variant tht }
}`)
}
