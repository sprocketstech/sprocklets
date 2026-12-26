package extract

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"sprockets.tech/sprocklets/sboardc/internal/ast"
	"sprockets.tech/sprocklets/sboardc/internal/parser"
	"sprockets.tech/sprocklets/sboardc/internal/resolve"
	"sprockets.tech/sprocklets/sboardc/internal/sch"
)

// Options configures schematic → .sboard extraction.
type Options struct {
	SchPath    string
	OutPath    string
	BoardName  string
	Form       string
	Firmware   string
	BuildLines []string
	RepoRoot   string
}

// UpdateSboard extracts schematic connectivity into the board .sboard (delta only),
// preserving form, firmware, and build blocks from the existing file.
func UpdateSboard(boardPath, baseSch, repoRoot string) error {
	opts := Options{
		SchPath:  baseSch,
		OutPath:  boardPath,
		RepoRoot: repoRoot,
	}
	MergePreserved(boardPath, &opts)
	return fromSchematic(opts)
}

func fromSchematic(opts Options) error {
	nl, _, err := sch.TempNetlist(opts.SchPath)
	if err != nil {
		return err
	}
	roots := []string{
		filepath.Join(opts.RepoRoot, "components"),
		filepath.Join(opts.RepoRoot, "lib"),
	}
	cat, err := resolve.LoadCatalog(roots...)
	if err != nil {
		return err
	}

	boardName := opts.BoardName
	if boardName == "" {
		boardName = strings.TrimSuffix(filepath.Base(opts.SchPath), ".kicad_sch")
	}

	preserved := loadPreservedComponents(opts.OutPath)
	preservedIncludes := loadPreservedIncludes(opts.OutPath)
	baseRefs := resolve.MergedBaseDesignators(preservedIncludes)
	baseNets := resolve.MergedBaseNets(preservedIncludes)
	if len(baseRefs) == 0 {
		baseRefs = resolve.CogBaseDesignators
		baseNets = resolve.CogBaseNets
	}
	placed, _ := sch.ReadPlacedComponents(opts.SchPath)

	refsOnSch := map[string]sch.CompInst{}
	for ref, inst := range nl.Components {
		refsOnSch[ref] = inst
	}
	for ref, inst := range placed {
		if prev, ok := refsOnSch[ref]; ok {
			refsOnSch[ref] = mergeCompInst(prev, inst)
		} else {
			refsOnSch[ref] = inst
		}
	}
	for _, net := range nl.Nets {
		for _, node := range net.Nodes {
			if _, ok := refsOnSch[node.Ref]; !ok {
				if inst, ok := placed[node.Ref]; ok {
					refsOnSch[node.Ref] = inst
				}
			}
		}
	}

	deltaRefs := map[string]string{}
	for ref, inst := range refsOnSch {
		if baseRefs[ref] {
			continue
		}
		partName, err := cat.LookupPart(inst.Value, inst.Footprint, inst.Fields["MFG_PART"])
		if err != nil {
			if p, ok := preserved[ref]; ok {
				partName = p
			} else {
				fmt.Fprintf(os.Stderr, "warning: %s: skipping unmapped component: %v\n", ref, err)
				continue
			}
		}
		if part := cat.Components[partName]; part != nil && part.Kind == "graphic" {
			continue
		}
		deltaRefs[ref] = partName
	}

	declNets := map[string]bool{}
	var wires []string

	for _, net := range nl.Nets {
		if !validNetName(net.Name) {
			continue
		}
		var deltaNodes []struct{ ref, pin string }
		hasBase := false
		for _, node := range net.Nodes {
			if baseRefs[node.Ref] {
				hasBase = true
				continue
			}
			if _, ok := deltaRefs[node.Ref]; !ok {
				continue
			}
			part := cat.Components[deltaRefs[node.Ref]]
			pin, err := resolve.LogicalPin(part, node.Pin)
			if err != nil {
				return fmt.Errorf("net %s %s.%s: %w", net.Name, node.Ref, node.Pin, err)
			}
			deltaNodes = append(deltaNodes, struct{ ref, pin string }{node.Ref, pin})
		}
		if len(deltaNodes) == 0 {
			continue
		}
		netName := net.Name
		useNet := hasBase || baseNets[netName] || len(deltaNodes) > 1
		if useNet && !baseNets[netName] {
			declNets[netName] = true
		}
		for _, dn := range deltaNodes {
			if useNet {
				wires = append(wires, fmt.Sprintf("        %s.%s -> net %s", dn.ref, dn.pin, netName))
			}
		}
	}

	refs := make([]string, 0, len(deltaRefs))
	for r := range deltaRefs {
		refs = append(refs, r)
	}
	sort.Strings(refs)

	nets := make([]string, 0, len(declNets))
	for n := range declNets {
		nets = append(nets, n)
	}
	sort.Strings(nets)
	sort.Strings(wires)

	if len(wires) == 0 {
		preservedNets, preservedWires := loadPreservedConnectivity(opts.OutPath)
		if len(preservedWires) > 0 {
			for n := range preservedNets {
				declNets[n] = true
			}
			wires = preservedWires
			nets = make([]string, 0, len(declNets))
			for n := range declNets {
				nets = append(nets, n)
			}
			sort.Strings(nets)
		}
	}

	form := opts.Form
	if form == "" && strings.HasPrefix(boardName, "G-") {
		form = "2su_wtiny"
	}
	fw := opts.Firmware
	passive := len(preservedIncludes) > 0 && preservedIncludes[0] == "structure_passthrough"
	if fw == "" && strings.HasPrefix(boardName, "G-") && !passive {
		fw = fmt.Sprintf("firmware/%s.sprk", boardName)
	}
	builds := opts.BuildLines
	if len(builds) == 0 {
		builds = []string{
			"    build tht { variant tht }",
			"    build smt_0805 { variant smt_0805 }",
		}
	}

	var b strings.Builder
	includeLine := "    include cog_base\n\n"
	if len(preservedIncludes) > 0 {
		includeLine = fmt.Sprintf("    include %s\n\n", preservedIncludes[0])
	}
	b.WriteString(fmt.Sprintf("board %s {\n", boardName))
	if form != "" {
		b.WriteString(fmt.Sprintf("    form %s\n", form))
	}
	b.WriteString(includeLine)
	if len(nets) > 0 {
		b.WriteString("    nets {\n")
		for _, n := range nets {
			b.WriteString(fmt.Sprintf("        %s\n", n))
		}
		b.WriteString("    }\n\n")
	}
	b.WriteString("    components {\n")
	for _, r := range refs {
		b.WriteString(fmt.Sprintf("        %s : %s\n", r, deltaRefs[r]))
	}
	b.WriteString("    }\n\n")
	b.WriteString("    connect {\n")
	for _, w := range wires {
		b.WriteString(w + "\n")
	}
	b.WriteString("    }\n\n")
	if fw != "" {
		b.WriteString(fmt.Sprintf("    firmware sprk %q\n\n", fw))
	}
	for _, line := range builds {
		b.WriteString(line + "\n")
	}
	b.WriteString("}\n")

	return os.WriteFile(opts.OutPath, []byte(b.String()), 0o644)
}

func loadPreservedIncludes(sboardPath string) []string {
	f, err := parseSboardFile(sboardPath)
	if err != nil || f.Board == nil {
		return nil
	}
	return append([]string(nil), f.Board.Includes...)
}

func loadPreservedComponents(sboardPath string) map[string]string {
	out := map[string]string{}
	f, err := parseSboardFile(sboardPath)
	if err != nil || f.Board == nil {
		return out
	}
	for _, inst := range f.Board.Components {
		out[inst.Designator] = inst.PartType
	}
	return out
}

func mergeCompInst(netlist, schematic sch.CompInst) sch.CompInst {
	out := netlist
	if out.Value == "" {
		out.Value = schematic.Value
	}
	if out.Footprint == "" {
		out.Footprint = schematic.Footprint
	}
	if out.Fields == nil {
		out.Fields = map[string]string{}
	}
	if out.Fields["MFG_PART"] == "" && schematic.Fields["MFG_PART"] != "" {
		out.Fields["MFG_PART"] = schematic.Fields["MFG_PART"]
	}
	return out
}

func validNetName(name string) bool {
	if name == "" || strings.HasPrefix(name, "Net-(") {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9':
		case r == '_', r == '+', r == '-':
		default:
			return false
		}
	}
	return true
}

func loadPreservedConnectivity(sboardPath string) (map[string]bool, []string) {
	nets := map[string]bool{}
	f, err := parseSboardFile(sboardPath)
	if err != nil || f.Board == nil {
		return nets, nil
	}
	for _, n := range f.Board.Nets {
		nets[n.Name] = true
	}
	var wires []string
	for _, w := range f.Board.Connect {
		line := formatWire(w)
		if line != "" {
			wires = append(wires, line)
		}
	}
	return nets, wires
}

func formatWire(w *ast.Wire) string {
	if w == nil {
		return ""
	}
	from := formatEndpoint(w.From)
	to := formatEndpoint(w.To)
	if from == "" || to == "" {
		return ""
	}
	return fmt.Sprintf("        %s -> %s", from, to)
}

func formatEndpoint(e ast.Endpoint) string {
	if e.IsNet() {
		return "net " + e.Net
	}
	if e.Designator != "" && e.Pin != "" {
		return e.Designator + "." + e.Pin
	}
	return ""
}

// MergePreserved reads an existing .sboard for form/firmware/build overrides.
func MergePreserved(existingPath string, opts *Options) {
	if existingPath == "" {
		return
	}
	f, err := parseSboardFile(existingPath)
	if err != nil || f.Board == nil {
		return
	}
	b := f.Board
	if opts.Form == "" && b.Form != "" {
		opts.Form = b.Form
	}
	if opts.Firmware == "" && b.Firmware != nil {
		opts.Firmware = b.Firmware.Path
	}
	if len(opts.BuildLines) == 0 && len(b.Builds) > 0 {
		for _, build := range b.Builds {
			opts.BuildLines = append(opts.BuildLines,
				formatBuild(build))
		}
	}
}

func formatBuild(build *ast.BuildStmt) string {
	omit := ""
	if len(build.Omit) > 0 {
		omit = " omit " + strings.Join(build.Omit, " ")
	}
	unpublished := ""
	if build.Unpublished {
		unpublished = " unpublished"
	}
	return fmt.Sprintf("    build %s { variant %s%s%s }", build.Name, build.Variant, omit, unpublished)
}

func parseSboardFile(path string) (*ast.File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parser.Parse(path, string(data))
}
