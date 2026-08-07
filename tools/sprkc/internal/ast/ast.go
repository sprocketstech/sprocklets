package ast

// Program is the merged result of a sprk file and its imports.
type Program struct {
	Path        string
	Options     []OptionDef
	Externals   []string
	Enums       []Enum
	LocalEnums  []Enum // enums declared in the root file only (for SDK headers)
	Entities    []Entity
}

// OptionDef declares a custom option attachment (entity or attribute).
type OptionDef struct {
	Name         string
	TypeName     string
	Attachments  []string
}

// Enum is a named enumeration.
type Enum struct {
	Name        string
	Stereotypes []string
	Values      []EnumValue
}

// EnumValue is one variant of an enum.
type EnumValue struct {
	Name    string
	Value   int
	Options map[string]any
}

// Entity is a device or data type with properties.
type Entity struct {
	Name        string
	Stereotypes []string
	Options     map[string]any
	Properties  []Property
}

// Property is a field on an entity.
type Property struct {
	Name         string
	TypeName     string
	Default      string
	Multiplicity string
	Options      map[string]any
}
