package codegen

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"unicode"

	"sprockets.tech/sprocklets/sprkc/internal/ast"
)

// Generate executes a template against a parsed sprk program.
func Generate(prog *ast.Program, tmplPath string) ([]byte, error) {
	tmpl, err := template.New(filepath.Base(tmplPath)).Funcs(funcMap(prog)).ParseFiles(tmplPath)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, prog); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// WriteFile generates and writes output.
func WriteFile(prog *ast.Program, tmplPath, outPath string) error {
	data, err := Generate(prog, tmplPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(outPath, data, 0o644)
}

func funcMap(prog *ast.Program) template.FuncMap {
	return template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"ToUpper": strings.ToUpper,
		"ToLower": strings.ToLower,
		"EntityHasStereotype": func(ent ast.Entity, name string) bool {
			for _, st := range ent.Stereotypes {
				if st == name {
					return true
				}
			}
			return false
		},
		"EntityOption": func(ent ast.Entity, name string) any {
			return ent.Options[name]
		},
		"AttrOption": func(prop ast.Property, name string, defaults ...string) any {
			if v, ok := prop.Options[name]; ok {
				return v
			}
			if len(defaults) > 0 {
				if defaults[0] == "false" {
					return false
				}
				if defaults[0] == "true" {
					return true
				}
				return defaults[0]
			}
			return ""
		},
		"HasAttrOption": func(prop ast.Property, name string) bool {
			_, ok := prop.Options[name]
			return ok
		},
		"AsHex": func(width int, v any) string {
			n, err := toInt64(v)
			if err != nil {
				return fmt.Sprintf("%v", v)
			}
			if width > 0 {
				return fmt.Sprintf("0x%0*x", width, uint64(n))
			}
			return fmt.Sprintf("0x%x", uint64(n))
		},
		"ScreamingSnake": screamingSnake,
		"RegisterAt":     registerAt,
		"PropertyByteSize": func(prop ast.Property) int {
			return propertyByteSize(prop, prog.Enums)
		},
		"PrimitiveTypeName": func(prop ast.Property, fallback string) string {
			switch prop.TypeName {
			case "boolean", "uint8":
				return "uint8_t"
			case "uint16":
				return "uint16_t"
			case "int16":
				return "int16_t"
			case "uint32":
				return "uint32_t"
			default:
				if isEnumType(prop.TypeName, prog.Enums) {
					return "uint8_t"
				}
				return fallback
			}
		},
		"PropertyIsEnum": func(prop ast.Property) bool {
			return isEnumType(prop.TypeName, prog.Enums)
		},
		"FindEnum": func(name string) *ast.Enum {
			for i := range prog.Enums {
				if prog.Enums[i].Name == name {
					return &prog.Enums[i]
				}
			}
			return nil
		},
		"EnumValueOption": func(val ast.EnumValue, optName string, fallback string) string {
			if v, ok := val.Options[optName]; ok {
				return fmt.Sprint(v)
			}
			return fallback
		},
		"RegisterTypeComment": func(prop ast.Property) string {
			return registerTypeComment(prop, prog.Enums)
		},
	}
}

// registerAt returns the register for prop: its `register` option if set, else next (the first free
// register). Registers skipped by the option are reserved. Moving backwards would overlap, so it fails.
func registerAt(prop ast.Property, next int) (int, error) {
	v, ok := prop.Options["register"]
	if !ok {
		return next, nil
	}
	n, err := toInt64(v)
	if err != nil {
		return 0, fmt.Errorf("%s: register option: %w", prop.Name, err)
	}
	if n < int64(next) || n > 0xfe {
		return 0, fmt.Errorf("%s: register = %d must be between %d (the first free register) and 254", prop.Name, n, next)
	}
	return int(n), nil
}

func propertyByteSize(prop ast.Property, enums []ast.Enum) int {
	switch prop.TypeName {
	case "boolean", "uint8":
		return 1
	case "uint16", "int16":
		return 2
	case "uint32":
		return 4
	default:
		if isEnumType(prop.TypeName, enums) {
			return 1
		}
		return 1
	}
}

func isEnumType(name string, enums []ast.Enum) bool {
	for _, en := range enums {
		if en.Name == name {
			return true
		}
	}
	return false
}

func screamingSnake(name string) string {
	if name == "" {
		return ""
	}
	var b strings.Builder
	for i, r := range name {
		if unicode.IsUpper(r) && i > 0 {
			prev := rune(name[i-1])
			if unicode.IsLower(prev) || (i+1 < len(name) && unicode.IsLower(rune(name[i+1]))) {
				b.WriteByte('_')
			}
		}
		b.WriteRune(unicode.ToUpper(r))
	}
	return b.String()
}

func toInt64(v any) (int64, error) {
	switch n := v.(type) {
	case int:
		return int64(n), nil
	case int64:
		return n, nil
	case string:
		if strings.HasPrefix(n, "0x") || strings.HasPrefix(n, "0X") {
			return parseHex(n)
		}
		return 0, fmt.Errorf("not an integer: %q", n)
	default:
		return 0, fmt.Errorf("unsupported type %T", v)
	}
}

func parseHex(s string) (int64, error) {
	var n int64
	_, err := fmt.Sscanf(s, "%x", &n)
	if err != nil {
		_, err = fmt.Sscanf(s, "%X", &n)
	}
	return n, err
}

func registerTypeComment(prop ast.Property, enums []ast.Enum) string {
	switch prop.TypeName {
	case "boolean":
		return "boolean"
	case "uint8":
		return "uint8"
	case "uint16":
		return "uint16"
	case "int16":
		return "int16"
	case "uint32":
		return "uint32"
	default:
		if isEnumType(prop.TypeName, enums) {
			return prop.TypeName
		}
		return prop.TypeName
	}
}
