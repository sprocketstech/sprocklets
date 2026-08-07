package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sprockets.tech/sprocklets/sboardc/internal/compile"
	"sprockets.tech/sprocklets/sboardc/internal/emit"
)

const version = "0.4.0"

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
	case "build":
		buildCmd(os.Args[2:])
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
  sboardc import <D-LED-5V.kicad_sch> [-o G-LED-5V.kicad_sch]
  sboardc build <file.sboard>

Workflow:
  1. Author <board>.kicad_sch in KiCad (tht base schematic).
  2. sboardc build → updates <board>.sboard from schematic, syncs BOM fields on
     the tht schematic from .part catalogs, validates, generates SMT variants.

Examples:
  sboardc validate ./components ./lib
  sboardc build boards/cogs/G-LED-5V/G-LED-5V.sboard
  ./scripts/build G-LED-5V
`)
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
}

func importCmd(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "import: expected legacy D-LED-5V.kicad_sch")
		os.Exit(1)
	}
	src := args[0]
	dst := strings.TrimSuffix(filepath.Base(src), ".kicad_sch")
	dst = strings.Replace(dst, "D-LED-5V", "G-LED-5V", 1) + ".kicad_sch"
	for i := 1; i < len(args); i++ {
		if args[i] == "-o" && i+1 < len(args) {
			dst = args[i+1]
			i++
		}
	}
	if err := emit.ImportDLED5V(src, dst); err != nil {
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
