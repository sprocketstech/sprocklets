package emit

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Combined OSH Park + PCBWay fabrication rules. Normative values:
// sprocklets_spec/hardware/mechanical.md#fabrication-rules and #pcb-trace-classes in connector-and-bus.md.
// tools/sboardc/fab.kicad_dru is the editable copy; assets/fab.kicad_dru is the embedded fallback and must
// match it (TestEmbeddedFabRulesMatchRepoCopy).

//go:embed assets/fab.kicad_dru
var fabDesignRules []byte

// Board Setup > Constraints floors (mm), written into board.design_settings.rules.
var fabRuleFloors = map[string]float64{
	"min_clearance":             0.1524, // OSH 6 mil (PCBWay 0.127)
	"min_connection":            0.1524, // OSH minimum connection width
	"min_track_width":           0.1524, // OSH 6 mil (PCBWay 0.127)
	"min_via_diameter":          0.6,    // 0.3 drill (PCBWay) + 2 x 0.127 ring (OSH) = 0.554, rounded up
	"min_via_annular_width":     0.127,  // OSH 5 mil
	"min_through_hole_diameter": 0.254,  // OSH 10 mil (PCBWay vias 0.3 and pad holes 0.5 are in fab.kicad_dru)
	"min_hole_clearance":        0.254,  // PCBWay via-to-track 0.254 (OSH copper-to-hole 0.127)
	"min_hole_to_hole":          0.254,  // PCBWay same-net vias 0.254 (OSH 0.127); different nets 0.5 in .kicad_dru
	"min_copper_edge_clearance": 0.5,    // Sprocklets (PCBWay 0.3)
	"min_text_height":           0.8,    // PCBWay
	"min_text_thickness":        0.15,   // PCBWay (OSH 0.127)
}

// Net classes (connector-and-bus.md#pcb-trace-classes).
type fabNetClass struct {
	name      string
	priority  float64
	track     float64
	clearance float64
	viaDia    float64
	viaDrill  float64
	patterns  []string
}

var fabNetClasses = []fabNetClass{
	{name: "Default", priority: -1, track: 0.2, clearance: 0.2, viaDia: 0.6, viaDrill: 0.3},
	// +5VP: power-board +5V before the fuse. KiCad's power symbol for +3V3 is named +3.3V.
	{name: "2A", priority: 0, track: 1.34, clearance: 0.2, viaDia: 0.6, viaDrill: 0.3, patterns: []string{"+5V", "+5VP", "GND"}},
	{name: "1A", priority: 1, track: 0.51, clearance: 0.2, viaDia: 0.6, viaDrill: 0.3, patterns: []string{"+3V3", "+3.3V"}},
}

// FabDesignRules returns the rule file contents: tools/sboardc/fab.kicad_dru when present, else embedded.
func FabDesignRules(repoRoot string) []byte {
	if repoRoot != "" {
		if b, err := os.ReadFile(filepath.Join(repoRoot, "tools", "sboardc", "fab.kicad_dru")); err == nil && len(b) > 0 {
			return b
		}
	}
	return fabDesignRules
}

// WriteFabDesignRules writes <projectBase>.kicad_dru into projectDir.
func WriteFabDesignRules(projectDir, projectBase, repoRoot string) error {
	data := FabDesignRules(repoRoot)
	if len(data) == 0 {
		return fmt.Errorf("fab.kicad_dru is empty")
	}
	dst := filepath.Join(projectDir, projectBase+".kicad_dru")
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", dst, err)
	}
	fmt.Printf("wrote %s\n", dst)
	return nil
}

func objAt(m map[string]any, keys ...string) map[string]any {
	cur := m
	for _, k := range keys {
		next, ok := cur[k].(map[string]any)
		if !ok {
			next = map[string]any{}
			cur[k] = next
		}
		cur = next
	}
	return cur
}

// ApplyFabProjectSettings sets Board Setup constraint floors, track/via presets and net classes in a
// parsed .kicad_pro. Other settings, extra net classes and unrelated patterns are left alone.
func ApplyFabProjectSettings(doc map[string]any) {
	ds := objAt(doc, "board", "design_settings")
	rules := objAt(ds, "rules")
	for k, v := range fabRuleFloors {
		rules[k] = v
	}
	ds["track_widths"] = []any{0.0, 0.2, 0.51, 1.34} // first entry 0 = "use net class width"
	ds["via_dimensions"] = []any{
		map[string]any{"diameter": 0.0, "drill": 0.0}, // "use net class"
		map[string]any{"diameter": 0.6, "drill": 0.3},
	}
	if defs, ok := ds["defaults"].(map[string]any); ok {
		if v, ok := defs["silk_text_thickness"].(float64); !ok || v < 0.15 {
			defs["silk_text_thickness"] = 0.15
		}
		for _, k := range []string{"silk_text_size_h", "silk_text_size_v"} {
			if v, ok := defs[k].(float64); !ok || v < 0.8 {
				defs[k] = 1.0
			}
		}
	}

	ns := objAt(doc, "net_settings")
	classes, _ := ns["classes"].([]any)
	var template map[string]any
	for _, c := range classes {
		if m, ok := c.(map[string]any); ok && m["name"] == "Default" {
			template = m
		}
	}
	ours := map[string]bool{}
	for _, nc := range fabNetClasses {
		ours[nc.name] = true
	}
	var out []any
	for _, nc := range fabNetClasses {
		m := map[string]any{}
		for k, v := range template {
			m[k] = v
		}
		for _, c := range classes {
			if cm, ok := c.(map[string]any); ok && cm["name"] == nc.name {
				for k, v := range cm {
					m[k] = v
				}
			}
		}
		if _, ok := m["pcb_color"]; !ok {
			m["pcb_color"] = "rgba(0, 0, 0, 0.000)"
		}
		if _, ok := m["schematic_color"]; !ok {
			m["schematic_color"] = "rgba(0, 0, 0, 0.000)"
		}
		m["name"] = nc.name
		m["priority"] = nc.priority
		m["track_width"] = nc.track
		m["clearance"] = nc.clearance
		m["via_diameter"] = nc.viaDia
		m["via_drill"] = nc.viaDrill
		out = append(out, m)
	}
	for _, c := range classes {
		if cm, ok := c.(map[string]any); ok && !ours[fmt.Sprint(cm["name"])] {
			out = append(out, cm)
		}
	}
	ns["classes"] = out

	pats, _ := ns["netclass_patterns"].([]any)
	ourPattern := map[string]string{}
	for _, nc := range fabNetClasses {
		for _, p := range nc.patterns {
			ourPattern[p] = nc.name
		}
	}
	var keep []any
	for _, p := range pats {
		if pm, ok := p.(map[string]any); ok {
			if _, mine := ourPattern[fmt.Sprint(pm["pattern"])]; mine {
				continue
			}
		}
		keep = append(keep, p)
	}
	for _, nc := range fabNetClasses {
		for _, p := range nc.patterns {
			keep = append(keep, map[string]any{"netclass": nc.name, "pattern": p})
		}
	}
	ns["netclass_patterns"] = keep
}

// marshalProject writes JSON the way KiCad does (2-space indent, no HTML escaping, trailing newline),
// using the line ending style of the original file when there was one.
func marshalProject(doc map[string]any, original []byte) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	out := buf.Bytes()
	if bytes.Contains(original, []byte("\r\n")) {
		out = bytes.ReplaceAll(out, []byte("\n"), []byte("\r\n"))
	}
	return out, nil
}

// ApplyFabToProject updates one .kicad_pro in place and writes its .kicad_dru alongside.
func ApplyFabToProject(proPath, repoRoot string) error {
	data, err := os.ReadFile(proPath)
	if err != nil {
		return err
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("%s: %w", proPath, err)
	}
	ApplyFabProjectSettings(doc)
	out, err := marshalProject(doc, data)
	if err != nil {
		return err
	}
	if err := os.WriteFile(proPath, out, 0o644); err != nil {
		return err
	}
	base := strings.TrimSuffix(filepath.Base(proPath), ".kicad_pro")
	return WriteFabDesignRules(filepath.Dir(proPath), base, repoRoot)
}

// ApplyFabToTree applies ApplyFabToProject to every .kicad_pro under the given roots
// (skipping .pio/ and other dot directories). Returns the number of projects updated.
func ApplyFabToTree(repoRoot string, roots ...string) (int, error) {
	n := 0
	for _, root := range roots {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && p != root && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			if !d.IsDir() && strings.HasSuffix(p, ".kicad_pro") {
				if err := ApplyFabToProject(p, repoRoot); err != nil {
					return err
				}
				n++
			}
			return nil
		})
		if err != nil {
			return n, err
		}
	}
	return n, nil
}
