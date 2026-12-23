package emit

import (
	"path/filepath"
	"testing"
)

func TestBOMPaths(t *testing.T) {
	bin := filepath.Join("repo", "bin")
	cases := []struct {
		build, want string
	}{
		{"smt_0805", filepath.Join(bin, "G-LED-5V", "G-LED-5V-0805.bom.xlsx")},
		{"tht", filepath.Join(bin, "G-LED-5V", "G-LED-5V-tht.bom.xlsx")},
		{"smt_0402", filepath.Join(bin, "G-LED-5V", "G-LED-5V-0402.bom.xlsx")},
	}
	for _, c := range cases {
		if got := BOMPath(bin, "G-LED-5V", c.build); got != c.want {
			t.Fatalf("BOMPath %s: got %q, want %q", c.build, got, c.want)
		}
	}
}
