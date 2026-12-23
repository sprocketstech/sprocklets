package sch

import (
	"os"
	"regexp"
	"strings"
)

var (
	refPropRe   = regexp.MustCompile(`\(property\s+"Reference"\s+"([^"]+)"`)
	valuePropRe = regexp.MustCompile(`\(property\s+"Value"\s+"([^"]+)"`)
	fpPropRe    = regexp.MustCompile(`\(property\s+"Footprint"\s+"([^"]+)"`)
	libIDRe     = regexp.MustCompile(`\(lib_id\s+"([^"]+)"`)
	propLineRe  = regexp.MustCompile(`\(property\s+"([^"]+)"\s+"([^"]*)"`)
	dnpYesRe    = regexp.MustCompile(`\(dnp\s+yes\)`)
	inBomNoRe   = regexp.MustCompile(`\(in_bom\s+no\)`)
)

// ReadPlacedComponents scans a .kicad_sch for placed symbol BOM fields.
func ReadPlacedComponents(schPath string) (map[string]CompInst, error) {
	data, err := os.ReadFile(schPath)
	if err != nil {
		return nil, err
	}
	out := map[string]CompInst{}
	scanPlacedSymbols(string(data), func(block string) {
		ref := propMatch(refPropRe, block)
		if ref == "" || strings.HasPrefix(ref, "#") {
			return
		}
		inst := CompInst{
			Ref:       ref,
			Value:     propMatch(valuePropRe, block),
			Footprint: propMatch(fpPropRe, block),
			LibID:     propMatch(libIDRe, block),
			InBOM:     !inBomNoRe.MatchString(block),
			Fields:    map[string]string{},
		}
		for _, m := range propLineRe.FindAllStringSubmatch(block, -1) {
			if len(m) < 3 {
				continue
			}
			name, val := m[1], m[2]
			switch name {
			case "Reference", "Value", "Footprint", "Datasheet":
				continue
			default:
				inst.Fields[name] = val
			}
		}
		if dnpYesRe.MatchString(block) {
			inst.Fields["DNP"] = "yes"
		}
		out[ref] = inst
	})
	return out, nil
}

func propMatch(re *regexp.Regexp, block string) string {
	m := re.FindStringSubmatch(block)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func scanPlacedSymbols(src string, fn func(block string)) {
	i := 0
	for i < len(src) {
		idx := strings.Index(src[i:], "\n\t(symbol")
		if idx < 0 {
			if i == 0 {
				idx = strings.Index(src, "(symbol (lib_id")
				if idx >= 0 {
					end := findMatchingParen(src, idx)
					if end > idx {
						fn(src[idx:end])
					}
				}
			}
			break
		}
		lineStart := i + idx + 1
		open := lineStart + 1
		if open < len(src) && src[open] != '(' {
			open = strings.Index(src[lineStart:], "(") + lineStart
		}
		if open >= len(src) {
			break
		}
		end := findMatchingParen(src, open)
		if end < 0 {
			break
		}
		fn(src[lineStart:end])
		i = end
	}
	// KiCad 6 legacy: "  (symbol (lib_id ..."
	search := src
	for {
		idx := strings.Index(search, "(symbol (lib_id")
		if idx < 0 {
			break
		}
		end := findMatchingParen(search, idx)
		if end <= idx {
			break
		}
		fn(search[idx:end])
		search = search[end:]
	}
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
