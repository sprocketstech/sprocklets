package bom

import (
	"strings"

	"sprockets.tech/sprocklets/sboardc/internal/sch"
)

// excludeFromBOM reports whether a placed symbol should be omitted from the BOM.
//
// Rules (in order):
//   - KiCad (in_bom no) or DNP
//   - Mounting holes (footprint/lib_id patterns)
//   - PCB logo / graphic parts (footprint, lib_id, value, or MFG_PART)
func excludeFromBOM(inst sch.CompInst) bool {
	if !inst.InBOM {
		return true
	}
	if strings.EqualFold(inst.Fields["DNP"], "yes") {
		return true
	}

	fp := strings.ToLower(inst.Footprint)
	lib := strings.ToLower(inst.LibID)
	val := strings.ToLower(strings.TrimSpace(inst.Value))
	mpn := strings.ToLower(field(inst, "MFG_PART"))

	if isMountingHole(fp, lib) {
		return true
	}
	if isGraphicPart(fp, lib, val, mpn) {
		return true
	}
	return false
}

func isMountingHole(footprint, libID string) bool {
	if strings.Contains(libID, "mountinghole") {
		return true
	}
	if strings.Contains(footprint, "mountinghole") {
		return true
	}
	if strings.Contains(footprint, "mounting_hole") {
		return true
	}
	return false
}

func isGraphicPart(footprint, libID, value, mpn string) bool {
	if strings.Contains(footprint, "logo") {
		return true
	}
	if strings.HasSuffix(libID, ":logo") || libID == "sprocklets:logo" {
		return true
	}
	if value == "logo" || mpn == "logo" {
		return true
	}
	return false
}
