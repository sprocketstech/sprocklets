package lexer_test

import (
	"testing"

	"sprockets.tech/sprocklets/sboardc/internal/lexer"
	"sprockets.tech/sprocklets/sboardc/internal/token"
)

func TestSignedNets(t *testing.T) {
	l := lexer.New(`use r from +5V to +3V3`)
	toks := []string{}
	for {
		tok := l.Next()
		if tok.Type == token.EOF {
			break
		}
		if tok.Type == token.IDENT {
			toks = append(toks, tok.Literal)
		}
	}
	if len(toks) < 2 || toks[0] != "+5V" || toks[1] != "+3V3" {
		t.Fatalf("got %v", toks)
	}
}
