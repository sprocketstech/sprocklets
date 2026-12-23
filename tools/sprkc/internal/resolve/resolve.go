package resolve

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"sprockets.tech/sprocklets/sprkc/internal/ast"
	"sprockets.tech/sprocklets/sprkc/internal/parser"
)

var importRE = regexp.MustCompile(`import\s+"([^"]+)"\s*;`)

// Config controls import resolution.
type Config struct {
	IncludePaths []string
}

// Program parses a sprk file and merges imported definitions.
func Program(path string, cfg Config) (*ast.Program, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	return parseMerged(abs, cfg, seen)
}

func parseMerged(path string, cfg Config, seen map[string]bool) (*ast.Program, error) {
	if seen[path] {
		return &ast.Program{Path: path}, nil
	}
	seen[path] = true

	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	merged := &ast.Program{Path: path}
	search := searchPaths(path, cfg.IncludePaths)

	for _, imp := range importRE.FindAllStringSubmatch(string(src), -1) {
		importPath, err := findImport(search, imp[1])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		child, err := parseMerged(importPath, cfg, seen)
		if err != nil {
			return nil, err
		}
		mergeImport(merged, child)
	}

	local, err := parser.Parse(path, string(src))
	if err != nil {
		return nil, err
	}
	merged.LocalEnums = append([]ast.Enum(nil), local.Enums...)
	appendLocal(merged, local)
	return merged, nil
}

func searchPaths(filePath string, includes []string) []string {
	dir := filepath.Dir(filePath)
	out := make([]string, 0, len(includes)+1)
	out = append(out, dir)
	for _, p := range includes {
		if abs, err := filepath.Abs(p); err == nil {
			out = append(out, abs)
		}
	}
	return out
}

func findImport(search []string, name string) (string, error) {
	for _, dir := range search {
		candidate := filepath.Join(dir, name)
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			abs, err := filepath.Abs(candidate)
			if err != nil {
				return "", err
			}
			return abs, nil
		}
	}
	return "", fmt.Errorf("could not find imported file %q", name)
}

func mergeImport(dst, src *ast.Program) {
	if len(src.Options) > 0 {
		dst.Options = append(src.Options, dst.Options...)
	}
	if len(src.Externals) > 0 {
		dst.Externals = append(src.Externals, dst.Externals...)
	}
	if len(src.Enums) > 0 {
		dst.Enums = append(src.Enums, dst.Enums...)
	}
	if len(src.Entities) > 0 {
		dst.Entities = append(src.Entities, dst.Entities...)
	}
}

func appendLocal(dst, local *ast.Program) {
	dst.Options = append(dst.Options, local.Options...)
	dst.Externals = append(dst.Externals, local.Externals...)
	dst.Enums = append(dst.Enums, local.Enums...)
	dst.Entities = append(dst.Entities, local.Entities...)
}

// ImportNames returns import paths declared in source (for tests).
func ImportNames(src string) []string {
	matches := importRE.FindAllStringSubmatch(src, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m[1])
	}
	return out
}

// NormalizeWS collapses trailing spaces per line for golden comparisons.
func NormalizeWS(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	return strings.Join(lines, "\n")
}
