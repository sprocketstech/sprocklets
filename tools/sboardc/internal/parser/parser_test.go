package parser_test

import (
	"testing"

	"sprockets.tech/sprocklets/sboardc/internal/parser"
)

func TestParseComponent(t *testing.T) {
	src := `component 10kresistor {
    kind resistor
    value 10k
    variant smt_0805 {
        footprint R_0805
        mfg Yageo
        mfg_part X
        mouser 123
        desc "RES 10K"
    }
}`
	f, err := parser.Parse("test.part", src)
	if err != nil {
		t.Fatal(err)
	}
	if f.Part == nil {
		t.Fatal("expected component")
	}
	if f.Part.Name != "10kresistor" || f.Part.Kind != "resistor" {
		t.Fatalf("unexpected component: %+v", f.Part)
	}
	if len(f.Part.Variants) != 1 {
		t.Fatalf("variants: %d", len(f.Part.Variants))
	}
}

func TestParseBoard(t *testing.T) {
	src := `board G-LED-5V {
    form 1su_wtiny
    include cog_base
    use 10kresistor from +5V to GND
    firmware sprk "firmware/G-LED-5V/G-LED-5V.sprk"
    build smt { variant smt_0805 }
}`
	f, err := parser.Parse("test.sboard", src)
	if err != nil {
		t.Fatal(err)
	}
	if f.Board == nil {
		t.Fatal("expected board")
	}
	b := f.Board
	if b.Name != "G-LED-5V" || b.Form != "1su_wtiny" {
		t.Fatalf("board: %+v", b)
	}
	if len(b.Uses) != 1 || b.Uses[0].Part != "10kresistor" {
		t.Fatalf("uses: %+v", b.Uses)
	}
}
