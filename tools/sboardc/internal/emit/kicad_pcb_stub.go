package emit

import "os"

const emptyPCB = `(kicad_pcb
	(version 20260206)
	(generator "sboardc")
	(generator_version "10.0")
	(general
		(thickness 1.6)
	)
	(paper "A4")
	(layers
		(0 "F.Cu" signal)
		(2 "B.Cu" signal)
		(5 "F.SilkS" user "F.Silkscreen")
		(7 "B.SilkS" user "B.Silkscreen")
		(1 "F.Mask" user)
		(3 "B.Mask" user)
		(25 "Edge.Cuts" user)
	)
	(setup
		(pad_to_mask_clearance 0.0508)
	)
	(embedded_fonts no)
)
`

// EnsureEmptyPCB creates a blank board file when none exists yet.
func EnsureEmptyPCB(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	return os.WriteFile(path, []byte(emptyPCB), 0o644)
}
