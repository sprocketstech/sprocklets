package bom

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"sprockets.tech/sprocklets/sboardc/internal/sch"
)

var (
	titleBlockTitleRe   = regexp.MustCompile(`\(title\s+"([^"]*)"`)
	titleBlockCompanyRe = regexp.MustCompile(`\(company\s+"([^"]*)"`)
	refNumRe            = regexp.MustCompile(`^([A-Za-z#]+)(\d+)$`)
)

// BoardInfo is printed in the BOM header.
type BoardInfo struct {
	Name    string
	Build   string
	Variant string
	Form    string
	Omit    []string // designators left unpopulated in this build
	Title   string
	Company string
}

// Line is one consolidated BOM row.
type Line struct {
	Item       int
	Qty        int
	References string
	Value      string
	Desc       string
	MFG        string
	MFGPart    string
	MouserPN   string
	PKG        string
	Footprint  string
	Type       string
}

type grouped struct {
	key  string
	refs []string
	inst sch.CompInst
}

// Collect reads placed components from a KiCad schematic and groups identical parts.
func Collect(schPath string, omit ...string) (BoardInfo, []Line, error) {
	data, err := os.ReadFile(schPath)
	if err != nil {
		return BoardInfo{}, nil, err
	}
	meta := parseTitleBlock(string(data))

	placed, err := sch.ReadPlacedComponents(schPath)
	if err != nil {
		return meta, nil, err
	}

	omitted := map[string]bool{}
	for _, ref := range omit {
		omitted[ref] = true
	}

	groups := map[string]*grouped{}
	for ref, inst := range placed {
		if ref == "" || strings.HasPrefix(ref, "#") {
			continue
		}
		if omitted[ref] || excludeFromBOM(inst) {
			continue
		}
		key := groupKey(inst)
		g, ok := groups[key]
		if !ok {
			g = &grouped{key: key, inst: inst}
			groups[key] = g
		}
		g.refs = append(g.refs, ref)
	}

	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	lines := make([]Line, 0, len(keys))
	item := 1
	for _, k := range keys {
		g := groups[k]
		sort.Slice(g.refs, func(i, j int) bool { return refLess(g.refs[i], g.refs[j]) })
		desc := field(g.inst, "DESC", "Description")
		if desc == "" {
			desc = g.inst.Value
		}
		lines = append(lines, Line{
			Item:       item,
			Qty:        len(g.refs),
			References: strings.Join(g.refs, ", "),
			Value:      g.inst.Value,
			Desc:       desc,
			MFG:        field(g.inst, "MFG", "Manufacturer"),
			MFGPart:    field(g.inst, "MFG_PART", "MPN"),
			MouserPN:   field(g.inst, "MOUSER_PN", "Mouser"),
			PKG:        field(g.inst, "PKG", "Package"),
			Footprint:  g.inst.Footprint,
			Type:       lineMountType(g.inst),
		})
		item++
	}
	return meta, lines, nil
}

func parseTitleBlock(src string) BoardInfo {
	info := BoardInfo{}
	if m := titleBlockTitleRe.FindStringSubmatch(src); len(m) >= 2 {
		info.Title = m[1]
	}
	if m := titleBlockCompanyRe.FindStringSubmatch(src); len(m) >= 2 {
		info.Company = m[1]
	}
	return info
}

func field(inst sch.CompInst, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(inst.Fields[k]); v != "" {
			return v
		}
	}
	return ""
}

func groupKey(inst sch.CompInst) string {
	if mpn := field(inst, "MFG_PART", "MPN"); mpn != "" {
		return "mpn:" + mpn
	}
	return "fp:" + inst.Footprint + "|val:" + inst.Value
}

func lineMountType(inst sch.CompInst) string {
	if m := field(inst, "MOUNT"); m != "" {
		return m
	}
	return inferMountType(inst)
}

func inferMountType(inst sch.CompInst) string {
	fp := strings.ToLower(inst.Footprint)
	pkg := strings.ToLower(field(inst, "PKG", "Package"))
	joined := fp + " " + pkg
	for _, hint := range []string{"_smd:", "r_0805", "r_0402", "soic", "sot-23", "sot_23"} {
		if strings.Contains(joined, hint) {
			return "SMD"
		}
	}
	for _, hint := range []string{"1776275", "to-92", "axial", "dip-", "_tht:", "samtec_"} {
		if strings.Contains(joined, hint) {
			return "thru-hole"
		}
	}
	return ""
}

func refLess(a, b string) bool {
	pa, na := splitRef(a)
	pb, nb := splitRef(b)
	if pa != pb {
		return pa < pb
	}
	return na < nb
}

func splitRef(ref string) (string, int) {
	m := refNumRe.FindStringSubmatch(ref)
	if len(m) != 3 {
		return ref, 0
	}
	n, _ := strconv.Atoi(m[2])
	return m[1], n
}

// SchematicPath resolves the schematic for a build target.
func SchematicPath(boardDir, board, buildName string) string {
	base := board
	if buildName != "tht" {
		base = board + "-" + buildName
	}
	schName := base + ".kicad_sch"
	if buildName == "tht" {
		return fmt.Sprintf("%s/%s", boardDir, schName)
	}
	return fmt.Sprintf("%s/%s/%s", boardDir, buildName, schName)
}
