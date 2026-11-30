//go:build darwin && (amd64 || arm64)

package cocoa

import (
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// A probe of purego, which every size and place of the window goes through: a
// struct of AppKit goes in as an argument and comes back as a result, on amd64
// through objc_msgSend_stret.
func TestObjcRectRoundTrip(t *testing.T) {
	if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation",
		purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
		t.Fatal(err)
	}
	want := rect{point{1.5, -2}, size{640.25, 480}}

	Pool(func() {
		value := objc.Send[objc.ID](objc.ID(objc.GetClass("NSValue")), objc.RegisterName("valueWithRect:"), want)
		got := objc.Send[rect](value, objc.RegisterName("rectValue"))
		if got != want {
			t.Errorf("rectValue = %+v, want %+v", got, want)
		}
	})
}
