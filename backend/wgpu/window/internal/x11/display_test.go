package x11

import (
	"strings"
	"testing"
)

// With DISPLAY set, a refused connection (Xvfb resetting between two tests)
// was reported as "is DISPLAY set?", which sent the reader the wrong way.
func TestDisplayErrorSaysWhetherDISPLAYIsSet(t *testing.T) {
	tests := []struct {
		name, display, want, notWant string
	}{
		{"unset", "", "DISPLAY is not set", ""},
		{"set but refused", ":99", `cannot open X display ":99"`, "is DISPLAY set"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := displayError(test.display).Error()
			if !strings.Contains(got, test.want) || test.notWant != "" && strings.Contains(got, test.notWant) {
				t.Fatalf("displayError(%q) = %q, want it to say %q", test.display, got, test.want)
			}
		})
	}
}
