package compile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sprockets.tech/sprocklets/sboardc/internal/emit"
	"sprockets.tech/sprocklets/sboardc/internal/extract"
	"sprockets.tech/sprocklets/sboardc/internal/resolve"
)

// Config holds compiler paths relative to the sprocklets repo root.
type Config struct {
	RepoRoot string
	BoardDir string // KiCad output; defaults to board source dir
	BinRoot  string // BOM output root; default RepoRoot/bin
}

// Board compiles a single .sboard file to KiCad schematics in the board folder.
func Board(boardPath string, cfg Config) error {
	roots := []string{
		filepath.Join(cfg.RepoRoot, "components"),
		filepath.Join(cfg.RepoRoot, "lib"),
	}
	cat, err := resolve.LoadCatalog(roots...)
	if err != nil {
		return err
	}
	if err := resolve.ValidateCatalog(cat); err != nil {
		return err
	}

	outDir := cfg.BoardDir
	if outDir == "" {
		outDir = emit.BoardSourceDir(boardPath)
	}
	boardName := strings.TrimSuffix(filepath.Base(boardPath), ".sboard")
	baseSch := filepath.Join(outDir, boardName+".kicad_sch")
	if _, err := os.Stat(baseSch); err != nil {
		return fmt.Errorf("base schematic missing: %s (author in KiCad first)", baseSch)
	}
	if err := extract.UpdateSboard(boardPath, baseSch, cfg.RepoRoot); err != nil {
		return fmt.Errorf("update .sboard from schematic: %w", err)
	}

	prog, err := resolve.ResolveBoard(boardPath, cat)
	if err != nil {
		return err
	}
	for _, w := range prog.Warnings {
		fmt.Fprintf(os.Stderr, "warning: %s\n", w)
	}
	return emit.Build(prog, emit.Options{BoardDir: outDir, RepoRoot: cfg.RepoRoot, BinRoot: cfg.BinRoot})
}

// ValidateRoots parses and validates .part files and .sboard files under roots.
func ValidateRoots(roots ...string) error {
	cat, err := resolve.LoadCatalog(roots...)
	if err != nil {
		return err
	}
	if err := resolve.ValidateCatalog(cat); err != nil {
		return err
	}
	for _, root := range roots {
		if err := walkBoards(root, cat); err != nil {
			return err
		}
	}
	return nil
}

func walkBoards(root string, cat *resolve.Catalog) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || filepath.Ext(path) != ".sboard" {
			return nil
		}
		if filepath.Base(filepath.Dir(path)) == "lib" {
			return nil
		}
		prog, err := resolve.ResolveBoard(path, cat)
		if err != nil {
			return err
		}
		for _, w := range prog.Warnings {
			fmt.Fprintf(os.Stderr, "warning: %s\n", w)
		}
		return nil
	})
}
