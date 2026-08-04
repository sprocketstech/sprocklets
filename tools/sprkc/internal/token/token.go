package token

// Type is a lexical token kind.
type Type int

const (
	ILLEGAL Type = iota
	EOF
	IDENT
	STRING
	NUMBER

	LBRACE  // {
	RBRACE  // }
	LPAREN  // (
	RPAREN  // )
	COLON   // :
	SEMICOLON
	EQUALS
	COMMA
	LANGLE2 // <<
	RANGLE2 // >>
	ZERO_MANY // [0..*]
)

// Token is a scanned lexical unit with source position.
type Token struct {
	Type    Type
	Literal string
	Line    int
	Column  int
}
