package bom

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

const (
	sheet            = "BOM"
	colorHeaderBG    = "003762"
	colorHeaderFG    = "F4F4F4"
	colorColHeaderBG = "2F80ED"
	headerRows       = 3
	colCount         = 8
)

var tableHeaders = []string{
	"Item #", "*Ref Des", "*Qty", "Manufacturer", "*Mfg Part #",
	"Description / Value", "*Package", "Type",
}

// WriteXLSX writes a formatted BOM spreadsheet.
func WriteXLSX(path string, info BoardInfo, lines []Line) error {
	mountType := mountTypeForBuild(info.Build)
	for i := range lines {
		if lines[i].Type == "" && mountType != "" {
			lines[i].Type = mountType
		}
	}

	f := excelize.NewFile()
	defer f.Close()

	idx, err := f.NewSheet(sheet)
	if err != nil {
		return err
	}
	f.SetActiveSheet(idx)
	_ = f.DeleteSheet("Sheet1")

	headerBandStyle, err := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Color: []string{colorHeaderBG}, Pattern: 1},
	})
	if err != nil {
		return err
	}
	titleStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 16, Color: colorHeaderFG},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{colorHeaderBG}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		return err
	}
	colHeaderStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{colorColHeaderBG}, Pattern: 1},
		Border: []excelize.Border{
			{Type: "left", Color: "D9D9D9", Style: 1},
			{Type: "right", Color: "D9D9D9", Style: 1},
			{Type: "top", Color: "D9D9D9", Style: 1},
			{Type: "bottom", Color: "D9D9D9", Style: 1},
		},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	if err != nil {
		return err
	}
	cellBorder, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "D9D9D9", Style: 1},
			{Type: "right", Color: "D9D9D9", Style: 1},
			{Type: "top", Color: "D9D9D9", Style: 1},
			{Type: "bottom", Color: "D9D9D9", Style: 1},
		},
		Alignment: &excelize.Alignment{Vertical: "top", WrapText: true},
	})
	if err != nil {
		return err
	}

	lastCol, _ := excelize.ColumnNumberToName(colCount)
	if err := writeHeaderBand(f, sheet, info, lines, headerBandStyle, titleStyle, lastCol); err != nil {
		return err
	}

	headerRow := headerRows + 2
	for col, h := range tableHeaders {
		if err := setCell(f, sheet, headerRow, col+1, h, colHeaderStyle); err != nil {
			return err
		}
	}

	dataRow := headerRow + 1
	for _, line := range lines {
		vals := []any{
			line.Item, line.References, line.Qty, line.MFG, line.MFGPart,
			line.Desc, line.PKG, line.Type,
		}
		for col, v := range vals {
			if err := setCell(f, sheet, dataRow, col+1, v, cellBorder); err != nil {
				return err
			}
		}
		dataRow++
	}

	widths := map[int]float64{
		1: 7, 2: 20, 3: 6, 4: 16, 5: 22, 6: 36, 7: 12, 8: 10,
	}
	for col, w := range widths {
		colName, _ := excelize.ColumnNumberToName(col)
		_ = f.SetColWidth(sheet, colName, colName, w)
	}
	_ = f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		Split:       false,
		XSplit:      0,
		YSplit:      headerRow,
		TopLeftCell: fmt.Sprintf("A%d", headerRow+1),
		ActivePane:  "bottomLeft",
	})

	return f.SaveAs(path)
}

func writeHeaderBand(f *excelize.File, sheet string, info BoardInfo, lines []Line, bandStyle, titleStyle int, lastCol string) error {
	for row := 1; row <= headerRows; row++ {
		if err := f.SetRowHeight(sheet, row, 28); err != nil {
			return err
		}
	}
	if err := f.MergeCell(sheet, "A1", "A"+fmt.Sprint(headerRows)); err != nil {
		return err
	}
	if err := f.MergeCell(sheet, "B1", lastCol+fmt.Sprint(headerRows)); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A1", lastCol+fmt.Sprint(headerRows), bandStyle); err != nil {
		return err
	}

	if len(logoPNG) > 0 {
		if err := f.AddPictureFromBytes(sheet, "A1", &excelize.Picture{
			Extension: ".png",
			File:      logoPNG,
			Format: &excelize.GraphicOptions{
				ScaleX:          0.12,
				ScaleY:          0.12,
				Positioning:     "oneCell",
				OffsetX:         8,
				OffsetY:         4,
				LockAspectRatio: true,
			},
		}); err != nil {
			return err
		}
	}

	title := bomTitle(info, lines)
	if err := setCell(f, sheet, 1, 2, title, titleStyle); err != nil {
		return err
	}
	return f.SetCellStyle(sheet, "B1", lastCol+fmt.Sprint(headerRows), titleStyle)
}

func bomTitle(info BoardInfo, lines []Line) string {
	name := info.Name
	if name == "" {
		name = info.Title
	}
	build := info.Build
	if build != "" && build != "tht" {
		name = fmt.Sprintf("%s %s", name, build)
	} else if info.Title != "" && !strings.Contains(strings.ToLower(info.Title), strings.ToLower(name)) {
		name = info.Title
	}
	pcs := 0
	for _, line := range lines {
		pcs += line.Qty
	}
	if pcs > 0 {
		return fmt.Sprintf("%s BOM — %d placements", name, pcs)
	}
	return fmt.Sprintf("%s BOM", name)
}

func mountTypeForBuild(build string) string {
	if build == "tht" || strings.Contains(build, "tht") {
		return "thru-hole"
	}
	if strings.HasPrefix(build, "smt") || strings.Contains(build, "smt") {
		return "SMD"
	}
	return ""
}

// WriteForBuild collects from the schematic and writes the BOM xlsx next to it.
func WriteForBuild(schPath, xlsxPath string, info BoardInfo) error {
	meta, lines, err := Collect(schPath, info.Omit...)
	if err != nil {
		return err
	}
	if info.Title == "" {
		info.Title = meta.Title
	}
	if info.Company == "" {
		info.Company = meta.Company
	}
	return WriteXLSX(xlsxPath, info, lines)
}

func setCell(f *excelize.File, sheet string, row, col int, value any, styleID int) error {
	cell, err := excelize.CoordinatesToCellName(col, row)
	if err != nil {
		return err
	}
	if err := f.SetCellValue(sheet, cell, value); err != nil {
		return err
	}
	if styleID != 0 {
		return f.SetCellStyle(sheet, cell, cell, styleID)
	}
	return nil
}
