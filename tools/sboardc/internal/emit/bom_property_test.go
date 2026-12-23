package emit

import (
	"strings"
	"testing"
)

func TestSetBOMPropertyAddsMissingField(t *testing.T) {
	block := "\t(symbol\n\t\t(lib_id \"Device:R\")\n\t\t(at 10 20 0)\n\t\t(property \"Reference\" \"R1\"\n\t\t)\n\t\t(pin \"1\"\n\t\t)\n\t)"
	got := setBOMProperty(block, "MFG_PART", "ABC-1")
	if !strings.Contains(got, "(property \"MFG_PART\" \"ABC-1\"\n\t\t\t(at 10 20 0)") {
		t.Fatalf("field not added:\n%s", got)
	}
	if strings.Index(got, "MFG_PART") > strings.Index(got, "(pin ") {
		t.Fatal("field must come before the pins")
	}
	got = setBOMProperty(got, "MFG_PART", "ABC-2")
	if strings.Count(got, "MFG_PART") != 1 || !strings.Contains(got, "ABC-2") {
		t.Fatalf("existing field should be updated in place:\n%s", got)
	}
}
