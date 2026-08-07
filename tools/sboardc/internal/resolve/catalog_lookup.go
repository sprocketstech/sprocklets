package resolve

import (
	"fmt"
	"strings"

	"sprockets.tech/sprocklets/sboardc/internal/ast"
)

// CogBaseDesignators are provided by include cog_base.
var CogBaseDesignators = map[string]bool{
	"J1": true,
	"J2": true,
	"U1": true,
}

// CogBaseNets are declared in cog_base.sboard.
var CogBaseNets = map[string]bool{
	"+5V": true, "+3V3": true, "GND": true,
	"SDA": true, "SCL": true, "CPGM": true, "CPGM_OUT": true,
	"MCU_PB3": true, "MCU_PB4": true,
}

// LookupPart resolves a schematic component to a catalog .part name.
func (cat *Catalog) LookupPart(instValue, footprint, mfgPart string) (string, error) {
	v := strings.TrimSpace(instValue)
	mpn := strings.TrimSpace(mfgPart)
	fp := strings.TrimSpace(footprint)

	if v != "" {
		if _, ok := cat.Components[v]; ok {
			return v, nil
		}
		for name, c := range cat.Components {
			if c.Value == v {
				return name, nil
			}
		}
	}
	if mpn != "" {
		for name, c := range cat.Components {
			for _, variant := range c.Variants {
				if strings.EqualFold(variant.Fields["mfg_part"], mpn) {
					return name, nil
				}
			}
		}
	}
	if fp != "" {
		for name, c := range cat.Components {
			for _, variant := range c.Variants {
				if variant.Fields["footprint"] == fp {
					return name, nil
				}
			}
		}
	}
	return "", fmt.Errorf("no catalog part for value=%q footprint=%q mfg_part=%q", instValue, footprint, mfgPart)
}

// LogicalPin maps a KiCad pad/pin number to a .part pin name (DSL pin).
func LogicalPin(part *ast.Component, kicadPin string) (string, error) {
	k := strings.TrimSpace(kicadPin)
	kAlt := strings.TrimLeft(k, "0")
	for _, p := range part.Pins {
		pn := strings.TrimLeft(p.Number, "0")
		if p.Number == k || p.Name == k || pn == kAlt || pn == k {
			return p.Name, nil
		}
	}
	switch strings.ToUpper(k) {
	case "B":
		return "BASE", nil
	case "E":
		return "EMITTER", nil
	case "C":
		return "COLLECTOR", nil
	}
	return "", fmt.Errorf("part %q: unknown pin %q", part.Name, kicadPin)
}
