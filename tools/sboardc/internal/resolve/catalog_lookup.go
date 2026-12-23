package resolve

import (
	"fmt"
	"strings"

	"sprockets.tech/sprocklets/sboardc/internal/ast"
)

// CogBaseDesignators are provided by include cog_base.
var CogBaseDesignators = map[string]bool{
	"J1":  true,
	"J2":  true,
	"U1":  true,
	"C1":  true,
	"R10": true,
}

// PowerBaseDesignators are provided by include power_base.
var PowerBaseDesignators = map[string]bool{
	"J1": true,
}

// ControllerBaseDesignators are provided by include controller_base.
var ControllerBaseDesignators = map[string]bool{
	"J1": true,
	"J2": true,
}

// ControllerUSBBaseDesignators are provided by include controller_usb_base.
var ControllerUSBBaseDesignators = map[string]bool{
	"J2": true,
}

// StructurePassthroughDesignators are provided by include structure_passthrough.
var StructurePassthroughDesignators = map[string]bool{
	"J1": true,
	"J2": true,
}

// StructureTerminatorDesignators are provided by include structure_terminator.
var StructureTerminatorDesignators = map[string]bool{
	"J1": true,
}

// BaseDesignatorsFor returns schematic refs owned by a merged include fragment.
func BaseDesignatorsFor(includeName string) map[string]bool {
	switch includeName {
	case "cog_base":
		return CogBaseDesignators
	case "power_base":
		return PowerBaseDesignators
	case "controller_base":
		return ControllerBaseDesignators
	case "controller_usb_base":
		return ControllerUSBBaseDesignators
	case "structure_passthrough":
		return StructurePassthroughDesignators
	case "structure_terminator":
		return StructureTerminatorDesignators
	default:
		return nil
	}
}

// MergedBaseDesignators returns all base refs for a board's includes.
func MergedBaseDesignators(includes []string) map[string]bool {
	out := map[string]bool{}
	for _, inc := range includes {
		for ref := range BaseDesignatorsFor(inc) {
			out[ref] = true
		}
	}
	return out
}

// CogBaseNets are declared in cog_base.sboard.
var CogBaseNets = map[string]bool{
	"+5V": true, "+3V3": true, "GND": true,
	"SDA": true, "SCL": true, "CPGM": true, "CPGM_OUT": true,
	"MCU_PB3": true, "MCU_PB4": true,
}

// BaseNetsFor returns declared nets owned by a base fragment.
func BaseNetsFor(includeName string) map[string]bool {
	switch includeName {
	case "cog_base":
		return CogBaseNets
	case "power_base", "controller_base", "structure_passthrough":
		return map[string]bool{
			"+5V": true, "+3V3": true, "GND": true,
			"SDA": true, "SCL": true, "CPGM_OUT": true,
			"TX": true, "RX": true, "GPIO0": true, "RST": true, "ADC": true,
		}
	case "controller_usb_base":
		return map[string]bool{
			"+5V": true, "+3V3": true, "GND": true,
			"SDA": true, "SCL": true, "CPGM_OUT": true,
		}
	case "structure_terminator":
		return map[string]bool{
			"+5V": true, "+3V3": true, "GND": true,
			"SDA": true, "SCL": true, "CPGM": true,
		}
	default:
		return nil
	}
}

// MergedBaseNets returns all base nets for a board's includes.
func MergedBaseNets(includes []string) map[string]bool {
	out := map[string]bool{}
	for _, inc := range includes {
		for n := range BaseNetsFor(inc) {
			out[n] = true
		}
	}
	return out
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
