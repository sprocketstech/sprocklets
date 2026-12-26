package parser_test

import (
	"os"
	"path/filepath"
	"testing"

	"sprockets.tech/sprocklets/sboardc/internal/parser"
)

func TestParseComponent(t *testing.T) {
	src := `component 10kresistor {
    kind resistor
    value 10k
    pin 1 A
    pin 2 B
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
	if f.Part == nil || len(f.Part.Pins) != 2 {
		t.Fatalf("expected pins: %+v", f.Part)
	}
}

func TestParseBoard(t *testing.T) {
	src := `board G-LED-5V {
    form 2su_wtiny
    include cog_base

    nets { LED1 }

    components {
        R1 : 1kresistor
    }

    connect {
        R1.1 -> net LED1
    }

    firmware sprk "firmware/G-LED-5V.sprk"
    build tht { variant tht }
}`
	f, err := parser.Parse("test.sboard", src)
	if err != nil {
		t.Fatal(err)
	}
	if f.Board == nil || len(f.Board.Components) != 1 {
		t.Fatalf("board: %+v", f.Board)
	}
	if len(f.Board.Connect) != 1 {
		t.Fatalf("connect: %+v", f.Board.Connect)
	}
}

func TestParseGLED5VFile(t *testing.T) {
	path := filepath.Join(repoRoot(t), "boards", "cogs", "G-LED-5V", "G-LED-5V.sboard")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Skip(err)
	}
	if _, err := parser.Parse(path, string(src)); err != nil {
		t.Fatal(err)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "components")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repo root not found")
		}
		dir = parent
	}
}

func TestParseBuildOmit(t *testing.T) {
	src := `board C-X {
    components { J1 : pwr_in_8 }
    build tht { variant tht }
    build usb { variant tht omit J1 R1 }
}`
	f, err := parser.Parse("test.sboard", src)
	if err != nil {
		t.Fatal(err)
	}
	b := f.Board.Builds
	if len(b) != 2 || len(b[0].Omit) != 0 || len(b[1].Omit) != 2 || b[1].Omit[0] != "J1" || b[1].Omit[1] != "R1" {
		t.Fatalf("builds: %+v", b)
	}
	if _, err := parser.Parse("bad.sboard", "board C-X { build usb { variant tht omit } }"); err == nil {
		t.Fatal("expected error for empty omit")
	}
}

func TestParseBuildUnpublished(t *testing.T) {
	src := `board C-X {
    build tht { variant tht }
    build smd { variant smt_0402 unpublished }
    build usb { variant tht omit J1 unpublished }
}`
	f, err := parser.Parse("test.sboard", src)
	if err != nil {
		t.Fatal(err)
	}
	b := f.Board.Builds
	if b[0].Unpublished || !b[1].Unpublished || !b[2].Unpublished || len(b[2].Omit) != 1 {
		t.Fatalf("builds: %+v %+v %+v", b[0], b[1], b[2])
	}
	if _, err := parser.Parse("bad.sboard", "board C-X { build usb { variant tht unpublishd } }"); err == nil {
		t.Fatal("expected error for a misspelled flag")
	}
}
