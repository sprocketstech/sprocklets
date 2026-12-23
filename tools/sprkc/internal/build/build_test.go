package build_test

import (
	"testing"

	"sprockets.tech/sprocklets/sprkc/internal/build"
)

func TestBoardNameForProject(t *testing.T) {
	tests := []struct {
		dir  string
		want string
	}{
		{"/repo/boards/cogs/G-LED-5V/firmware", "G-LED-5V"},
		{"/repo/firmware/G-LED-5V", "G-LED-5V"},
	}
	for _, tc := range tests {
		if got := build.BoardNameForProject(tc.dir); got != tc.want {
			t.Fatalf("%q: got %q want %q", tc.dir, got, tc.want)
		}
	}
}
