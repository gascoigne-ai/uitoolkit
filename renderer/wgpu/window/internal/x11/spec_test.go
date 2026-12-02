package x11

import (
	"encoding/binary"
	"testing"
)

func TestNormalHintsBytes(t *testing.T) {
	tests := []struct {
		name                            string
		spec                            Spec
		none                            bool
		flags                           uint64
		minWidth, minHeight, maxW, maxH uint32
	}{
		{name: "a fixed window holds its size as minimum and maximum",
			spec:  Spec{Width: 450, Height: 302},
			flags: pMinSize | pMaxSize, minWidth: 450, minHeight: 302, maxW: 450, maxH: 302},
		{name: "a fixed window ignores its minimum",
			spec:  Spec{Width: 450, Height: 302, MinWidth: 100, MinHeight: 50},
			flags: pMinSize | pMaxSize, minWidth: 450, minHeight: 302, maxW: 450, maxH: 302},
		{name: "a resizable window with no minimum has no hints", spec: Spec{Width: 450, Height: 302, Resizable: true}, none: true},
		{name: "a resizable window hints its minimum",
			spec:  Spec{Width: 450, Height: 302, MinWidth: 150, MinHeight: 90, Resizable: true},
			flags: pMinSize, minWidth: 150, minHeight: 90},
		{name: "a minimum of one side leaves the other at 0",
			spec:  Spec{Width: 450, Height: 302, MinWidth: 150, Resizable: true},
			flags: pMinSize, minWidth: 150},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			hints := normalHints(test.spec)
			if test.none {
				if hints != nil {
					t.Errorf("hints %v, want none", hints)
				}
				return
			}
			if len(hints) != sizeofSizeHints {
				t.Fatalf("%d bytes of hints, want %d", len(hints), sizeofSizeHints)
			}
			got := [5]uint64{
				binary.LittleEndian.Uint64(hints[offsetHintFlags:]),
				uint64(binary.LittleEndian.Uint32(hints[offsetHintMinWidth:])), uint64(binary.LittleEndian.Uint32(hints[offsetHintMinHeight:])),
				uint64(binary.LittleEndian.Uint32(hints[offsetHintMaxWidth:])), uint64(binary.LittleEndian.Uint32(hints[offsetHintMaxHeight:])),
			}
			want := [5]uint64{test.flags, uint64(test.minWidth), uint64(test.minHeight), uint64(test.maxW), uint64(test.maxH)}
			if got != want {
				t.Errorf("flags, min and max %v, want %v", got, want)
			}
		})
	}
}
