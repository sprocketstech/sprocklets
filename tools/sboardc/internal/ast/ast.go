package ast

// Pos is a source position.
type Pos struct {
	Line   int
	Column int
}

// File is a parsed .part or .sboard file.
type File struct {
	Path string
	Part *Component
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
	Variants []*Variant
}

// Variant is a package/BOM variant of a component.
type Variant struct {
	Name   string
	Pos    Pos
	Fields map[string]string
}

// Board is a boards/**/*.sboard definition.
type Board struct {
	Name     string
	Pos      Pos
	Form     string
	Includes []string
	Uses     []*UseStmt
	Connects []*ConnectStmt
	Firmware *FirmwareStmt
	Builds   []*BuildStmt
}

// UseStmt connects a two-terminal part between nets.
type UseStmt struct {
	Pos       Pos
	Part      string
	FromNet   string
	ToNet     string
}

// ConnectStmt assigns pins on a multi-terminal part.
type ConnectStmt struct {
	Pos    Pos
	Part   string
	Pins   map[string]string
}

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
}
