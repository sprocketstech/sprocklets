package parser

import (
	"fmt"
	"strconv"
	"strings"

	"sprockets.tech/sprocklets/sprkc/internal/ast"
	"sprockets.tech/sprocklets/sprkc/internal/lexer"
	"sprockets.tech/sprocklets/sprkc/internal/token"
)

// Parse parses a single sprk file without resolving imports.
func Parse(path, src string) (*ast.Program, error) {
	p := &Parser{
		path: path,
		lex:  lexer.New(src),
	}
	p.next()
	prog := &ast.Program{Path: path}
	for p.tok.Type != token.EOF {
		if err := p.parseTopLevel(prog); err != nil {
			return nil, err
		}
	}
	return prog, nil
}

// Parser is a recursive-descent parser for sprk.
type Parser struct {
	path string
	lex  *lexer.Lexer
	tok  token.Token
}

func (p *Parser) next() {
	p.tok = p.lex.Next()
}

func (p *Parser) parseTopLevel(prog *ast.Program) error {
	sts, err := p.parseOptionalStereotypes()
	if err != nil {
		return err
	}
	switch p.tok.Literal {
	case "import":
		if len(sts) > 0 {
			return p.errorf("stereotypes must precede enum or entity")
		}
		return p.parseImport()
	case "external":
		if len(sts) > 0 {
			return p.errorf("stereotypes must precede enum or entity")
		}
		return p.parseExternal(prog)
	case "option":
		if len(sts) > 0 {
			return p.errorf("stereotypes must precede enum or entity")
		}
		opt, err := p.parseOptionDef()
		if err != nil {
			return err
		}
		prog.Options = append(prog.Options, opt)
		return nil
	case "enum":
		en, err := p.parseEnum(sts)
		if err != nil {
			return err
		}
		prog.Enums = append(prog.Enums, en)
		return nil
	case "entity":
		ent, err := p.parseEntity(sts)
		if err != nil {
			return err
		}
		prog.Entities = append(prog.Entities, ent)
		return nil
	default:
		if len(sts) > 0 {
			return p.errorf("stereotypes must precede enum or entity")
		}
		return p.errorf("unexpected token %q", p.tok.Literal)
	}
}

func (p *Parser) parseImport() error {
	if err := p.expectIdent("import"); err != nil {
		return err
	}
	if p.tok.Type != token.STRING {
		return p.errorf("expected import path string")
	}
	p.next()
	if err := p.expect(token.SEMICOLON, ";"); err != nil {
		return err
	}
	return nil
}

func (p *Parser) parseExternal(prog *ast.Program) error {
	if err := p.expectIdent("external"); err != nil {
		return err
	}
	if p.tok.Type != token.IDENT {
		return p.errorf("expected external name")
	}
	prog.Externals = append(prog.Externals, p.tok.Literal)
	p.next()
	return p.expect(token.SEMICOLON, ";")
}

func (p *Parser) parseOptionDef() (ast.OptionDef, error) {
	if err := p.expectIdent("option"); err != nil {
		return ast.OptionDef{}, err
	}
	if p.tok.Type != token.IDENT {
		return ast.OptionDef{}, p.errorf("expected option name")
	}
	opt := ast.OptionDef{Name: p.tok.Literal}
	p.next()
	if err := p.expect(token.COLON, ":"); err != nil {
		return ast.OptionDef{}, err
	}
	if p.tok.Type != token.IDENT {
		return ast.OptionDef{}, p.errorf("expected option type name")
	}
	opt.TypeName = p.tok.Literal
	p.next()
	if err := p.expect(token.LBRACE, "{"); err != nil {
		return ast.OptionDef{}, err
	}
	for p.tok.Type != token.RBRACE && p.tok.Type != token.EOF {
		switch p.tok.Literal {
		case "entity", "attribute":
			opt.Attachments = append(opt.Attachments, p.tok.Literal)
			p.next()
		default:
			return ast.OptionDef{}, p.errorf("expected entity or attribute in option body")
		}
	}
	if err := p.expect(token.RBRACE, "}"); err != nil {
		return ast.OptionDef{}, err
	}
	return opt, nil
}

func (p *Parser) parseOptionalStereotypes() ([]string, error) {
	if p.tok.Type != token.LANGLE2 {
		return nil, nil
	}
	return p.parseStereotypes()
}

func (p *Parser) parseStereotypes() ([]string, error) {
	p.next()
	var sts []string
	for {
		if p.tok.Type != token.IDENT {
			return nil, p.errorf("expected stereotype name")
		}
		sts = append(sts, p.tok.Literal)
		p.next()
		if p.tok.Type == token.COMMA {
			p.next()
			continue
		}
		break
	}
	if err := p.expect(token.RANGLE2, ">>"); err != nil {
		return nil, err
	}
	return sts, nil
}

func (p *Parser) parseEnum(sts []string) (ast.Enum, error) {
	if err := p.expectIdent("enum"); err != nil {
		return ast.Enum{}, err
	}
	if p.tok.Type != token.IDENT {
		return ast.Enum{}, p.errorf("expected enum name")
	}
	en := ast.Enum{Name: p.tok.Literal, Stereotypes: sts}
	p.next()
	if err := p.expect(token.LBRACE, "{"); err != nil {
		return ast.Enum{}, err
	}
	nextValue := 0
	for p.tok.Type != token.RBRACE && p.tok.Type != token.EOF {
		val, err := p.parseEnumValue(&nextValue)
		if err != nil {
			return ast.Enum{}, err
		}
		en.Values = append(en.Values, val)
	}
	if err := p.expect(token.RBRACE, "}"); err != nil {
		return ast.Enum{}, err
	}
	return en, nil
}

func (p *Parser) parseEnumValue(nextValue *int) (ast.EnumValue, error) {
	if p.tok.Type != token.IDENT {
		return ast.EnumValue{}, p.errorf("expected enum value name")
	}
	val := ast.EnumValue{Name: p.tok.Literal, Options: map[string]any{}}
	p.next()
	if p.tok.Type == token.EQUALS {
		p.next()
		n, err := p.readIntLiteral()
		if err != nil {
			return ast.EnumValue{}, err
		}
		val.Value = n
		*nextValue = n + 1
	} else {
		val.Value = *nextValue
		*nextValue++
	}
	if p.tok.Type == token.LPAREN {
		opts, err := p.parseOptionValues()
		if err != nil {
			return ast.EnumValue{}, err
		}
		val.Options = opts
	}
	if err := p.expect(token.SEMICOLON, ";"); err != nil {
		return ast.EnumValue{}, err
	}
	return val, nil
}

func (p *Parser) parseEntity(sts []string) (ast.Entity, error) {
	if err := p.expectIdent("entity"); err != nil {
		return ast.Entity{}, err
	}
	if p.tok.Type != token.IDENT {
		return ast.Entity{}, p.errorf("expected entity name")
	}
	ent := ast.Entity{
		Name:        p.tok.Literal,
		Stereotypes: sts,
		Options:     map[string]any{},
	}
	p.next()
	if p.tok.Type == token.LPAREN {
		opts, err := p.parseOptionValues()
		if err != nil {
			return ast.Entity{}, err
		}
		ent.Options = opts
	}
	if err := p.expect(token.LBRACE, "{"); err != nil {
		return ast.Entity{}, err
	}
	for p.tok.Type != token.RBRACE && p.tok.Type != token.EOF {
		prop, err := p.parseProperty()
		if err != nil {
			return ast.Entity{}, err
		}
		ent.Properties = append(ent.Properties, prop)
	}
	if err := p.expect(token.RBRACE, "}"); err != nil {
		return ast.Entity{}, err
	}
	return ent, nil
}

func (p *Parser) parseProperty() (ast.Property, error) {
	if p.tok.Type != token.IDENT {
		return ast.Property{}, p.errorf("expected property name")
	}
	prop := ast.Property{Name: p.tok.Literal, Options: map[string]any{}}
	p.next()
	if err := p.expect(token.COLON, ":"); err != nil {
		return ast.Property{}, err
	}
	if p.tok.Type != token.IDENT {
		return ast.Property{}, p.errorf("expected property type")
	}
	prop.TypeName = p.tok.Literal
	p.next()
	if p.tok.Type == token.EQUALS {
		p.next()
		def, err := p.readDefaultValue()
		if err != nil {
			return ast.Property{}, err
		}
		prop.Default = def
	}
	if p.tok.Type == token.ZERO_MANY {
		prop.Multiplicity = p.tok.Literal
		p.next()
	}
	if p.tok.Type == token.LPAREN {
		opts, err := p.parseOptionValues()
		if err != nil {
			return ast.Property{}, err
		}
		prop.Options = opts
	}
	if err := p.expect(token.SEMICOLON, ";"); err != nil {
		return ast.Property{}, err
	}
	return prop, nil
}

func (p *Parser) parseOptionValues() (map[string]any, error) {
	if err := p.expect(token.LPAREN, "("); err != nil {
		return nil, err
	}
	opts := map[string]any{}
	for p.tok.Type != token.RPAREN && p.tok.Type != token.EOF {
		if p.tok.Type != token.IDENT {
			return nil, p.errorf("expected option name")
		}
		name := p.tok.Literal
		p.next()
		if err := p.expect(token.EQUALS, "="); err != nil {
			return nil, err
		}
		val, err := p.readOptionValue()
		if err != nil {
			return nil, err
		}
		opts[name] = val
		if p.tok.Type == token.COMMA {
			p.next()
		}
	}
	if err := p.expect(token.RPAREN, ")"); err != nil {
		return nil, err
	}
	return opts, nil
}

func (p *Parser) readOptionValue() (any, error) {
	switch p.tok.Literal {
	case "true":
		p.next()
		return true, nil
	case "false":
		p.next()
		return false, nil
	}
	switch p.tok.Type {
	case token.STRING:
		v := p.tok.Literal
		p.next()
		return v, nil
	case token.NUMBER:
		n, err := parseNumberLiteral(p.tok.Literal)
		if err != nil {
			return nil, p.errorf("%v", err)
		}
		p.next()
		return n, nil
	case token.IDENT:
		v := p.tok.Literal
		p.next()
		return v, nil
	default:
		return nil, p.errorf("expected option value")
	}
}

func (p *Parser) readDefaultValue() (string, error) {
	switch p.tok.Literal {
	case "true", "false":
		v := p.tok.Literal
		p.next()
		return v, nil
	}
	switch p.tok.Type {
	case token.NUMBER, token.IDENT:
		v := p.tok.Literal
		p.next()
		return v, nil
	default:
		return "", p.errorf("expected default value")
	}
}

func (p *Parser) readIntLiteral() (int, error) {
	if p.tok.Type != token.NUMBER {
		return 0, p.errorf("expected integer literal")
	}
	n, err := parseNumberLiteral(p.tok.Literal)
	if err != nil {
		return 0, p.errorf("%v", err)
	}
	p.next()
	return int(n), nil
}

func parseNumberLiteral(lit string) (int64, error) {
	if strings.HasPrefix(lit, "0x") || strings.HasPrefix(lit, "0X") {
		return strconv.ParseInt(lit[2:], 16, 64)
	}
	return strconv.ParseInt(lit, 10, 64)
}

func (p *Parser) expect(typ token.Type, lit string) error {
	if p.tok.Type != typ || (lit != "" && p.tok.Literal != lit) {
		return p.errorf("expected %q, got %q", lit, p.tok.Literal)
	}
	p.next()
	return nil
}

func (p *Parser) expectIdent(lit string) error {
	if p.tok.Type != token.IDENT || p.tok.Literal != lit {
		return p.errorf("expected %q, got %q", lit, p.tok.Literal)
	}
	p.next()
	return nil
}

func (p *Parser) errorf(format string, args ...any) error {
	return fmt.Errorf("%s:%d:%d: %w", p.path, p.tok.Line, p.tok.Column, fmt.Errorf(format, args...))
}
