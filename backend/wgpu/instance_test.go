package wgpurender

import (
	"testing"
	"unsafe"
)

// The offsets are the vertex attributes of the shader.
func TestInstanceLayout(t *testing.T) {
	var one instance
	got := []uintptr{
		unsafe.Sizeof(one), unsafe.Offsetof(one.quad), unsafe.Offsetof(one.box),
		unsafe.Offsetof(one.params), unsafe.Offsetof(one.top), unsafe.Offsetof(one.bottom), unsafe.Offsetof(one.kind),
	}
	want := []uintptr{uintptr(instanceSize), 0, 16, 32, 48, 52, 56}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("size and offsets %v, want %v", got, want)
		}
	}
}
