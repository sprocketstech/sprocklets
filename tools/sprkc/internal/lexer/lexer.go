package lexer

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"sprockets.tech/sprocklets/sprkc/internal/token"
)

// Lexer tokenizes sprk source.
type Lexer struct {
	input string
	pos   int
	line  int
	col   int
}

// New returns a lexer for source text.
func New(input string) *Lexer {
	return &Lexer{input: input, line: 1, col: 1}
}

// Next returns the next token.
func (l *Lexer) Next() token.Token {
	l.skipWhitespaceAndComments()
	if l.pos >= len(l.input) {
		return l.makeToken(token.EOF, "")
	}

	switch l.peek() {
	case '{':
		return l.advanceSingle(token.LBRACE)
	case '}':
		return l.advanceSingle(token.RBRACE)
	case '(':
		return l.advanceSingle(token.LPAREN)
	case ')':
		return l.advanceSingle(token.RPAREN)
	case ':':
		return l.advanceSingle(token.COLON)
	case ';':
		return l.advanceSingle(token.SEMICOLON)
	case '=':
		return l.advanceSingle(token.EQUALS)
	case ',':
		return l.advanceSingle(token.COMMA)
	case '"':
		return l.readString()
	case '<':
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '<' {
			return l.advancePair(token.LANGLE2, "<<")
		}
	case '>':
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '>' {
			return l.advancePair(token.RANGLE2, ">>")
		}
	case '[':
		if l.pos+4 < len(l.input) && l.input[l.pos:l.pos+5] == "[0..*]" {
			return l.advancePair(token.ZERO_MANY, "[0..*]")
		}
	}

	if l.peek() == '0' && l.pos+1 < len(l.input) && (l.input[l.pos+1] == 'x' || l.input[l.pos+1] == 'X') {
		return l.readHexNumber()
	}
	if isIdentStart(l.peek()) {
		return l.readIdent()
	}
	if unicode.IsDigit(rune(l.peek())) {
		return l.readDecimalNumber()
	}

	r, _ := utf8.DecodeRuneInString(l.input[l.pos:])
	lit := string(r)
	l.advance(len(lit))
	return l.makeToken(token.ILLEGAL, lit)
}

func (l *Lexer) skipWhitespaceAndComments() {
	for l.pos < len(l.input) {
		ch := l.peek()
		if ch == ' ' || ch == '\t' || ch == '\r' {
			l.advance(1)
			continue
		}
		if ch == '\n' {
			l.line++
			l.col = 1
			l.advance(1)
			continue
		}
		if ch == '/' && l.pos+1 < len(l.input) && l.input[l.pos+1] == '/' {
			for l.pos < len(l.input) && l.peek() != '\n' {
				l.advance(1)
			}
			continue
		}
		return
	}
}

func (l *Lexer) readString() token.Token {
	startLine, startCol := l.line, l.col
	l.advance(1)
	var b strings.Builder
	for l.pos < len(l.input) && l.peek() != '"' {
		if l.peek() == '\n' {
			return token.Token{Type: token.ILLEGAL, Literal: "unterminated string", Line: startLine, Column: startCol}
		}
		if l.peek() == '\\' && l.pos+1 < len(l.input) {
			l.advance(1)
			switch l.peek() {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case '\\', '"':
				b.WriteByte(l.peek())
			default:
				b.WriteByte('\\')
				b.WriteByte(l.peek())
			}
			l.advance(1)
			continue
		}
		b.WriteByte(l.peek())
		l.advance(1)
	}
	if l.pos >= len(l.input) {
		return token.Token{Type: token.ILLEGAL, Literal: "unterminated string", Line: startLine, Column: startCol}
	}
	l.advance(1)
	return token.Token{Type: token.STRING, Literal: b.String(), Line: startLine, Column: startCol}
}

func (l *Lexer) readIdent() token.Token {
	startLine, startCol := l.line, l.col
	start := l.pos
	for l.pos < len(l.input) {
		ch := l.peek()
		if isIdentContinue(ch) {
			l.advance(1)
			continue
		}
		break
	}
	return token.Token{Type: token.IDENT, Literal: l.input[start:l.pos], Line: startLine, Column: startCol}
}

func (l *Lexer) readDecimalNumber() token.Token {
	startLine, startCol := l.line, l.col
	start := l.pos
	for l.pos < len(l.input) && unicode.IsDigit(rune(l.peek())) {
		l.advance(1)
	}
	return token.Token{Type: token.NUMBER, Literal: l.input[start:l.pos], Line: startLine, Column: startCol}
}

func (l *Lexer) readHexNumber() token.Token {
	startLine, startCol := l.line, l.col
	start := l.pos
	l.advance(2) // 0x
	for l.pos < len(l.input) {
		ch := l.peek()
		if unicode.IsDigit(rune(ch)) || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F') {
			l.advance(1)
			continue
		}
		break
	}
	return token.Token{Type: token.NUMBER, Literal: l.input[start:l.pos], Line: startLine, Column: startCol}
}

func (l *Lexer) peek() byte {
	if l.pos >= len(l.input) {
		return 0
	}
	return l.input[l.pos]
}

func (l *Lexer) advance(n int) {
	if n <= 0 {
		return
	}
	end := l.pos + n
	if end > len(l.input) {
		end = len(l.input)
	}
	for _, ch := range l.input[l.pos:end] {
		if ch == '\n' {
			l.line++
			l.col = 1
		} else {
			l.col++
		}
	}
	l.pos = end
}

func (l *Lexer) advanceSingle(typ token.Type) token.Token {
	startLine, startCol := l.line, l.col
	lit := string(l.peek())
	l.advance(1)
	return token.Token{Type: typ, Literal: lit, Line: startLine, Column: startCol}
}

func (l *Lexer) advancePair(typ token.Type, lit string) token.Token {
	startLine, startCol := l.line, l.col
	l.advance(len(lit))
	return token.Token{Type: typ, Literal: lit, Line: startLine, Column: startCol}
}

func (l *Lexer) makeToken(typ token.Type, lit string) token.Token {
	return token.Token{Type: typ, Literal: lit, Line: l.line, Column: l.col}
}

func isIdentStart(ch byte) bool {
	return ch == '_' || unicode.IsLetter(rune(ch))
}

func isIdentContinue(ch byte) bool {
	return ch == '_' || unicode.IsLetter(rune(ch)) || unicode.IsDigit(rune(ch))
}
