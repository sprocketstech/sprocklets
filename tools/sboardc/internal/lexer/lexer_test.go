package lexer_test

import (
	"strings"
	"testing"

	"sprockets.tech/sprocklets/sboardc/internal/lexer"
	"sprockets.tech/sprocklets/sboardc/internal/token"
)

func TestSignedNets(t *testing.T) {
	l := lexer.New(`use r from +5V to +3V3`)
	var nets []string
	for {
		tok := l.Next()
		if tok.Type == token.EOF {
			break
		}
		if tok.Type == token.IDENT && strings.HasPrefix(tok.Literal, "+") {
			nets = append(nets, tok.Literal)
		}
	}
	if len(nets) != 2 || nets[0] != "+5V" || nets[1] != "+3V3" {
		t.Fatalf("got %v", nets)
	}
}
