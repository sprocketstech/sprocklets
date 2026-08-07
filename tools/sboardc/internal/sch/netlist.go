package sch

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Netlist is a parsed KiCad eeschema netlist export.
type Netlist struct {
	Components map[string]CompInst
	LibPins    map[string]map[string]string // "Device:R" -> pin num -> pin name
	Nets       []Net
}

type CompInst struct {
	Ref       string
	Value     string
	Footprint string
	Lib       string
	LibID     string // schematic lib_id (e.g. Device:R)
	Part      string
	InBOM     bool // false when (in_bom no) in schematic
	Fields    map[string]string
}

type Net struct {
	Name  string
	Nodes []NetNode
}

type NetNode struct {
	Ref string
	Pin string
}

// ExportNetlist runs kicad-cli sch export netlist.
func ExportNetlist(schPath, outPath string) error {
	cmd := exec.Command("kicad-cli", "sch", "export", "netlist", schPath, "-o", outPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("kicad-cli sch export netlist: %v: %s", err, out)
	}
	return nil
}

// ParseNetlistFile reads a KiCad netlist file.
func ParseNetlistFile(path string) (*Netlist, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseNetlist(data)
}

// ParseNetlist parses KiCad netlist bytes.
func ParseNetlist(data []byte) (*Netlist, error) {
	root, err := Parse(data)
	if err != nil {
		return nil, err
	}
	export := root
	if len(root.List) == 0 || root.List[0].Atom != "export" {
		var ok bool
		export, ok = root.find("export")
		if !ok || len(export.List) == 0 {
			return nil, fmt.Errorf("not a KiCad netlist")
		}
	}
	nl := &Netlist{
		Components: map[string]CompInst{},
		LibPins:    map[string]map[string]string{},
	}
	comps, ok := export.find("components")
	if !ok {
		return nil, fmt.Errorf("netlist missing components")
	}
	for _, comp := range comps.children("comp") {
		ref := fieldAtom(comp, "ref")
		if ref == "" || strings.HasPrefix(ref, "#") {
			continue
		}
		inst := CompInst{Ref: ref, Value: fieldAtom(comp, "value"), Fields: map[string]string{}}
		if fp, ok := comp.find("footprint"); ok && len(fp.List) >= 2 {
			inst.Footprint = fp.List[1].Atom
		}
		for _, f := range comp.children("property") {
			if len(f.List) >= 3 {
				inst.Fields[f.atom(1)] = f.atom(2)
			}
		}
		for _, f := range comp.children("fields") {
			for _, fld := range f.children("field") {
				if len(fld.List) >= 3 {
					inst.Fields[fld.atom(1)] = fld.atom(2)
				}
			}
		}
		if ls, ok := comp.find("libsource"); ok {
			inst.Lib = fieldAtom(ls, "lib")
			if inst.Lib == "" {
				inst.Lib = ls.atom(1)
			}
			inst.Part = fieldAtom(ls, "part")
			if inst.Part == "" {
				inst.Part = ls.atom(2)
			}
		}
		if inst.Footprint == "" {
			inst.Footprint = inst.Fields["Footprint"]
		}
		nl.Components[ref] = inst
	}
	libparts, ok := export.find("libparts")
	if ok {
		for _, lp := range libparts.children("libpart") {
		lib := lp.atom(1)
		part := lp.atom(2)
		key := lib + ":" + part
		pins := map[string]string{}
		if pinsNode, ok := lp.find("pins"); ok {
			for _, p := range pinsNode.children("pin") {
				num := fieldAtom(p, "num")
				name := fieldAtom(p, "name")
				if num != "" {
					pins[num] = name
				}
			}
		}
		nl.LibPins[key] = pins
		}
	}
	netsNode, ok := export.find("nets")
	if !ok {
		return nl, nil
	}
	for _, net := range netsNode.children("net") {
		name := strings.TrimPrefix(fieldAtom(net, "name"), "/")
		if name == "" {
			continue
		}
		if strings.HasPrefix(name, "unconnected") {
			continue
		}
		var nodes []NetNode
		for _, node := range net.children("node") {
			nodes = append(nodes, NetNode{Ref: fieldAtom(node, "ref"), Pin: fieldAtom(node, "pin")})
		}
		if len(nodes) > 0 {
			nl.Nets = append(nl.Nets, Net{Name: name, Nodes: nodes})
		}
	}
	for _, net := range nl.Nets {
		for _, node := range net.Nodes {
			if node.Ref == "" || strings.HasPrefix(node.Ref, "#") {
				continue
			}
			if _, ok := nl.Components[node.Ref]; !ok {
				nl.Components[node.Ref] = CompInst{Ref: node.Ref, Fields: map[string]string{}}
			}
		}
	}
	return nl, nil
}

// TempNetlist exports and parses a schematic netlist.
func TempNetlist(schPath string) (*Netlist, string, error) {
	dir := filepath.Dir(schPath)
	tmp := filepath.Join(dir, ".sboardc-netlist.tmp")
	if err := ExportNetlist(schPath, tmp); err != nil {
		return nil, "", err
	}
	nl, err := ParseNetlistFile(tmp)
	_ = os.Remove(tmp)
	return nl, tmp, err
}

func fieldAtom(n Node, tag string) string {
	for _, c := range n.List {
		if len(c.List) > 0 && c.List[0].Atom == tag && len(c.List) >= 2 {
			return c.List[1].Atom
		}
	}
	return ""
}
