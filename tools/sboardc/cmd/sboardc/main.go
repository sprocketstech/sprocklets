package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sprockets.tech/sprocklets/sboardc/internal/bom"
	"sprockets.tech/sprocklets/sboardc/internal/compile"
	"sprockets.tech/sprocklets/sboardc/internal/emit"
	"sprockets.tech/sprocklets/sboardc/internal/resolve"
)

const version = "0.5.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	switch os.Args[1] {
	case "version":
		fmt.Println(version)
	case "validate":
		validateCmd(os.Args[2:])
	case "import":
		importCmd(os.Args[2:])
	case "migrate":
		migrateCmd(os.Args[2:])
	case "build":
		buildCmd(os.Args[2:])
	case "bom":
		bomCmd(os.Args[2:])
	case "fab":
		fabCmd(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `sboardc — Sprocklet board compiler (.part/.sboard DSL + KiCad schematics)

Usage:
  sboardc version
  sboardc validate <path>...
  sboardc import <legacy.kicad_sch> [-o <board>.kicad_sch]
  sboardc import --board <name> <legacy.kicad_sch> [-o <board>.kicad_sch]
  sboardc migrate [--legacy <old-repo>] <board>...
  sboardc migrate --all [--legacy <old-repo>]
  sboardc build <file.sboard>
  sboardc bom <file.sboard> [-build <name>]
  sboardc fab [<dir>...]      apply fab rules + net classes to every .kicad_pro (default: boards/ and templates/)

Workflow:
  1. Author <board>.kicad_sch in KiCad (tht base schematic).
  2. sboardc build → updates <board>.sboard from schematic, syncs BOM fields on
     the tht schematic from .part catalogs, validates, generates SMT variants
     and per-variant .bom.xlsx spreadsheets.

Examples:
  sboardc validate ./components ./lib
  sboardc build boards/cogs/G-LED-5V/G-LED-5V.sboard
  sboardc bom boards/cogs/G-LED-5V/G-LED-5V.sboard -build smt_0805
  ./scripts/build G-LED-5V
  ./scripts/build-hardware G-LED-5V   # hardware only
`)
}

// fabCmd writes the combined OSH Park + PCBWay rules (.kicad_dru) and the Board Setup floors and
// net classes (.kicad_pro) into every KiCad project under the given directories. It touches nothing else.
func fabCmd(args []string) {
	repoRoot, err := findRepoRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "fab:", err)
		os.Exit(1)
	}
	if len(args) == 0 {
		args = []string{filepath.Join(repoRoot, "boards")}
		if dir := filepath.Join(repoRoot, "templates"); dirExists(dir) {
			args = append(args, dir)
		}
	}
	n, err := emit.ApplyFabToTree(repoRoot, args...)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fab:", err)
		os.Exit(1)
	}
	fmt.Printf("fab rules applied to %d project(s)%s", n, "\n")
}

func validateCmd(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "validate: missing path")
		os.Exit(1)
	}
	if err := compile.ValidateRoots(args...); err != nil {
		fmt.Fprintf(os.Stderr, "validate: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("ok")
}

func buildCmd(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "build: expected a .sboard file")
		os.Exit(1)
	}
	boardPath := args[0]
	repoRoot, err := findRepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "build: %v\n", err)
		os.Exit(1)
	}
	boardAbs, err := filepath.Abs(boardPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "build: %v\n", err)
		os.Exit(1)
	}
	boardDir := emit.BoardSourceDir(boardAbs)
	if err := compile.Board(boardAbs, compile.Config{RepoRoot: repoRoot, BoardDir: boardDir}); err != nil {
		fmt.Fprintf(os.Stderr, "build: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("built KiCad project in %s\n", boardDir)
	board := strings.TrimSuffix(filepath.Base(boardAbs), ".sboard")
	fmt.Printf("BOM spreadsheets in %s\n", emit.BoardBinDir(filepath.Join(repoRoot, "bin"), board))
}

func bomCmd(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "bom: expected a .sboard file")
		os.Exit(1)
	}
	boardPath := args[0]
	buildName := "tht"
	for i := 1; i < len(args); i++ {
		if args[i] == "-build" && i+1 < len(args) {
			buildName = args[i+1]
			i++
		}
	}
	repoRoot, err := findRepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "bom: %v\n", err)
		os.Exit(1)
	}
	boardAbs, err := filepath.Abs(boardPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bom: %v\n", err)
		os.Exit(1)
	}
	roots := []string{
		filepath.Join(repoRoot, "components"),
		filepath.Join(repoRoot, "lib"),
	}
	cat, err := resolve.LoadCatalog(roots...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bom: %v\n", err)
		os.Exit(1)
	}
	prog, err := resolve.ResolveBoard(boardAbs, cat)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bom: %v\n", err)
		os.Exit(1)
	}
	board := prog.Board.Name
	boardDir := emit.BoardSourceDir(boardAbs)
	var variant, buildVariant string
	var omit []string
	sharesPCB := false
	for _, b := range prog.Board.Builds {
		if b.Name == buildName {
			variant = b.Variant
			buildVariant = b.Name
			omit = b.Omit
			sharesPCB = emit.SharesBasePCB(prog.Board, b)
			break
		}
	}
	if buildVariant == "" {
		fmt.Fprintf(os.Stderr, "bom: unknown build %q (available: %s)\n", buildName, buildNames(prog))
		os.Exit(1)
	}
	schPath := bom.SchematicPath(boardDir, board, buildVariant)
	if sharesPCB {
		schPath = bom.SchematicPath(boardDir, board, "tht")
	}
	binRoot := filepath.Join(repoRoot, "bin")
	xlsxPath := emit.BOMPath(binRoot, board, buildVariant)
	if err := os.MkdirAll(filepath.Dir(xlsxPath), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "bom: %v\n", err)
		os.Exit(1)
	}
	info := bom.BoardInfo{
		Name:    board,
		Build:   buildVariant,
		Variant: variant,
		Form:    prog.Board.Form,
		Omit:    omit,
	}
	if err := bom.WriteForBuild(schPath, xlsxPath, info); err != nil {
		fmt.Fprintf(os.Stderr, "bom: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s\n", xlsxPath)
}

func buildNames(prog *resolve.Program) string {
	names := make([]string, 0, len(prog.Board.Builds))
	for _, b := range prog.Board.Builds {
		names = append(names, b.Name)
	}
	return strings.Join(names, ", ")
}

func importCmd(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "import: expected legacy .kicad_sch (or --board <name> ...)")
		os.Exit(1)
	}
	boardName := ""
	dst := ""
	var positional []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--board":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "import: --board requires a value")
				os.Exit(1)
			}
			boardName = args[i+1]
			i++
		case "-o":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "import: -o requires a value")
				os.Exit(1)
			}
			dst = args[i+1]
			i++
		default:
			positional = append(positional, args[i])
		}
	}
	if len(positional) == 0 {
		fmt.Fprintln(os.Stderr, "import: expected legacy .kicad_sch")
		os.Exit(1)
	}
	src := positional[0]
	if dst == "" {
		base := strings.TrimSuffix(filepath.Base(src), ".kicad_sch")
		base = strings.Replace(base, "D-LED-5V", "G-LED-5V", 1)
		base = strings.Replace(base, "D-LED-WS", "G-LED-WS", 1)
		if boardName != "" {
			dst = boardName + ".kicad_sch"
		} else {
			dst = base + ".kicad_sch"
		}
	}
	var err error
	if boardName != "" {
		err = emit.ImportBoard(boardName, src, dst)
	} else {
		err = emit.ImportLegacySchematic(src, dst)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "import: %v\n", err)
		os.Exit(1)
	}
	repoRoot, err := findRepoRoot()
	if err == nil {
		boardDir := filepath.Dir(dst)
		_ = emit.WriteSymLibTable(boardDir, repoRoot)
		_ = emit.WriteFpLibTable(boardDir, repoRoot)
	}
	fmt.Printf("imported %s\n", dst)
}

func migrateCmd(args []string) {
	legacyRoot := filepath.Join("..", "old", "sprocklets")
	var boards []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--legacy":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "migrate: --legacy requires a path")
				os.Exit(1)
			}
			legacyRoot = args[i+1]
			i++
		case "--all":
			for _, spec := range emit.LegacyBoardCatalog {
				boards = append(boards, spec.BoardName)
			}
		default:
			boards = append(boards, args[i])
		}
	}
	if len(boards) == 0 {
		fmt.Fprintln(os.Stderr, "migrate: expected <board>... or --all")
		os.Exit(1)
	}
	repoRoot, err := findRepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}
	legacyRoot, err = filepath.Abs(legacyRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}
	failed := false
	for _, board := range boards {
		boardDir, err := emit.FindBoardDirByName(repoRoot, board)
		if err != nil {
			fmt.Fprintf(os.Stderr, "migrate %s: %v\n", board, err)
			failed = true
			continue
		}
		if err := emit.MigrateLegacyBoard(legacyRoot, boardDir, board); err != nil {
			fmt.Fprintf(os.Stderr, "migrate %s: %v\n", board, err)
			failed = true
			continue
		}
		_ = emit.WriteSymLibTable(boardDir, repoRoot)
		_ = emit.WriteFpLibTable(boardDir, repoRoot)
		fmt.Printf("migrated %s -> %s\n", board, boardDir)
	}
	if failed {
		os.Exit(1)
	}
}

func findRepoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "components")); err == nil {
			if _, err2 := os.Stat(filepath.Join(dir, "tools", "sboardc")); err2 == nil {
				return dir, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("could not find sprocklets repo root (need components/ and tools/sboardc/)")
		}
		dir = parent
	}
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}
