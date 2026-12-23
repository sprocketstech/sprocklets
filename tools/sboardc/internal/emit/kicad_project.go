package emit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// VariantProjectDir is the directory holding a variant's .kicad_pro/.kicad_sch/.kicad_pcb.
// tht stays in the board root; other builds go in <boardDir>/<buildName>/.
func VariantProjectDir(boardDir, buildName string) string {
	if buildName == "tht" {
		return boardDir
	}
	return filepath.Join(boardDir, buildName)
}

// VariantProjectBase returns the KiCad project basename (no extension).
// KiCad requires matching basenames for .kicad_pro, .kicad_sch, and .kicad_pcb.
func VariantProjectBase(board, buildName string) string {
	if buildName == "tht" {
		return board
	}
	return board + "-" + buildName
}

// WriteVariantKiCadProject writes or updates a per-variant .kicad_pro linked to schFile.
// variantDir holds the project trio; templateBoardDir is the board root (tht .kicad_pro template).
func WriteVariantKiCadProject(variantDir, templateBoardDir, board, buildName, schFile, sheetUUID string) error {
	base := VariantProjectBase(board, buildName)
	proFile := base + ".kicad_pro"
	proPath := filepath.Join(variantDir, proFile)

	doc, err := loadProjectTemplate(templateBoardDir, board)
	if err != nil {
		return err
	}
	sheetName := strings.TrimSuffix(schFile, ".kicad_sch")
	applyProjectLinks(doc, proFile, schFile, sheetName, sheetUUID)
	ApplyFabProjectSettings(doc)

	original, _ := os.ReadFile(proPath)
	out, err := marshalProject(doc, original)
	if err != nil {
		return err
	}
	return os.WriteFile(proPath, out, 0o644)
}

func loadProjectTemplate(boardDir, board string) (map[string]any, error) {
	templatePath := filepath.Join(boardDir, board+".kicad_pro")
	if data, err := os.ReadFile(templatePath); err == nil {
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err == nil {
			return doc, nil
		}
	}
	return defaultProjectDoc(), nil
}

func applyProjectLinks(doc map[string]any, proFile, schFile, sheetName, sheetUUID string) {
	meta, _ := doc["meta"].(map[string]any)
	if meta == nil {
		meta = map[string]any{}
		doc["meta"] = meta
	}
	meta["filename"] = proFile
	if _, ok := meta["version"]; !ok {
		meta["version"] = 3
	}

	schematic, _ := doc["schematic"].(map[string]any)
	if schematic == nil {
		schematic = map[string]any{}
		doc["schematic"] = schematic
	}
	schematic["top_level_sheets"] = []map[string]any{{
		"filename": schFile,
		"name":     sheetName,
		"uuid":     sheetUUID,
	}}
	if _, ok := schematic["net_format_name"]; !ok {
		schematic["net_format_name"] = "Pcbnew"
	}

	doc["sheets"] = [][]string{{sheetUUID, sheetName}}
}

func defaultProjectDoc() map[string]any {
	return map[string]any{
		"board": map[string]any{
			"design_settings": map[string]any{
				"defaults": map[string]any{},
				"rules":    map[string]any{},
			},
		},
		"boards": []any{},
		"meta": map[string]any{
			"version": 3,
		},
		"net_settings": map[string]any{
			"classes": []map[string]any{{
				"name":         "Default",
				"track_width":  0.25,
				"via_diameter": 0.8,
				"via_drill":    0.4,
			}},
		},
		"pcbnew": map[string]any{
			"last_paths": map[string]any{
				"idf":          "",
				"netlist":      "",
				"plot":         "",
				"specctra_dsn": "",
				"vrml":         "",
			},
			"page_layout_descr_file": "",
		},
		"schematic": map[string]any{
			"annotate_start_num": 0,
			"drawing": map[string]any{
				"default_line_thickness": 6.0,
				"default_text_size":      50.0,
			},
			"legacy_lib_dir":  "",
			"legacy_lib_list": []any{},
			"meta": map[string]any{
				"version": 1,
			},
			"net_format_name":       "Pcbnew",
			"page_layout_descr_file": "",
			"plot_directory":        "",
			"spice_save_all_currents": false,
			"spice_external_command":  "spice \"%I\"",
			"subpart_first_id":        65,
			"subpart_id_separator":    0,
		},
		"text_variables": map[string]any{},
	}
}
