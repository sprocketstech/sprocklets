package sch

import (
	"fmt"
	"strings"
	"unicode"
)

// Node is one s-expression atom or list.
type Node struct {
	Atom string
	List []Node
}

func Parse(data []byte) (Node, error) {
	toks, err := tokenize(string(data))
	if err != nil {
		return Node{}, err
	}
	n, _, err := parseOne(toks, 0)
	return n, err
}

func parseOne(toks []string, i int) (Node, int, error) {
	if i >= len(toks) {
		return Node{}, i, fmt.Errorf("unexpected end")
	}
	if toks[i] != "(" {
		return Node{}, i, fmt.Errorf("expected '(' at %d", i)
	}
	i++
	var list []Node
	for i < len(toks) && toks[i] != ")" {
		if toks[i] == "(" {
			sub, ni, err := parseOne(toks, i)
			if err != nil {
				return Node{}, i, err
			}
			list = append(list, sub)
			i = ni
			continue
		}
		list = append(list, Node{Atom: toks[i]})
		i++
	}
	if i >= len(toks) {
		return Node{}, i, fmt.Errorf("unclosed list")
	}
	return Node{List: list}, i + 1, nil
}

func tokenize(s string) ([]string, error) {
	var out []string
	r := []rune(s)
	for i := 0; i < len(r); {
		switch {
		case unicode.IsSpace(r[i]):
			i++
		case r[i] == ';':
			for i < len(r) && r[i] != '\n' {
				i++
			}
		case r[i] == '(' || r[i] == ')':
			out = append(out, string(r[i]))
			i++
		case r[i] == '"':
			i++
			var b strings.Builder
			for i < len(r) && r[i] != '"' {
				if r[i] == '\\' && i+1 < len(r) {
					i++
				}
				b.WriteRune(r[i])
				i++
			}
			if i >= len(r) {
				return nil, fmt.Errorf("unterminated string")
			}
			out = append(out, b.String())
			i++
		default:
			j := i
			for j < len(r) && !unicode.IsSpace(r[j]) && r[j] != '(' && r[j] != ')' {
				j++
			}
			out = append(out, string(r[i:j]))
			i = j
		}
	}
	return out, nil
}

func (n Node) atom(i int) string {
	if i >= len(n.List) {
		return ""
	}
	return n.List[i].Atom
}

func (n Node) find(tag string) (Node, bool) {
	for _, c := range n.List {
		if c.Atom == tag || (len(c.List) > 0 && c.List[0].Atom == tag) {
			return c, true
		}
	}
	return Node{}, false
}

func (n Node) children(tag string) []Node {
	var out []Node
	for _, c := range n.List {
		if len(c.List) > 0 && c.List[0].Atom == tag {
			out = append(out, c)
		}
	}
	return out
}
