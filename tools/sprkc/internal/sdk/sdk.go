package sdk

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sprockets.tech/sprocklets/sprkc/internal/codegen"
	"sprockets.tech/sprocklets/sprkc/internal/resolve"
)

// Config controls host SDK header generation.
type Config struct {
	RepoRoot string
	OutDir   string // default: <repo>/firmware/sdk/sprocklets
	// Skip lists boards to leave out. Host integrations leave out the ones Unpublished returns.
	Skip map[string]bool
}

// Generate writes sprocklets.h, switch.h, and per-cog headers from .sprk sources.
func Generate(cfg Config) error {
	repoRoot, err := absOrFind(cfg.RepoRoot, ".")
	if err != nil {
		return err
	}
	outDir := cfg.OutDir
	if outDir == "" {
		outDir = filepath.Join(repoRoot, "firmware", "sdk", "sprocklets")
	}
	outDir, err = filepath.Abs(outDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	tmplRoot := filepath.Join(repoRoot, "firmware", "lib", "templates")
	defs := filepath.Join(repoRoot, "firmware", "lib", "definitions")

	switchSprk := filepath.Join(defs, "sprocklet_switch.sprk")
	switchProg, err := resolve.Program(switchSprk, resolve.Config{IncludePaths: []string{defs}})
	if err != nil {
		return fmt.Errorf("switch: %w", err)
	}
	if err := codegen.WriteFile(switchProg, filepath.Join(tmplRoot, "sdk_switch.tmpl"), filepath.Join(outDir, "switch.h")); err != nil {
		return err
	}

	matches, err := findBoardSprkFiles(repoRoot)
	if err != nil {
		return err
	}
	for _, sprkPath := range matches {
		boardName := strings.TrimSuffix(filepath.Base(sprkPath), ".sprk")
		if cfg.Skip[boardName] {
			continue
		}
		prog, err := resolve.Program(sprkPath, resolve.Config{IncludePaths: []string{defs}})
		if err != nil {
			return fmt.Errorf("%s: %w", boardName, err)
		}
		if len(prog.Entities) == 0 {
			continue
		}
		outPath := filepath.Join(outDir, boardName+".h")
		if err := codegen.WriteFile(prog, filepath.Join(tmplRoot, "sdk.tmpl"), outPath); err != nil {
			return fmt.Errorf("%s: %w", boardName, err)
		}
	}
	return nil
}

func findBoardSprkFiles(repoRoot string) ([]string, error) {
	patterns := []string{
		filepath.Join(repoRoot, "boards", "cogs", "G-*", "firmware", "*.sprk"),
		filepath.Join(repoRoot, "firmware", "G-*", "*.sprk"),
	}
	seen := map[string]bool{}
	var out []string
	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return nil, err
		}
		for _, p := range matches {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out, nil
}

func absOrFind(root, from string) (string, error) {
	if root != "" && root != "." {
		return filepath.Abs(root)
	}
	dir, err := filepath.Abs(from)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "tools", "sprkc")); err == nil {
			if _, err2 := os.Stat(filepath.Join(dir, "components")); err2 == nil {
				return dir, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("could not find sprocklets repo root")
		}
		dir = parent
	}
}

// GenerateJSON writes <board>.json, the register map of each cog board (template json.tmpl), into
// cfg.OutDir. Host integrations that read register maps at run time (sprocklet_pi) use these.
func GenerateJSON(cfg Config) error {
	repoRoot, err := absOrFind(cfg.RepoRoot, ".")
	if err != nil {
		return err
	}
	if cfg.OutDir == "" {
		return fmt.Errorf("GenerateJSON needs an output directory")
	}
	if err := os.MkdirAll(cfg.OutDir, 0o755); err != nil {
		return err
	}
	tmpl := filepath.Join(repoRoot, "firmware", "lib", "templates", "json.tmpl")
	defs := filepath.Join(repoRoot, "firmware", "lib", "definitions")
	matches, err := findBoardSprkFiles(repoRoot)
	if err != nil {
		return err
	}
	for _, sprkPath := range matches {
		boardName := strings.TrimSuffix(filepath.Base(sprkPath), ".sprk")
		if cfg.Skip[boardName] {
			continue
		}
		prog, err := resolve.Program(sprkPath, resolve.Config{IncludePaths: []string{defs}})
		if err != nil {
			return fmt.Errorf("%s: %w", boardName, err)
		}
		if len(prog.Entities) == 0 {
			continue
		}
		if err := codegen.WriteFile(prog, tmpl, filepath.Join(cfg.OutDir, boardName+".json")); err != nil {
			return fmt.Errorf("%s: %w", boardName, err)
		}
	}
	return nil
}
