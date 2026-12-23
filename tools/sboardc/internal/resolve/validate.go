package resolve

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"sprockets.tech/sprocklets/sboardc/internal/ast"
)

var ampacityPattern = regexp.MustCompile(`(?i)^\d+(\.\d+)?(m)?a$`)

// validateSemantics checks merged board connectivity and references.
func validateSemantics(b *ast.Board, components map[string]*ast.Component, boardPath string) error {
	declaredNets := map[string]bool{}
	for _, n := range b.Nets {
		declaredNets[n.Name] = true
	}

	byDesignator := map[string]*ast.Instance{}
	for _, inst := range b.Components {
		if prev, ok := byDesignator[inst.Designator]; ok {
			return fmt.Errorf("%s:%d:%d: duplicate designator %q (also at line %d)", boardPath, inst.Pos.Line, inst.Pos.Column, inst.Designator, prev.Pos.Line)
		}
		byDesignator[inst.Designator] = inst
	}

	for _, inst := range b.Components {
		if components[inst.PartType] == nil {
			return fmt.Errorf("%s:%d:%d: unknown part type %q", boardPath, inst.Pos.Line, inst.Pos.Column, inst.PartType)
		}
	}

	for _, w := range b.Connect {
		if err := validateEndpoint(w.From, declaredNets, byDesignator, components, boardPath); err != nil {
			return err
		}
		if err := validateEndpoint(w.To, declaredNets, byDesignator, components, boardPath); err != nil {
			return err
		}
	}

	if err := validateBuildVariants(b, components, boardPath); err != nil {
		return err
	}

	return validateBoardPolicy(b, boardPath)
}

func validateEndpoint(e ast.Endpoint, declaredNets map[string]bool, byDesignator map[string]*ast.Instance, components map[string]*ast.Component, boardPath string) error {
	if e.IsNet() {
		if !declaredNets[e.Net] {
			return fmt.Errorf("%s:%d:%d: undeclared net %q", boardPath, e.Pos.Line, e.Pos.Column, e.Net)
		}
		return nil
	}
	inst, ok := byDesignator[e.Designator]
	if !ok {
		return fmt.Errorf("%s:%d:%d: unknown designator %q", boardPath, e.Pos.Line, e.Pos.Column, e.Designator)
	}
	part := components[inst.PartType]
	if part == nil {
		return fmt.Errorf("%s:%d:%d: unknown part type %q for %q", boardPath, e.Pos.Line, e.Pos.Column, inst.PartType, e.Designator)
	}
	if !partHasPin(part, e.Pin) {
		return fmt.Errorf("%s:%d:%d: part %q has no pin %q (used on %q)", boardPath, e.Pos.Line, e.Pos.Column, inst.PartType, e.Pin, e.Designator)
	}
	return nil
}

func partHasPin(part *ast.Component, pin string) bool {
	if len(part.Pins) == 0 {
		return true // legacy parts without pin tables
	}
	for _, p := range part.Pins {
		if p.Name == pin {
			return true
		}
	}
	return false
}

func validateBuildVariants(b *ast.Board, components map[string]*ast.Component, boardPath string) error {
	if len(b.Builds) == 0 {
		return nil
	}
	usedParts := map[string]bool{}
	for _, inst := range b.Components {
		usedParts[inst.PartType] = true
	}
	designators := map[string]bool{}
	for _, inst := range b.Components {
		designators[inst.Designator] = true
	}
	buildNames := map[string]bool{}
	for _, build := range b.Builds {
		if buildNames[build.Name] {
			return fmt.Errorf("%s:%d:%d: duplicate build %q", boardPath, build.Pos.Line, build.Pos.Column, build.Name)
		}
		buildNames[build.Name] = true
		for _, ref := range build.Omit {
			if !designators[ref] {
				return fmt.Errorf("%s:%d:%d: build %q omits unknown designator %q", boardPath, build.Pos.Line, build.Pos.Column, build.Name, ref)
			}
		}
		for partName := range usedParts {
			part := components[partName]
			if part == nil {
				continue
			}
			if !partHasVariant(part, build.Variant) {
				return fmt.Errorf("%s:%d:%d: build %q variant %q not defined on part %q", boardPath, build.Pos.Line, build.Pos.Column, build.Name, build.Variant, partName)
			}
		}
	}
	return nil
}

func partHasVariant(part *ast.Component, variant string) bool {
	for _, v := range part.Variants {
		if v.Name == variant {
			return true
		}
	}
	for _, v := range part.Variants {
		if v.Name == "default" {
			return true
		}
	}
	return false
}

func validateBoardPolicy(b *ast.Board, boardPath string) error {
	if b.Name == "cog_base" || b.Name == "cog_chain_base" ||
		b.Name == "power_base" || b.Name == "controller_base" || b.Name == "controller_usb_base" ||
		hasPrefixStruct(b.Name) {
		return nil
	}

	if len(b.Builds) == 0 {
		return fmt.Errorf("%s: board %q requires at least one build { variant ... }", boardPath, b.Name)
	}

	for _, n := range b.Nets {
		if n.Ampacity != "" && !isValidAmpacity(n.Ampacity) {
			return fmt.Errorf("%s:%d:%d: invalid ampacity %q on net %q (use e.g. 2A or 500mA)", boardPath, n.Pos.Line, n.Pos.Column, n.Ampacity, n.Name)
		}
	}

	return nil
}

func hasPrefixStruct(name string) bool {
	return len(name) >= len("structure_") && name[:len("structure_")] == "structure_"
}

func isValidAmpacity(s string) bool {
	return ampacityPattern.MatchString(s)
}

func validateFirmwarePath(b *ast.Board, boardPath string) error {
	if b.Firmware == nil {
		return nil
	}
	sprkPath := filepath.Join(filepath.Dir(boardPath), b.Firmware.Path)
	if _, err := os.Stat(sprkPath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s:%d:%d: firmware sprk file not found: %q", boardPath, b.Firmware.Pos.Line, b.Firmware.Pos.Column, b.Firmware.Path)
		}
		return fmt.Errorf("%s:%d:%d: firmware sprk %q: %w", boardPath, b.Firmware.Pos.Line, b.Firmware.Pos.Column, b.Firmware.Path, err)
	}
	return nil
}

func collectUnusedNets(b *ast.Board, boardPath string) []string {
	used := map[string]bool{}
	for _, w := range b.Connect {
		if w.From.IsNet() {
			used[w.From.Net] = true
		}
		if w.To.IsNet() {
			used[w.To.Net] = true
		}
	}
	var warnings []string
	for _, n := range b.Nets {
		if !used[n.Name] {
			warnings = append(warnings, fmt.Sprintf("%s:%d:%d: unused declared net %q", boardPath, n.Pos.Line, n.Pos.Column, n.Name))
		}
	}
	return warnings
}
