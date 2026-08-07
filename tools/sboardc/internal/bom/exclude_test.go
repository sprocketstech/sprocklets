package bom

import (
	"os"
	"strings"
	"testing"

	"sprockets.tech/sprocklets/sboardc/internal/sch"
)

func TestExcludeFromBOM(t *testing.T) {
	cases := []struct {
		name string
		inst sch.CompInst
		want bool
	}{
		{
			name: "logo L1",
			inst: sch.CompInst{
				Ref: "L1", Value: "logo", InBOM: true,
				Footprint: "sprocklets:sprocklets_logo_small",
				LibID:     "sprocklets:logo",
				Fields:    map[string]string{"MFG_PART": "logo"},
			},
			want: true,
		},
		{
			name: "mounting hole",
			inst: sch.CompInst{
				Ref: "H1", InBOM: true,
				Footprint: "MountingHole:MountingHole_3.2mm_M3",
				LibID:     "Mechanical:MountingHole",
			},
			want: true,
		},
		{
			name: "in_bom no",
			inst: sch.CompInst{Ref: "R1", InBOM: false, Fields: map[string]string{}},
			want: true,
		},
		{
			name: "real resistor",
			inst: sch.CompInst{
				Ref: "R1", Value: "10k", InBOM: true,
				Footprint: "Resistor_SMD:R_0805",
				LibID:     "Device:R",
				Fields:    map[string]string{"MFG_PART": "RC0805FR-0710KL"},
			},
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := excludeFromBOM(tc.inst); got != tc.want {
				t.Fatalf("excludeFromBOM() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCollectExcludesLogo(t *testing.T) {
	sch := `(kicad_sch
	(symbol
		(lib_id "sprocklets:logo")
		(in_bom yes)
		(property "Reference" "L1")
		(property "Value" "logo")
		(property "Footprint" "sprocklets:sprocklets_logo_small")
		(property "MFG_PART" "logo")
	)
	(symbol
		(lib_id "Device:R")
		(property "Reference" "R1")
		(property "Value" "10k")
		(property "MFG_PART" "RC0805FR-0710KL")
	)
)`
	dir := t.TempDir()
	path := dir + "/t.kicad_sch"
	if err := os.WriteFile(path, []byte(sch), 0o644); err != nil {
		t.Fatal(err)
	}
	_, lines, err := Collect(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(lines))
	}
	if strings.Contains(lines[0].References, "L1") {
		t.Fatal("logo should be excluded")
	}
}
