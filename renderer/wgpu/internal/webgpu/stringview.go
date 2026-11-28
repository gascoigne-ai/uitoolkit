package webgpu

import "unsafe"

const (
	// maxStringBytes caps a string copied out of C memory.
	maxStringBytes = 64 << 10
	// strlenLength is WGPU_STRLEN: the view ends at its zero byte, or is null
	// when there is no data. The package never writes it.
	strlenLength = ^uintptr(0)
)

// copyString copies the bytes C describes into a Go string, at most
// maxStringBytes of them. The memory belongs to C and is good only during the
// call or callback that gave the view.
func copyString(view stringView) string {
	if view.Data == nil {
		return ""
	}
	length := view.Length
	if length == strlenLength {
		length = 0
		for length < maxStringBytes && *(*byte)(unsafe.Add(view.Data, length)) != 0 {
			length++
		}
	}
	return string(unsafe.Slice((*byte)(view.Data), min(length, maxStringBytes)))
}
