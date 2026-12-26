package emit

import (
	"crypto/sha1"
	"fmt"
	"maps"
	"os"
	"regexp"
	"strings"

	"sprockets.tech/sprocklets/sboardc/internal/ast"
	"sprockets.tech/sprocklets/sboardc/internal/resolve"
)

// symRefRe matches KiCad instance reference in (instances ... (reference "R1")).
var symRefRe = regexp.MustCompile(`\(reference\s+"([^"]+)"\)`)

// symReferencePropRe matches placed symbol (property "Reference" "R1").
var symReferencePropRe = regexp.MustCompile(`\(property\s+"Reference"\s+"([^"]+)"`)

// SyncTHTBOM updates MFG/MFG_PART/MOUSER_PN/DESC/PKG on the tht base schematic
// from the part catalog. Footprints, symbols, values, and wiring are untouched.
func SyncTHTBOM(baseSch string, prog *resolve.Program, variant string) error {
	data, err := os.ReadFile(baseSch)
	if err != nil {
		return err
	}
	out := patchBOMFields(string(data), prog, variant)
	return os.WriteFile(baseSch, []byte(out), 0o644)
}

// PatchSchematic copies baseSch to outSch and updates symbol fields per variant.
func PatchSchematic(baseSch string, prog *resolve.Program, buildName, variant, outSch string) error {
	data, err := os.ReadFile(baseSch)
	if err != nil {
		return err
	}
	out := patchVariantMetadata(string(data), prog.Board.Name, buildName)
	out = ensureVariantEmbeddedSymbols(out, prog, variant)
	out = patchSymbols(out, prog, variant)
	return os.WriteFile(outSch, []byte(out), 0o644)
}

func patchVariantMetadata(src, board, buildName string) string {
	project := board + "-" + buildName
	src = setSchematicRootUUID(src, variantRootUUID(board, buildName))
	src = strings.Replace(src, `(title "`+board+` (tht)")`, `(title "`+board+` (`+buildName+`)")`, 1)
	src = strings.ReplaceAll(src, `(project "`+board+`"`, `(project "`+project+`"`)
	return src
}

func setSchematicRootUUID(src, newUUID string) string {
	head := strings.Index(src, "(kicad_sch")
	if head < 0 {
		return src
	}
	rest := src[head:]
	idx := strings.Index(rest, "(uuid ")
	if idx < 0 {
		return src
	}
	abs := head + idx
	lineEnd := strings.Index(src[abs:], "\n")
	if lineEnd < 0 {
		return src
	}
	return src[:abs] + fmt.Sprintf(`(uuid "%s")`, newUUID) + src[abs+lineEnd:]
}

func variantRootUUID(board, buildName string) string {
	sum := sha1.Sum([]byte("sboardc:" + board + ":" + buildName + ":sheet"))
	b := sum[:16]
	b[6] = (b[6] & 0x0f) | 0x50
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uint32(b[0])<<24|uint32(b[1])<<16|uint32(b[2])<<8|uint32(b[3]),
		uint16(b[4])<<8|uint16(b[5]),
		uint16(b[6])<<8|uint16(b[7]),
		uint16(b[8])<<8|uint16(b[9]),
		uint64(b[10])<<40|uint64(b[11])<<32|uint64(b[12])<<24|
			uint64(b[13])<<16|uint64(b[14])<<8|uint64(b[15]))
}

func patchSymbols(src string, prog *resolve.Program, variant string) string {
	return patchTopLevelSymbols(src, func(block string) string {
		ref := symbolReference(block)
		if ref == "" {
			return block
		}
		for _, comp := range prog.Board.Components {
			if comp.Designator != ref {
				continue
			}
			part := prog.Components[comp.PartType]
			if part == nil {
				return block
			}
			vf := variantFields(part, variant)
			block = setProperty(block, "Footprint", vf["footprint"])
			if v := vf["value"]; v != "" { // a variant may name a different part, e.g. AZ1117C for LM1086
				block = setProperty(block, "Value", v)
			} else if part.Value != "" {
				block = setProperty(block, "Value", part.Value)
			}
			block = applyBOMFields(block, vf)
			if sym := strings.TrimSpace(vf["symbol"]); sym != "" && symbolFits(src, block, sym) {
				block = setLibID(block, sym)
			}
			return block
		}
		return block
	})
}

var (
	libIDRe  = regexp.MustCompile(`\(lib_id\s+"([^"]*)"\)`)
	symPinRe = regexp.MustCompile(`\(pin\s+\w+\s+\w+\s+\(at\s+(\S+)\s+(\S+)[^)]*\)[\s\S]*?\(number\s+"([^"]*)"`)
)

// symbolFits reports whether the placed symbol can be swapped for sym without
// moving a pin off its wire: sym must be embedded in the schematic and have the
// same pins in the same places. Otherwise the symbol stays as drawn; only its
// value, footprint and BOM fields change.
func symbolFits(src, block, sym string) bool {
	m := libIDRe.FindStringSubmatch(block)
	if m == nil {
		return false
	}
	if m[1] == sym {
		return true
	}
	drawn, repl := embeddedPins(src, m[1]), embeddedPins(src, sym)
	return len(drawn) > 0 && maps.Equal(drawn, repl)
}

// embeddedPins maps pin number to position for a symbol in lib_symbols.
func embeddedPins(src, libID string) map[string]string {
	pins := map[string]string{}
	start := strings.Index(src, `(symbol "`+libID+`"`)
	if start < 0 {
		return pins
	}
	end := findMatchingParen(src, start)
	if end < 0 {
		return pins
	}
	for _, m := range symPinRe.FindAllStringSubmatch(src[start:end], -1) {
		pins[m[3]] = m[1] + " " + m[2]
	}
	return pins
}

func patchBOMFields(src string, prog *resolve.Program, variant string) string {
	return patchTopLevelSymbols(src, func(block string) string {
		ref := symbolReference(block)
		if ref == "" {
			return block
		}
		for _, comp := range prog.Board.Components {
			if comp.Designator != ref {
				continue
			}
			part := prog.Components[comp.PartType]
			if part == nil {
				return block
			}
			return applyBOMFields(block, variantFields(part, variant))
		}
		return block
	})
}

func applyBOMFields(block string, vf map[string]string) string {
	block = setBOMProperty(block, "MFG", vf["mfg"])
	block = setBOMProperty(block, "MFG_PART", vf["mfg_part"])
	block = setBOMProperty(block, "MOUSER_PN", vf["mouser"])
	block = setBOMProperty(block, "DESC", vf["desc"])
	pkg := vf["package"]
	if pkg == "" {
		pkg = vf["pkg"]
	}
	block = setBOMProperty(block, "PKG", pkg)
	if mount := mountLabel(vf["mount"]); mount != "" {
		block = setBOMProperty(block, "MOUNT", mount)
	}
	return block
}

func mountLabel(mount string) string {
	switch strings.ToLower(strings.TrimSpace(mount)) {
	case "smd", "smt":
		return "SMD"
	case "tht", "thru-hole", "through-hole", "throughhole":
		return "thru-hole"
	default:
		return ""
	}
}

func symbolReference(block string) string {
	if m := symReferencePropRe.FindStringSubmatch(block); len(m) >= 2 {
		ref := m[1]
		if !strings.HasPrefix(ref, "#") {
			return ref
		}
	}
	if m := symRefRe.FindStringSubmatch(block); len(m) >= 2 {
		ref := m[1]
		if !strings.HasPrefix(ref, "#") {
			return ref
		}
	}
	return ""
}

func patchTopLevelSymbols(src string, fn func(block string) string) string {
	var out strings.Builder
	i := 0
	for i < len(src) {
		idx := strings.Index(src[i:], "\n\t(symbol")
		if idx < 0 {
			out.WriteString(src[i:])
			break
		}
		lineStart := i + idx + 1 // skip newline; lineStart at leading tab
		open := lineStart + 1    // '(' of (symbol ...)
		if open >= len(src) || src[open] != '(' {
			out.WriteString(src[i : lineStart+1])
			i = lineStart + 1
			continue
		}
		out.WriteString(src[i:lineStart])
		end := findMatchingParen(src, open)
		if end < 0 {
			out.WriteString(src[lineStart:])
			break
		}
		block := src[lineStart:end]
		out.WriteString(fn(block))
		i = end
	}
	return out.String()
}

func findMatchingParen(s string, start int) int {
	if start >= len(s) || s[start] != '(' {
		return -1
	}
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return -1
}

func setProperty(block, name, value string) string {
	re := regexp.MustCompile(`(\(property\s+"` + regexp.QuoteMeta(name) + `"\s+)"[^"]*"`)
	if re.MatchString(block) {
		return re.ReplaceAllString(block, fmt.Sprintf(`${1}"%s"`, escapeStr(value)))
	}
	return block
}

var (
	symAtRe       = regexp.MustCompile(`\(at\s+(\S+)\s+(\S+)`)
	symPinStartRe = regexp.MustCompile(`\n\t\t\((?:pin|instances)[\s"]`)
)

// setBOMProperty sets a BOM field, adding it as a hidden property when the
// symbol doesn't have it yet (newly placed symbols carry no BOM fields).
func setBOMProperty(block, name, value string) string {
	if value == "" || regexp.MustCompile(`\(property\s+"`+regexp.QuoteMeta(name)+`"`).MatchString(block) {
		return setProperty(block, name, value)
	}
	at := symAtRe.FindStringSubmatch(block)
	loc := symPinStartRe.FindStringIndex(block)
	if at == nil || loc == nil {
		return block
	}
	prop := fmt.Sprintf("\n\t\t(property \"%s\" \"%s\"\n\t\t\t(at %s %s 0)\n\t\t\t(hide yes)\n\t\t\t(show_name no)\n\t\t\t(do_not_autoplace no)\n\t\t\t(effects\n\t\t\t\t(font\n\t\t\t\t\t(size 1.27 1.27)\n\t\t\t\t)\n\t\t\t)\n\t\t)",
		name, escapeStr(value), at[1], at[2])
	return block[:loc[0]] + prop + block[loc[0]:]
}

func setLibID(block, libID string) string {
	re := regexp.MustCompile(`\(lib_id\s+"[^"]*"\)`)
	if re.MatchString(block) {
		return re.ReplaceAllString(block, fmt.Sprintf(`(lib_id "%s")`, escapeStr(libID)))
	}
	return block
}

func escapeStr(s string) string {
	return strings.ReplaceAll(s, `"`, `\"`)
}

// variantFields returns BOM/symbol/footprint fields for a part variant.
func variantFields(part *ast.Component, variant string) map[string]string {
	for _, v := range part.Variants {
		if v.Name == variant {
			return v.Fields
		}
	}
	for _, v := range part.Variants {
		if v.Name == "default" {
			return v.Fields
		}
	}
	if len(part.Variants) > 0 {
		return part.Variants[0].Fields
	}
	return map[string]string{}
}

// ensureVariantEmbeddedSymbols clones embedded lib_symbols entries when a build
// variant uses a different symbol than tht (e.g. ATtiny85-20P → ATtiny85-20S).
func ensureVariantEmbeddedSymbols(src string, prog *resolve.Program, variant string) string {
	seen := map[string]bool{}
	for _, comp := range prog.Board.Components {
		part := prog.Components[comp.PartType]
		if part == nil {
			continue
		}
		thtSym := strings.TrimSpace(variantFields(part, "tht")["symbol"])
		varSym := strings.TrimSpace(variantFields(part, variant)["symbol"])
		if thtSym == "" || varSym == "" || thtSym == varSym || seen[varSym] {
			continue
		}
		seen[varSym] = true
		src = cloneEmbeddedLibSymbol(src, thtSym, varSym)
	}
	return src
}

func cloneEmbeddedLibSymbol(src, fromLibID, toLibID string) string {
	if fromLibID == toLibID || strings.Contains(src, `(symbol "`+toLibID+`"`) {
		return src
	}
	libIdx := strings.Index(src, "(lib_symbols")
	if libIdx < 0 {
		return src
	}
	fromKey := `(symbol "` + fromLibID + `"`
	fromRel := strings.Index(src[libIdx:], fromKey)
	if fromRel < 0 {
		return src
	}
	fromOpen := libIdx + fromRel
	fromEnd := findMatchingParen(src, fromOpen)
	if fromEnd < 0 {
		return src
	}
	block := src[fromOpen:fromEnd]
	fromShort := symbolShortName(fromLibID)
	toShort := symbolShortName(toLibID)
	clone := strings.ReplaceAll(block, fromLibID, toLibID)
	clone = strings.ReplaceAll(clone, fromShort, toShort)
	if strings.HasSuffix(fromShort, "20P") && strings.HasSuffix(toShort, "20S") {
		clone = strings.ReplaceAll(clone, "DIP-8", "SOIC-8")
		clone = strings.ReplaceAll(clone, "Package_DIP:DIP-8_W7.62mm", "Package_SO:SOIC-8_3.9x4.9mm_P1.27mm")
		clone = strings.ReplaceAll(clone, "DIP*W7.62mm*", "SOIC*1.27mm*")
	}
	return src[:fromEnd] + "\n\t\t" + clone + src[fromEnd:]
}

func symbolShortName(libID string) string {
	if i := strings.LastIndex(libID, ":"); i >= 0 {
		return libID[i+1:]
	}
	return libID
}
