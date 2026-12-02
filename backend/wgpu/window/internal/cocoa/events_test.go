package cocoa

import "testing"

// Ebitengine takes these three as presses in performKeyEquivalent:, as AppKit
// sends no keyDown: for them.
func TestForcedKeyEquivalent(t *testing.T) {
	tests := []struct {
		name  string
		code  uint16
		flags uint64
		want  bool
	}{
		{"Control+Tab", codeTab, FlagControl, true},
		{"Control+Shift+Tab", codeTab, FlagControl | FlagShift, true},
		{"Control+Escape", codeEscape, FlagControl, true},
		{"Command+Period", codePeriod, FlagCommand, true},
		{"Tab", codeTab, 0, false},
		{"Command+Tab", codeTab, FlagCommand, false},
		{"Control+Period", codePeriod, FlagControl, false},
		{"Command+Q", 0x0C, FlagCommand, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ForcedKeyEquivalent(test.code, test.flags); got != test.want {
				t.Errorf("ForcedKeyEquivalent(%#x, %#x) = %v, want %v", test.code, test.flags, got, test.want)
			}
		})
	}
}
