package emit

import "testing"

func TestBOMPaths(t *testing.T) {
	bin := "/repo/bin"
	if got := BOMPath(bin, "G-LED-5V", "smt_0805"); got != "/repo/bin/G-LED-5V/G-LED-5V-0805.bom.xlsx" {
		t.Fatalf("BOMPath smt_0805: %q", got)
	}
	if got := BOMPath(bin, "G-LED-5V", "tht"); got != "/repo/bin/G-LED-5V/G-LED-5V-tht.bom.xlsx" {
		t.Fatalf("BOMPath tht: %q", got)
	}
	if got := BOMPath(bin, "G-LED-5V", "smt_0402"); got != "/repo/bin/G-LED-5V/G-LED-5V-0402.bom.xlsx" {
		t.Fatalf("BOMPath smt_0402: %q", got)
	}
}
