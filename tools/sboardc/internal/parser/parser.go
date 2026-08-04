package parser

import (
	"fmt"

	"sprockets.tech/sprocklets/sboardc/internal/ast"
	"sprockets.tech/sprocklets/sboardc/internal/lexer"
	"sprockets.tech/sprocklets/sboardc/internal/token"
)

// Parse parses a .part or .sboard file.
func Parse(path, src string) (*ast.File, error) {
	p := &Parser{
		path: path,
		lex:  lexer.New(src),
	}
	p.next()
	f := &ast.File{Path: path}
	switch p.tok.Literal {
	case "component":
		c, err := p.parseComponent()
		if err != nil {
			return nil, err
		}
		f.Part = c
	case "board":
		b, err := p.parseBoard()
		if err != nil {
			return nil, err
		}
		f.Board = b
	default:
		return nil, p.errorf("expected component or board, got %q", p.tok.Literal)
	}
	if p.tok.Type != token.EOF {
		return nil, p.errorf("unexpected token %q after definition", p.tok.Literal)
	}
	return f, nil
}

// Parser is a recursive-descent parser.
type Parser struct {
	path string
	lex  *lexer.Lexer
	tok  token.Token
}

func (p *Parser) next() {
	p.tok = p.lex.Next()
}

func (p *Parser) expect(typ token.Type, lit string) error {
	if p.tok.Type != typ || (lit != "" && p.tok.Literal != lit) {
		return p.errorf("expected %v %q, got %v %q", typ, lit, p.tok.Type, p.tok.Literal)
	}
	p.next()
	return nil
}

func (p *Parser) expectIdent(lit string) error {
	return p.expect(token.IDENT, lit)
}

func (p *Parser) parseComponent() (*ast.Component, error) {
	if err := p.expectIdent("component"); err != nil {
		return nil, err
	}
	if p.tok.Type != token.IDENT {
		return nil, p.errorf("expected component name")
	}
	c := &ast.Component{
		Name:     p.tok.Literal,
		Pos:      posOf(p.tok),
		Variants: []*ast.Variant{},
	}
	p.next()
	if err := p.expect(token.LBRACE, "{"); err != nil {
		return nil, err
	}
	for p.tok.Type != token.RBRACE && p.tok.Type != token.EOF {
		if p.tok.Type != token.IDENT {
			return nil, p.errorf("expected field or variant in component body")
		}
		switch p.tok.Literal {
		case "kind":
			p.next()
			if p.tok.Type != token.IDENT {
				return nil, p.errorf("expected kind name")
			}
			c.Kind = p.tok.Literal
			p.next()
		case "value", "tol", "power":
			key := p.tok.Literal
			p.next()
			val, err := p.readValue()
			if err != nil {
				return nil, err
			}
			switch key {
			case "value":
				c.Value = val
			case "tol":
				c.Tol = val
			case "power":
				c.Power = val
			}
		case "variant":
			v, err := p.parseVariant()
			if err != nil {
				return nil, err
			}
			c.Variants = append(c.Variants, v)
		default:
			return nil, p.errorf("unknown component field %q", p.tok.Literal)
		}
	}
	if err := p.expect(token.RBRACE, "}"); err != nil {
		return nil, err
	}
	return c, nil
}

func (p *Parser) parseVariant() (*ast.Variant, error) {
	if err := p.expectIdent("variant"); err != nil {
		return nil, err
	}
	if p.tok.Type != token.IDENT {
		return nil, p.errorf("expected variant name")
	}
	v := &ast.Variant{
		Name:   p.tok.Literal,
		Pos:    posOf(p.tok),
		Fields: map[string]string{},
	}
	p.next()
	if err := p.expect(token.LBRACE, "{"); err != nil {
		return nil, err
	}
	for p.tok.Type != token.RBRACE && p.tok.Type != token.EOF {
		if p.tok.Type != token.IDENT {
			return nil, p.errorf("expected variant field name")
		}
		key := p.tok.Literal
		p.next()
		val, err := p.readValue()
		if err != nil {
			return nil, err
		}
		v.Fields[key] = val
	}
	if err := p.expect(token.RBRACE, "}"); err != nil {
		return nil, err
	}
	return v, nil
}

func (p *Parser) parseBoard() (*ast.Board, error) {
	if err := p.expectIdent("board"); err != nil {
		return nil, err
	}
	if p.tok.Type != token.IDENT {
		return nil, p.errorf("expected board name")
	}
	b := &ast.Board{
		Name: p.tok.Literal,
		Pos:  posOf(p.tok),
	}
	p.next()
	if err := p.expect(token.LBRACE, "{"); err != nil {
		return nil, err
	}
	for p.tok.Type != token.RBRACE && p.tok.Type != token.EOF {
		if p.tok.Type != token.IDENT {
			return nil, p.errorf("expected board statement")
		}
		switch p.tok.Literal {
		case "form":
			p.next()
			if p.tok.Type != token.IDENT {
				return nil, p.errorf("expected form factor name")
			}
			b.Form = p.tok.Literal
			p.next()
		case "include":
			p.next()
			if p.tok.Type != token.IDENT {
				return nil, p.errorf("expected include name")
			}
			b.Includes = append(b.Includes, p.tok.Literal)
			p.next()
		case "use":
			u, err := p.parseUse()
			if err != nil {
				return nil, err
			}
			b.Uses = append(b.Uses, u)
		case "connect":
			c, err := p.parseConnect()
			if err != nil {
				return nil, err
			}
			b.Connects = append(b.Connects, c)
		case "firmware":
			f, err := p.parseFirmware()
			if err != nil {
				return nil, err
			}
			b.Firmware = f
		case "build":
			bs, err := p.parseBuild()
			if err != nil {
				return nil, err
			}
			b.Builds = append(b.Builds, bs)
		default:
			return nil, p.errorf("unknown board statement %q", p.tok.Literal)
		}
	}
	if err := p.expect(token.RBRACE, "}"); err != nil {
		return nil, err
	}
	return b, nil
}

func (p *Parser) parseUse() (*ast.UseStmt, error) {
	if err := p.expectIdent("use"); err != nil {
		return nil, err
	}
	if p.tok.Type != token.IDENT {
		return nil, p.errorf("expected part name in use statement")
	}
	u := &ast.UseStmt{Pos: posOf(p.tok), Part: p.tok.Literal}
	p.next()
	if err := p.expectIdent("from"); err != nil {
		return nil, err
	}
	from, err := p.readNet()
	if err != nil {
		return nil, err
	}
	if err := p.expectIdent("to"); err != nil {
		return nil, err
	}
	to, err := p.readNet()
	if err != nil {
		return nil, err
	}
	u.FromNet = from
	u.ToNet = to
	return u, nil
}

func (p *Parser) parseConnect() (*ast.ConnectStmt, error) {
	if err := p.expectIdent("connect"); err != nil {
		return nil, err
	}
	if p.tok.Type != token.IDENT {
		return nil, p.errorf("expected part name in connect statement")
	}
	c := &ast.ConnectStmt{
		Pos:  posOf(p.tok),
		Part: p.tok.Literal,
		Pins: map[string]string{},
	}
	p.next()
	if err := p.expect(token.LBRACE, "{"); err != nil {
		return nil, err
	}
	for p.tok.Type != token.RBRACE && p.tok.Type != token.EOF {
		if p.tok.Type != token.IDENT {
			return nil, p.errorf("expected pin name")
		}
		pin := p.tok.Literal
		p.next()
		net, err := p.readNet()
		if err != nil {
			return nil, err
		}
		c.Pins[pin] = net
	}
	if err := p.expect(token.RBRACE, "}"); err != nil {
		return nil, err
	}
	return c, nil
}

func (p *Parser) parseFirmware() (*ast.FirmwareStmt, error) {
	if err := p.expectIdent("firmware"); err != nil {
		return nil, err
	}
	if err := p.expectIdent("sprk"); err != nil {
		return nil, err
	}
	if p.tok.Type != token.STRING {
		return nil, p.errorf("expected sprk path string")
	}
	f := &ast.FirmwareStmt{Pos: posOf(p.tok), Path: p.tok.Literal}
	p.next()
	return f, nil
}

func (p *Parser) parseBuild() (*ast.BuildStmt, error) {
	if err := p.expectIdent("build"); err != nil {
		return nil, err
	}
	if p.tok.Type != token.IDENT {
		return nil, p.errorf("expected build target name")
	}
	b := &ast.BuildStmt{Name: p.tok.Literal, Pos: posOf(p.tok)}
	p.next()
	if err := p.expect(token.LBRACE, "{"); err != nil {
		return nil, err
	}
	if err := p.expectIdent("variant"); err != nil {
		return nil, err
	}
	if p.tok.Type != token.IDENT {
		return nil, p.errorf("expected variant name")
	}
	b.Variant = p.tok.Literal
	p.next()
	if err := p.expect(token.RBRACE, "}"); err != nil {
		return nil, err
	}
	return b, nil
}

func (p *Parser) readValue() (string, error) {
	switch p.tok.Type {
	case token.IDENT, token.NUMBER:
		v := p.tok.Literal
		p.next()
		return v, nil
	case token.STRING:
		v := p.tok.Literal
		p.next()
		return v, nil
	default:
		return "", p.errorf("expected value")
	}
}

func (p *Parser) readNet() (string, error) {
	switch p.tok.Type {
	case token.IDENT, token.NUMBER:
		// nets like +5V, +3V3, GND, MCU_PB3
		v := p.tok.Literal
		p.next()
		return v, nil
	default:
		return "", p.errorf("expected net name")
	}
}

func (p *Parser) errorf(format string, args ...any) error {
	return fmt.Errorf("%s:%d:%d: %w", p.path, p.tok.Line, p.tok.Column, fmt.Errorf(format, args...))
}

func posOf(tok token.Token) ast.Pos {
	return ast.Pos{Line: tok.Line, Column: tok.Column}
}
