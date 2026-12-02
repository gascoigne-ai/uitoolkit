package webgpu

import (
	"strings"
	"testing"
	"unsafe"
)

func TestStringViewRoundTripsWithACap(t *testing.T) {
	long := strings.Repeat("x", maxStringBytes)
	tests := []struct {
		name string
		text string
		want string
	}{
		{"empty", "", ""},
		{"ascii", "label", "label"},
		{"utf-8", "żółć ✓", "żółć ✓"},
		{"with a zero byte, as the length is explicit", "a\x00b", "a\x00b"},
		{"at the cap", long, long},
		{"past the cap", long + "y", long},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var frame callFrame
			defer frame.release()

			view := frame.stringView(test.text)

			if view.Length != uintptr(len(test.text)) {
				t.Errorf("length %d, want %d", view.Length, len(test.text))
			}
			if got := copyString(view); got != test.want {
				t.Errorf("copied %d bytes %.20q, want %d bytes %.20q", len(got), got, len(test.want), test.want)
			}
		})
	}
}

func TestStringFromCStopsAtTheZeroByteOrTheCap(t *testing.T) {
	terminated := []byte("name\x00junk")
	unterminated := []byte(strings.Repeat("x", maxStringBytes+8))
	tests := []struct {
		name string
		view stringView
		want int
	}{
		{"null", stringView{nil, ^uintptr(0)}, 0},
		{"no data with a length", stringView{nil, 5}, 0},
		{"zero terminated", stringView{unsafe.Pointer(&terminated[0]), ^uintptr(0)}, 4},
		{"no zero within the cap", stringView{unsafe.Pointer(&unterminated[0]), ^uintptr(0)}, maxStringBytes},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := copyString(test.view); len(got) != test.want {
				t.Errorf("copied %d bytes, want %d", len(got), test.want)
			}
		})
	}
}
