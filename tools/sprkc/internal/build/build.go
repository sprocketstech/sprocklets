package build

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sprockets.tech/sprocklets/sprkc/internal/codegen"
	"sprockets.tech/sprocklets/sprkc/internal/resolve"
)

// Config controls firmware codegen for a cog project directory.
type Config struct {
	RepoRoot      string
	ProjectDir    string
	IncludePaths  []string
	LibSubdir     string // e.g. gled5v
	JSONOut       string // optional override
}

// Firmware runs sprkc codegen for registers.h, init.cpp, and JSON schema.
func Firmware(cfg Config) error {
	projectDir, err := filepath.Abs(cfg.ProjectDir)
	if err != nil {
		return err
	}
	repoRoot := cfg.RepoRoot
	if repoRoot == "" {
		repoRoot, err = findRepoRoot(projectDir)
		if err != nil {
			return err
		}
	}
	boardName := BoardNameForProject(projectDir)
	sprkPath := filepath.Join(projectDir, boardName+".sprk")
	if _, err := os.Stat(sprkPath); err != nil {
		return fmt.Errorf("%s: missing %s", projectDir, boardName+".sprk")
	}

	includes := cfg.IncludePaths
	if len(includes) == 0 {
		includes = []string{filepath.Join(repoRoot, "firmware", "lib", "definitions")}
	}
	tmplRoot := filepath.Join(repoRoot, "firmware", "lib", "templates")

	libDir := cfg.LibSubdir
	if libDir == "" {
		libDir = defaultLibSubdir(boardName)
	}
	outLib := filepath.Join(projectDir, "lib", libDir)

	prog, err := resolve.Program(sprkPath, resolve.Config{IncludePaths: includes})
	if err != nil {
		return err
	}

	outputs := []struct {
		kind string
		tmpl string
		out  string
	}{
		{"registers", "registers.tmpl", filepath.Join(outLib, "registers.h")},
		{"init", "board_init.tmpl", filepath.Join(outLib, "init.cpp")},
		{"json", "json.tmpl", jsonOutPath(repoRoot, projectDir, boardName, cfg.JSONOut)},
	}
	for _, o := range outputs {
		if err := codegen.WriteFile(prog, filepath.Join(tmplRoot, o.tmpl), o.out); err != nil {
			return fmt.Errorf("%s: %w", o.kind, err)
		}
	}
	return nil
}

func defaultLibSubdir(boardName string) string {
	switch boardName {
	case "G-LED-5V":
		return "gled5v"
	case "G-LED-WS":
		return "gledws"
	case "G-GPIO-01":
		return "ggpio01"
	case "G-DHT-01":
		return "gdht01"
	case "G-SHT-01":
		return "gsht01"
	case "G-DST-01":
		return "gdst01"
	case "G-RLY-01":
		return "grly01"
	}
	s := strings.ToLower(boardName)
	s = strings.TrimPrefix(s, "g-")
	return s
}

// BoardNameForProject returns the board name for a firmware project directory.
// Layout: boards/cogs/G-LED-5V/firmware/ → G-LED-5V; legacy firmware/G-LED-5V/ → G-LED-5V.
func BoardNameForProject(projectDir string) string {
	base := filepath.Base(projectDir)
	if base == "firmware" {
		return filepath.Base(filepath.Dir(projectDir))
	}
	return base
}

func jsonOutPath(repoRoot, projectDir, boardName, override string) string {
	if override != "" {
		return override
	}
	return filepath.Join(repoRoot, "bin", boardName, boardName+".json")
}

func findRepoRoot(from string) (string, error) {
	dir := from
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
