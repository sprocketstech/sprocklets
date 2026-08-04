package compile

import (
	"os"
	"path/filepath"

	"sprockets.tech/sprocklets/sboardc/internal/emit"
	"sprockets.tech/sprocklets/sboardc/internal/resolve"
)

// Config holds compiler paths relative to the sprocklets repo root.
type Config struct {
	RepoRoot string
	OutDir   string
}

// Board compiles a single .sboard file to obj/.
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
	prog, err := resolve.ResolveBoard(boardPath, cat)
	if err != nil {
		return err
	}
	return emit.Program(prog, emit.Options{OutDir: cfg.OutDir})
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
		prog, err := resolve.ResolveBoard(path, cat)
		if err != nil {
			return err
		}
		_ = prog
		return nil
	})
}
