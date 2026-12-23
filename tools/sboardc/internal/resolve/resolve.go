package resolve

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sprockets.tech/sprocklets/sboardc/internal/ast"
	"sprockets.tech/sprocklets/sboardc/internal/parser"
)

const defaultAmpacity = "500mA"

// Catalog holds resolved components and board fragments.
type Catalog struct {
	Components map[string]*ast.Component
	Fragments  map[string]*ast.Board
}

// Program is a fully resolved board ready for emit.
type Program struct {
	Board       *ast.Board
	Components  map[string]*ast.Component
	SourcePath  string
	NetAmpacity map[string]string // declared net name -> ampacity
	PinNets     map[PinRef]string // resolved net for each pin
	Warnings    []string
}

// PinRef identifies a component pin on the merged board.
type PinRef struct {
	Designator string
	Pin        string
}

// LoadCatalog parses all .part and lib .sboard files under roots.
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
				if strings.HasPrefix(f.Board.Name, "G-") ||
					strings.HasPrefix(f.Board.Name, "C-") ||
					strings.HasPrefix(f.Board.Name, "P-") ||
					strings.HasPrefix(f.Board.Name, "S-") {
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
	merged := map[string]*ast.Component{}
	for k, v := range cat.Components {
		merged[k] = v
	}
	if err := validateBoard(f.Board, boardPath); err != nil {
		return nil, err
	}
	board, netAmp, warnings, err := mergeBoard(f.Board, cat, boardPath)
	if err != nil {
		return nil, err
	}
	if err := validateSemantics(board, merged, boardPath); err != nil {
		return nil, err
	}
	if err := validateFirmwarePath(board, boardPath); err != nil {
		return nil, err
	}
	warnings = append(warnings, collectUnusedNets(board, boardPath)...)
	pinNets, err := resolveConnectivity(board, netAmp, boardPath)
	if err != nil {
		return nil, err
	}
	return &Program{
		Board:       board,
		Components:  merged,
		SourcePath:  boardPath,
		NetAmpacity: netAmp,
		PinNets:     pinNets,
		Warnings:    warnings,
	}, nil
}

func mergeBoard(b *ast.Board, cat *Catalog, boardPath string) (*ast.Board, map[string]string, []string, error) {
	out := &ast.Board{
		Name:     b.Name,
		Pos:      b.Pos,
		Form:     b.Form,
		Firmware: b.Firmware,
		Builds:   b.Builds,
	}
	netAmp := map[string]string{}
	netSource := map[string]string{}
	designators := map[string]string{}
	var warnings []string

	mergeFragment := func(frag *ast.Board, from string) error {
		for _, n := range frag.Nets {
			if prevFrom, ok := netSource[n.Name]; ok {
				warnings = append(warnings, fmt.Sprintf("%s:%d:%d: duplicate net %q (already declared in %s, also in %s)", boardPath, n.Pos.Line, n.Pos.Column, n.Name, prevFrom, from))
				continue
			}
			amp := n.Ampacity
			if amp == "" {
				amp = defaultAmpacity
			}
			netAmp[n.Name] = amp
			netSource[n.Name] = from
			out.Nets = append(out.Nets, n)
		}
		for _, inst := range frag.Components {
			if prev, ok := designators[inst.Designator]; ok {
				return fmt.Errorf("%s: duplicate designator %q (from %s and %s)", boardPath, inst.Designator, prev, from)
			}
			designators[inst.Designator] = from
			out.Components = append(out.Components, inst)
		}
		out.Connect = append(out.Connect, frag.Connect...)
		if out.Form == "" {
			out.Form = frag.Form
		}
		return nil
	}

	for _, inc := range b.Includes {
		frag, ok := cat.Fragments[inc]
		if !ok {
			return nil, nil, nil, fmt.Errorf("%s: include not found %q", boardPath, inc)
		}
		if err := mergeFragment(frag, "include "+inc); err != nil {
			return nil, nil, nil, err
		}
	}
	if err := mergeFragment(b, "board"); err != nil {
		return nil, nil, nil, err
	}
	out.Includes = b.Includes
	return out, netAmp, warnings, nil
}

func resolveConnectivity(b *ast.Board, netAmp map[string]string, boardPath string) (map[PinRef]string, error) {
	uf := newUnionFind()

	declared := map[string]bool{}
	for name := range netAmp {
		declared[name] = true
		uf.add("net:" + name)
	}

	for _, w := range b.Connect {
		from, err := endpointID(w.From, declared, boardPath)
		if err != nil {
			return nil, err
		}
		to, err := endpointID(w.To, declared, boardPath)
		if err != nil {
			return nil, err
		}
		uf.union(from, to)
	}

	canonical := uf.canonicalNames()
	pinNets := map[PinRef]string{}
	for _, w := range b.Connect {
		for _, e := range []ast.Endpoint{w.From, w.To} {
			if e.IsNet() {
				continue
			}
			pref := PinRef{e.Designator, e.Pin}
			id := pinKey(pref)
			root := uf.find(id)
			name, ok := canonical[root]
			if !ok {
				return nil, fmt.Errorf("%s: unresolved net for %s.%s", boardPath, pref.Designator, pref.Pin)
			}
			pinNets[pref] = name
		}
	}
	return pinNets, nil
}

func endpointID(e ast.Endpoint, declared map[string]bool, boardPath string) (string, error) {
	if e.IsNet() {
		if !declared[e.Net] {
			return "", fmt.Errorf("%s:%d:%d: undeclared net %q", boardPath, e.Pos.Line, e.Pos.Column, e.Net)
		}
		return "net:" + e.Net, nil
	}
	return pinKey(PinRef{e.Designator, e.Pin}), nil
}

func pinKey(p PinRef) string {
	return "pin:" + p.Designator + "." + p.Pin
}

type unionFind struct {
	parent map[string]string
}

func newUnionFind() *unionFind {
	return &unionFind{parent: map[string]string{}}
}

func (u *unionFind) add(x string) {
	if _, ok := u.parent[x]; !ok {
		u.parent[x] = x
	}
}

func (u *unionFind) find(x string) string {
	u.add(x)
	if u.parent[x] != x {
		u.parent[x] = u.find(u.parent[x])
	}
	return u.parent[x]
}

func (u *unionFind) union(a, b string) {
	ra, rb := u.find(a), u.find(b)
	if ra != rb {
		u.parent[rb] = ra
	}
}

func (u *unionFind) canonicalNames() map[string]string {
	groups := map[string][]string{}
	for id := range u.parent {
		root := u.find(id)
		groups[root] = append(groups[root], id)
	}
	out := map[string]string{}
	auto := 0
	for root, members := range groups {
		name := inferNetName(members)
		if name == "" {
			auto++
			name = fmt.Sprintf("$%d", auto)
		}
		out[root] = name
	}
	return out
}

func inferNetName(members []string) string {
	for _, m := range members {
		if strings.HasPrefix(m, "net:") {
			return strings.TrimPrefix(m, "net:")
		}
	}
	for _, m := range members {
		if !strings.HasPrefix(m, "pin:") {
			continue
		}
		parts := strings.SplitN(strings.TrimPrefix(m, "pin:"), ".", 2)
		if len(parts) != 2 {
			continue
		}
		if isLikelyNetName(parts[1]) {
			return parts[1]
		}
	}
	return ""
}

func isLikelyNetName(s string) bool {
	switch s {
	case "+5V", "+3V3", "GND", "SDA", "SCL", "CPGM", "CPGM_OUT":
		return true
	}
	if strings.HasPrefix(s, "MCU_") || strings.HasPrefix(s, "LED") || strings.HasPrefix(s, "SW") {
		return true
	}
	return false
}

func validateBoard(b *ast.Board, boardPath string) error {
	if b.Name == "" {
		return fmt.Errorf("board missing name")
	}
	if b.Name == "cog_base" || b.Name == "cog_chain_base" ||
		b.Name == "power_base" || b.Name == "controller_base" ||
		strings.HasPrefix(b.Name, "structure_") {
		return nil
	}
	if !strings.HasPrefix(b.Name, "G-") && !strings.HasPrefix(b.Name, "S-") &&
		!strings.HasPrefix(b.Name, "C-") && !strings.HasPrefix(b.Name, "P-") {
		return fmt.Errorf("board name %q must use G-, S-, C-, or P- prefix", b.Name)
	}
	if strings.HasPrefix(b.Name, "G-") {
		if b.Form == "" {
			return fmt.Errorf("cog board %q requires form", b.Name)
		}
		hasCogBase := false
		for _, inc := range b.Includes {
			// A passive cog (G-I2C-01) only passes the chain through: no MCU, no firmware.
			if inc == "structure_passthrough" {
				return nil
			}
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
	return nil
}

// ValidateCatalog checks all components in the catalog.
func ValidateCatalog(cat *Catalog) error {
	for _, c := range cat.Components {
		if err := validateComponent(c); err != nil {
			return err
		}
	}
	return nil
}

func validateComponent(c *ast.Component) error {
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
	return nil
}

func parseFile(path string) (*ast.File, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parser.Parse(path, string(src))
}

// PinDef looks up a logical pin on a part type.
func PinDef(part *ast.Component, pinName string) (*ast.Pin, error) {
	for _, p := range part.Pins {
		if p.Name == pinName {
			return p, nil
		}
	}
	return nil, fmt.Errorf("part %q has no pin %q", part.Name, pinName)
}
