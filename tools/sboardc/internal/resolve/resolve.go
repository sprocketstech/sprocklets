package resolve

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sprockets.tech/sprocklets/sboardc/internal/ast"
	"sprockets.tech/sprocklets/sboardc/internal/parser"
)

// Catalog holds resolved components by name.
type Catalog struct {
	Components map[string]*ast.Component
	Fragments  map[string]*ast.Board
}

// Program is a fully resolved board ready for emit.
type Program struct {
	Board      *ast.Board
	Components map[string]*ast.Component
	SourcePath string
}

// LoadCatalog parses all .part files under roots.
func LoadCatalog(roots ...string) (*Catalog, error) {
	cat := &Catalog{
		Components: map[string]*ast.Component{},
		Fragments:  map[string]*ast.Board{},
	}
	for _, root := range roots {
		if err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}
			switch filepath.Ext(path) {
			case ".part":
				f, err := parseFile(path)
				if err != nil {
					return err
				}
				if f.Part == nil {
					return fmt.Errorf("%s: not a component file", path)
				}
				if _, dup := cat.Components[f.Part.Name]; dup {
					return fmt.Errorf("%s: duplicate component %q", path, f.Part.Name)
				}
				cat.Components[f.Part.Name] = f.Part
			case ".sboard":
				f, err := parseFile(path)
				if err != nil {
					return err
				}
				if f.Board == nil {
					return nil
				}
				// Fragment boards (cog_base) live in lib/ — indexed by name without G- prefix requirement
				if strings.HasPrefix(f.Board.Name, "G-") {
					return nil
				}
				if _, dup := cat.Fragments[f.Board.Name]; dup {
					return fmt.Errorf("%s: duplicate fragment %q", path, f.Board.Name)
				}
				cat.Fragments[f.Board.Name] = f.Board
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	return cat, nil
}

// ResolveBoard parses and resolves a board .sboard file.
func ResolveBoard(boardPath string, cat *Catalog) (*Program, error) {
	f, err := parseFile(boardPath)
	if err != nil {
		return nil, err
	}
	if f.Board == nil {
		return nil, fmt.Errorf("%s: not a board file", boardPath)
	}
	b := f.Board
	merged := map[string]*ast.Component{}
	for k, v := range cat.Components {
		merged[k] = v
	}

	if err := validateBoard(b); err != nil {
		return nil, fmt.Errorf("%s: %w", boardPath, err)
	}

	for _, inc := range b.Includes {
		frag, ok := cat.Fragments[inc]
		if !ok {
			return nil, fmt.Errorf("%s: unknown include %q", boardPath, inc)
		}
		_ = frag // future: merge fragment uses into board
	}

	for _, u := range b.Uses {
		if _, ok := merged[u.Part]; !ok {
			return nil, fmt.Errorf("%s:%d:%d: unknown part %q", boardPath, u.Pos.Line, u.Pos.Column, u.Part)
		}
	}
	for _, c := range b.Connects {
		if _, ok := merged[c.Part]; !ok {
			return nil, fmt.Errorf("%s:%d:%d: unknown part %q", boardPath, c.Pos.Line, c.Pos.Column, c.Part)
		}
	}

	return &Program{
		Board:      b,
		Components: merged,
		SourcePath: boardPath,
	}, nil
}

func validateBoard(b *ast.Board) error {
	if b.Name == "" {
		return fmt.Errorf("board missing name")
	}
	if !strings.HasPrefix(b.Name, "G-") && !strings.HasPrefix(b.Name, "S-") && !strings.HasPrefix(b.Name, "C-") && !strings.HasPrefix(b.Name, "P-") {
		return fmt.Errorf("board name %q must use G-, S-, C-, or P- prefix", b.Name)
	}
	if strings.HasPrefix(b.Name, "G-") {
		if b.Form == "" {
			return fmt.Errorf("cog board %q requires form", b.Name)
		}
		hasCogBase := false
		for _, inc := range b.Includes {
			if inc == "cog_base" {
				hasCogBase = true
			}
		}
		if !hasCogBase {
			return fmt.Errorf("cog board %q must include cog_base", b.Name)
		}
		if b.Firmware == nil {
			return fmt.Errorf("cog board %q requires firmware sprk", b.Name)
		}
	}
	return validateComponentVariants(b, nil)
}

func validateComponentVariants(b *ast.Board, c *ast.Component) error {
	if c != nil {
		if c.Kind == "" {
			return fmt.Errorf("component %q missing kind", c.Name)
		}
		if len(c.Variants) == 0 {
			return fmt.Errorf("component %q has no variants", c.Name)
		}
		for _, v := range c.Variants {
			for _, req := range []string{"footprint", "mfg", "mfg_part", "mouser", "desc"} {
				if v.Fields[req] == "" {
					return fmt.Errorf("component %q variant %q missing %s", c.Name, v.Name, req)
				}
			}
		}
	}
	_ = b
	return nil
}

// ValidateCatalog checks all components in the catalog.
func ValidateCatalog(cat *Catalog) error {
	for _, c := range cat.Components {
		if err := validateComponentVariants(nil, c); err != nil {
			return err
		}
	}
	return nil
}

func parseFile(path string) (*ast.File, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parser.Parse(path, string(src))
}
