package emit

import "testing"

func TestBOMPaths(t *testing.T) {
	bin := "/repo/bin"
	if got := BOMDir(bin, "G-LED-5V", "smt_0805"); got != "/repo/bin/G-LED-5V/0805" {
		t.Fatalf("BOMDir smt_0805: %q", got)
	}
	if got := BOMDir(bin, "G-LED-5V", "tht"); got != "/repo/bin/G-LED-5V/tht" {
		t.Fatalf("BOMDir tht: %q", got)
	}
	if got := BOMPath(bin, "G-LED-5V", "smt_0402"); got != "/repo/bin/G-LED-5V/0402/G-LED-5V.bom.xlsx" {
		t.Fatalf("BOMPath: %q", got)
	}
}
