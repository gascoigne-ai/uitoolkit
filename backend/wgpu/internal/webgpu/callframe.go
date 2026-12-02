package webgpu

import (
	"runtime"
	"unsafe"
)

// A callFrame pins the Go memory one call into wgpu-native reads: the
// descriptor and everything it points to. A descriptor is a Go struct with real
// pointer fields, used for one call.
//
// The invariant of the package: C keeps no Go pointer after a call returns. So
// release is deferred in the function that makes the call. The asynchronous
// calls release only when their wait ends, which is later than the invariant
// asks for and costs nothing.
//
// Pinning was chosen over copying descriptors into C memory, which would need a
// malloc, a free and a second layout of every descriptor.
type callFrame struct {
	pinner runtime.Pinner
}

// pin keeps what pointer points to alive and in place until release.
func (frame *callFrame) pin(pointer any) { frame.pinner.Pin(pointer) }

// stringView copies text into pinned memory and describes it with an explicit
// length.
func (frame *callFrame) stringView(text string) stringView {
	if text == "" {
		return stringView{}
	}
	data := []byte(text)
	frame.pin(&data[0])
	return stringView{Data: unsafe.Pointer(&data[0]), Length: uintptr(len(data))}
}

func (frame *callFrame) release() { frame.pinner.Unpin() }
