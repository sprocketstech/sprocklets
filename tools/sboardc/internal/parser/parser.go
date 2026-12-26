package parser

import (
	"fmt"
	"regexp"
	"strings"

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
		case "pin":
			pin, err := p.parsePin()
			if err != nil {
				return nil, err
			}
			c.Pins = append(c.Pins, pin)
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

func (p *Parser) parsePin() (*ast.Pin, error) {
	if err := p.expectIdent("pin"); err != nil {
		return nil, err
	}
	name, err := p.readValue()
	if err != nil {
		return nil, err
	}
	num, err := p.readValue()
	if err != nil {
		return nil, err
	}
	return &ast.Pin{Name: name, Number: num}, nil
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
		case "nets":
			nets, err := p.parseNetsBlock()
			if err != nil {
				return nil, err
			}
			b.Nets = append(b.Nets, nets...)
		case "components":
			insts, err := p.parseComponentsBlock()
			if err != nil {
				return nil, err
			}
			b.Components = append(b.Components, insts...)
		case "connect":
			wires, err := p.parseConnectBlock()
			if err != nil {
				return nil, err
			}
			b.Connect = append(b.Connect, wires...)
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

func (p *Parser) parseNetsBlock() ([]*ast.NetDecl, error) {
	if err := p.expectIdent("nets"); err != nil {
		return nil, err
	}
	if err := p.expect(token.LBRACE, "{"); err != nil {
		return nil, err
	}
	var out []*ast.NetDecl
	for p.tok.Type != token.RBRACE && p.tok.Type != token.EOF {
		pos := posOf(p.tok)
		name, err := p.readNetName()
		if err != nil {
			return nil, err
		}
		nd := &ast.NetDecl{Pos: pos, Name: name}
		if p.tok.Type == token.IDENT || p.tok.Type == token.NUMBER {
			if isAmpacity(p.tok.Literal) {
				nd.Ampacity = p.tok.Literal
				p.next()
			}
		}
		out = append(out, nd)
	}
	if err := p.expect(token.RBRACE, "}"); err != nil {
		return nil, err
	}
	return out, nil
}

func (p *Parser) parseComponentsBlock() ([]*ast.Instance, error) {
	if err := p.expectIdent("components"); err != nil {
		return nil, err
	}
	if err := p.expect(token.LBRACE, "{"); err != nil {
		return nil, err
	}
	var out []*ast.Instance
	for p.tok.Type != token.RBRACE && p.tok.Type != token.EOF {
		if p.tok.Type != token.IDENT {
			return nil, p.errorf("expected designator")
		}
		inst := &ast.Instance{Pos: posOf(p.tok), Designator: p.tok.Literal}
		p.next()
		if err := p.expect(token.COLON, ":"); err != nil {
			return nil, err
		}
		if p.tok.Type != token.IDENT {
			return nil, p.errorf("expected part type name")
		}
		inst.PartType = p.tok.Literal
		p.next()
		out = append(out, inst)
	}
	if err := p.expect(token.RBRACE, "}"); err != nil {
		return nil, err
	}
	return out, nil
}

func (p *Parser) parseConnectBlock() ([]*ast.Wire, error) {
	if err := p.expectIdent("connect"); err != nil {
		return nil, err
	}
	if err := p.expect(token.LBRACE, "{"); err != nil {
		return nil, err
	}
	var out []*ast.Wire
	for p.tok.Type != token.RBRACE && p.tok.Type != token.EOF {
		pos := posOf(p.tok)
		from, err := p.parseEndpoint()
		if err != nil {
			return nil, err
		}
		if err := p.expect(token.ARROW, "->"); err != nil {
			return nil, err
		}
		to, err := p.parseEndpoint()
		if err != nil {
			return nil, err
		}
		out = append(out, &ast.Wire{Pos: pos, From: from, To: to})
	}
	if err := p.expect(token.RBRACE, "}"); err != nil {
		return nil, err
	}
	return out, nil
}

func (p *Parser) parseEndpoint() (ast.Endpoint, error) {
	pos := posOf(p.tok)
	if p.tok.Type == token.IDENT && p.tok.Literal == "net" {
		p.next()
		name, err := p.readNetName()
		if err != nil {
			return ast.Endpoint{}, err
		}
		return ast.Endpoint{Pos: pos, Net: name}, nil
	}
	if p.tok.Type != token.IDENT {
		return ast.Endpoint{}, p.errorf("expected net or component.pin")
	}
	lit := p.tok.Literal
	p.next()
	ref, pin, ok := strings.Cut(lit, ".")
	if !ok || pin == "" {
		return ast.Endpoint{}, p.errorf("expected component.pin or net NAME, got %q", lit)
	}
	return ast.Endpoint{Pos: pos, Designator: ref, Pin: pin}, nil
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
	if p.tok.Type == token.IDENT && p.tok.Literal == "omit" {
		p.next()
		for p.tok.Type == token.IDENT && p.tok.Literal != "unpublished" {
			b.Omit = append(b.Omit, p.tok.Literal)
			p.next()
		}
		if len(b.Omit) == 0 {
			return nil, p.errorf("expected designator after omit")
		}
	}
	if p.tok.Type == token.IDENT && p.tok.Literal == "unpublished" {
		b.Unpublished = true
		p.next()
	}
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

func (p *Parser) readNetName() (string, error) {
	switch p.tok.Type {
	case token.IDENT, token.NUMBER:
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

var ampacityRe = regexp.MustCompile(`(?i)^\d+(\.\d+)?(m)?a$`)

func isAmpacity(lit string) bool {
	return ampacityRe.MatchString(strings.TrimSpace(lit))
}
