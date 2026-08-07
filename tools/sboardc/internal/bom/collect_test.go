package bom

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

const miniSch = `(kicad_sch
	(title_block
		(title "TEST-BOARD (tht)")
		(company "Sprockets Technology")
	)
	(symbol
		(lib_id "Device:R")
		(property "Reference" "R1")
		(property "Value" "10k")
		(property "Footprint" "R_0805")
		(property "MFG" "YAGEO")
		(property "MFG_PART" "RC0805FR-0710KL")
		(property "MOUSER_PN" "603-RC0805FR-0710KL")
		(property "DESC" "Resistor 10k")
		(property "PKG" "0805")
	)
	(symbol
		(lib_id "Device:R")
		(property "Reference" "R2")
		(property "Value" "10k")
		(property "Footprint" "R_0805")
		(property "MFG" "YAGEO")
		(property "MFG_PART" "RC0805FR-0710KL")
		(property "MOUSER_PN" "603-RC0805FR-0710KL")
		(property "DESC" "Resistor 10k")
		(property "PKG" "0805")
	)
	(symbol
		(lib_id "Device:C")
		(property "Reference" "C1")
		(property "Value" "100n")
		(property "Footprint" "C_0805")
		(property "MFG_PART" "CL10B104KB8NNNC")
	)
	(symbol
		(lib_id "power:GND")
		(property "Reference" "#PWR01")
		(property "Value" "GND")
	)
	(symbol
		(lib_id "Device:R")
		(dnp yes)
		(property "Reference" "R99")
		(property "Value" "DNP")
		(property "MFG_PART" "DNP-RES")
	)
)`

func TestCollectGroupsByMPN(t *testing.T) {
	dir := t.TempDir()
	sch := filepath.Join(dir, "test.kicad_sch")
	if err := os.WriteFile(sch, []byte(miniSch), 0o644); err != nil {
		t.Fatal(err)
	}
	meta, lines, err := Collect(sch)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Title != "TEST-BOARD (tht)" {
		t.Fatalf("title: got %q", meta.Title)
	}
	if meta.Company != "Sprockets Technology" {
		t.Fatalf("company: got %q", meta.Company)
	}
	if len(lines) != 2 {
		t.Fatalf("expected 2 BOM lines, got %d", len(lines))
	}
	var resLine *Line
	for i := range lines {
		if lines[i].MFGPart == "RC0805FR-0710KL" {
			resLine = &lines[i]
			break
		}
	}
	if resLine == nil {
		t.Fatal("missing resistor line")
	}
	if resLine.Qty != 2 || resLine.References != "R1, R2" {
		t.Fatalf("resistor line: qty=%d refs=%q", resLine.Qty, resLine.References)
	}
}

func TestWriteXLSX(t *testing.T) {
	dir := t.TempDir()
	sch := filepath.Join(dir, "test.kicad_sch")
	out := filepath.Join(dir, "test.bom.xlsx")
	if err := os.WriteFile(sch, []byte(miniSch), 0o644); err != nil {
		t.Fatal(err)
	}
	info := BoardInfo{Name: "TEST-BOARD", Build: "tht", Form: "1su_wtiny"}
	if err := WriteForBuild(sch, out, info); err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenFile(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	val, err := f.GetCellValue(sheet, "B1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(val, "TEST-BOARD") || !strings.Contains(val, "BOM") {
		t.Fatalf("B1 title: got %q", val)
	}
	rows, err := f.GetRows(sheet)
	if err != nil {
		t.Fatal(err)
	}
	foundQty2 := false
	for _, row := range rows {
		if len(row) > 2 && row[2] == "2" && strings.Contains(row[1], "R1") {
			foundQty2 = true
			break
		}
	}
	if !foundQty2 {
		t.Fatal("expected grouped resistor row with qty 2")
	}
}
