package sch_test

import (
	"os"
	"testing"

	"sprockets.tech/sprocklets/sboardc/internal/sch"
)

func TestParseNetlistGLED(t *testing.T) {
	path := os.Getenv("SBOARD_TEST_NETLIST")
	if path == "" {
		t.Skip("set SBOARD_TEST_NETLIST to a KiCad netlist path")
	}
	nl, err := sch.ParseNetlistFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(nl.Components) < 5 {
		t.Fatalf("expected components, got %d", len(nl.Components))
	}
}
