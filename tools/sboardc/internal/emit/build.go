package emit

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sprockets.tech/sprocklets/sboardc/internal/ast"
	"sprockets.tech/sprocklets/sboardc/internal/bom"
	"sprockets.tech/sprocklets/sboardc/internal/resolve"
	"sprockets.tech/sprocklets/sboardc/internal/sch"
)

// Options configures KiCad output.
type Options struct {
	BoardDir string
	RepoRoot string
	BinRoot  string // default: RepoRoot/bin
}

// Build writes .kicad_pro and variant schematics from the tht base + .sboard.
func Build(prog *resolve.Program, opts Options) error {
	if err := os.MkdirAll(opts.BoardDir, 0o755); err != nil {
		return err
	}
	board := prog.Board.Name
	if len(prog.Board.Builds) == 0 {
		return fmt.Errorf("board %q has no build targets", board)
	}

	baseSch := filepath.Join(opts.BoardDir, board+".kicad_sch")
	if _, err := os.Stat(baseSch); err != nil {
		return fmt.Errorf("base schematic missing: %s (author in KiCad first)", baseSch)
	}

	thtVariant := thtBuildVariant(prog.Board)
	if err := SyncTHTBOM(baseSch, prog, thtVariant); err != nil {
		return fmt.Errorf("sync tht BOM fields: %w", err)
	}

	if err := validateSchematicNetlist(baseSch, prog); err != nil {
		return err
	}

	bomInfo := func(b *ast.BuildStmt) bom.BoardInfo {
		return bom.BoardInfo{Name: board, Build: b.Name, Variant: b.Variant, Form: prog.Board.Form, Omit: b.Omit}
	}

	hasTHT := false
	for _, b := range prog.Board.Builds {
		if SharesBasePCB(prog.Board, b) {
			// Same parts and footprints as tht, only fewer fitted: one schematic and one PCB, extra BOM.
			if binRoot := ResolveBinRoot(opts); binRoot != "" {
				if err := os.MkdirAll(BoardBinDir(binRoot, board), 0o755); err != nil {
					return fmt.Errorf("%s bom dir: %w", b.Name, err)
				}
				if err := bom.WriteForBuild(baseSch, BOMPath(binRoot, board, b.Name), bomInfo(b)); err != nil {
					return fmt.Errorf("%s bom: %w", b.Name, err)
				}
			}
			continue
		}
		base := VariantProjectBase(board, b.Name)
		variantDir := VariantProjectDir(opts.BoardDir, b.Name)
		if err := os.MkdirAll(variantDir, 0o755); err != nil {
			return err
		}
		schName := base + ".kicad_sch"
		schPath := filepath.Join(variantDir, schName)
		if b.Name == "tht" {
			schPath = baseSch
			schName = board + ".kicad_sch"
			if schPath != baseSch {
				return fmt.Errorf("internal: tht schematic path mismatch")
			}
		} else {
			if err := PatchSchematic(baseSch, prog, b.Name, b.Variant, schPath); err != nil {
				return fmt.Errorf("%s: %w", b.Name, err)
			}
		}
		rootUUID, err := readSchematicRootUUID(schPath)
		if err != nil {
			return err
		}
		pcbPath := filepath.Join(variantDir, base+".kicad_pcb")
		if err := EnsureEmptyPCB(pcbPath); err != nil {
			return fmt.Errorf("%s pcb: %w", b.Name, err)
		}
		if err := WriteVariantKiCadProject(variantDir, opts.BoardDir, board, b.Name, schName, rootUUID); err != nil {
			return fmt.Errorf("%s project: %w", b.Name, err)
		}
		if opts.RepoRoot != "" {
			if err := WriteSymLibTable(variantDir, opts.RepoRoot); err != nil {
				return fmt.Errorf("%s sym-lib-table: %w", b.Name, err)
			}
			if err := WriteFpLibTable(variantDir, opts.RepoRoot); err != nil {
				return fmt.Errorf("%s fp-lib-table: %w", b.Name, err)
			}
		}
		if err := WriteFabDesignRules(variantDir, base, opts.RepoRoot); err != nil {
			return fmt.Errorf("%s design rules: %w", b.Name, err)
		}
		binRoot := ResolveBinRoot(opts)
		if binRoot != "" {
			if err := os.MkdirAll(BoardBinDir(binRoot, board), 0o755); err != nil {
				return fmt.Errorf("%s bom dir: %w", b.Name, err)
			}
			xlsxPath := BOMPath(binRoot, board, b.Name)
			if err := bom.WriteForBuild(schPath, xlsxPath, bomInfo(b)); err != nil {
				return fmt.Errorf("%s bom: %w", b.Name, err)
			}
		}
		if b.Name == "tht" {
			hasTHT = true
		}
	}
	if !hasTHT {
		return fmt.Errorf("board %q: no build target named tht", board)
	}
	removeStaleVariantFiles(opts.BoardDir, board, prog.Board.Builds)
	removeStaleBoardBOMs(opts.BoardDir)
	if binRoot := ResolveBinRoot(opts); binRoot != "" {
		removeLegacyBinBOMLayout(binRoot, board)
	}
	return nil
}

// removeLegacyBinBOMLayout deletes BOM xlsx files from the old per-variant subfolders.
func removeLegacyBinBOMLayout(binRoot, board string) {
	boardBin := BoardBinDir(binRoot, board)
	_ = os.Remove(filepath.Join(boardBin, board+".bom.xlsx"))
	for _, sub := range []string{"tht", "0805", "0402", "smt_0805", "smt_0402"} {
		_ = os.Remove(filepath.Join(boardBin, sub, board+".bom.xlsx"))
		_ = os.Remove(filepath.Join(boardBin, sub, board+"-"+sub+".bom.xlsx"))
	}
}

// removeStaleBoardBOMs deletes legacy .bom.xlsx files next to KiCad projects.
func removeStaleBoardBOMs(boardDir string) {
	_ = filepath.Walk(boardDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if strings.HasSuffix(info.Name(), ".bom.xlsx") {
			_ = os.Remove(path)
		}
		return nil
	})
}

// removeStaleVariantFiles deletes generated flat-layout KiCad files superseded by subfolders.
func removeStaleVariantFiles(boardDir, board string, builds []*ast.BuildStmt) {
	for _, b := range builds {
		if b.Name == "tht" {
			continue
		}
		base := VariantProjectBase(board, b.Name)
		for _, ext := range []string{".kicad_pro", ".kicad_sch", ".kicad_pcb", ".kicad_prl", ".kicad_dru"} {
			_ = os.Remove(filepath.Join(boardDir, base+ext))
		}
	}
}

func validateSchematicNetlist(schPath string, prog *resolve.Program) error {
	nl, _, err := sch.TempNetlist(schPath)
	if err != nil {
		// kicad-cli not available — skip cross-check.
		return nil
	}
	// Designators in schematic (excluding power symbols).
	schRefs := map[string]bool{}
	for ref := range nl.Components {
		schRefs[ref] = true
	}
	// KiCad leaves "exclude from board" symbols (BOM-only parts) out of the netlist.
	if placed, err := sch.ReadPlacedComponents(schPath); err == nil {
		for ref := range placed {
			schRefs[ref] = true
		}
	}
	for _, inst := range prog.Board.Components {
		if !schRefs[inst.Designator] {
			return fmt.Errorf("schematic missing designator %s (in .sboard)", inst.Designator)
		}
	}
	return nil
}

// SharesBasePCB reports whether a build uses the tht schematic and PCB unchanged and differs only in
// which parts are fitted (same variant as the tht build).
func SharesBasePCB(board *ast.Board, b *ast.BuildStmt) bool {
	return b.Name != "tht" && b.Variant == thtBuildVariant(board)
}

func thtBuildVariant(b *ast.Board) string {
	for _, build := range b.Builds {
		if build.Name == "tht" {
			return build.Variant
		}
	}
	return "tht"
}
