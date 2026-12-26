package ast

// Pos is a source position.
type Pos struct {
	Line   int
	Column int
}

// File is a parsed .part or .sboard file.
type File struct {
	Path  string
	Part  *Component
	Board *Board
}

// Component is a components/*.part definition.
type Component struct {
	Name     string
	Pos      Pos
	Kind     string
	Value    string
	Tol      string
	Power    string
	Pins     []*Pin
	Variants []*Variant
}

// Pin maps a logical pin name to a schematic/footprint pad number.
type Pin struct {
	Name   string
	Number string
}

// Variant is a package/BOM variant of a component.
type Variant struct {
	Name   string
	Pos    Pos
	Fields map[string]string
}

// Board is a boards/**/*.sboard or lib fragment.
type Board struct {
	Name       string
	Pos        Pos
	Form       string
	Includes   []string
	Nets       []*NetDecl
	Components []*Instance
	Connect    []*Wire
	Firmware   *FirmwareStmt
	Builds     []*BuildStmt
}

// NetDecl declares a net with optional ampacity (default 500mA applied in resolve).
type NetDecl struct {
	Pos     Pos
	Name    string
	Ampacity string // e.g. "2A", "500mA"; empty = default
}

// Instance is a placed component (designator : part type).
type Instance struct {
	Pos         Pos
	Designator  string
	PartType    string
}

// Wire connects two endpoints in a connect block.
type Wire struct {
	Pos  Pos
	From Endpoint
	To   Endpoint
}

// Endpoint is either a net or component.pin.
type Endpoint struct {
	Pos        Pos
	Net        string
	Designator string
	Pin        string
}

func (e Endpoint) IsNet() bool { return e.Net != "" }

// FirmwareStmt links a sprk firmware definition.
type FirmwareStmt struct {
	Pos  Pos
	Path string
}

// BuildStmt names a manufacturing variant.
type BuildStmt struct {
	Pos     Pos
	Name    string
	Variant string
	Omit    []string // designators left unpopulated in this build
	// Unpublished keeps this build out of the website and the host integrations. sboardc only stores it.
	Unpublished bool
}
