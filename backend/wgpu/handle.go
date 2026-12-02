package wgpurender

// The handles of a host that embeds the renderer are opaque: structs that hold
// the C pointer, so that a host cannot convert one into another kind or into
// an integer by accident, and so that no uintptr is in the exported API. The
// zero value of each is none, which NewDevice and Begin refuse. They are
// comparable and are never dereferenced or turned into an unsafe.Pointer here;
// the renderer converts one to the binding's own type only inside NewDevice and
// Begin (checkHost, hostFrameOf), with no accessor back.

// NativeDevice is the host's WGPUDevice. Make one with NewNative.
type NativeDevice struct{ raw uintptr }

// NativeQueue is the host's WGPUQueue, that of the device. Make one with
// NewNative.
type NativeQueue struct{ raw uintptr }

// NativeEncoder is a WGPUCommandEncoder of the host's. Make one with
// NewNative.
type NativeEncoder struct{ raw uintptr }

// NativeView is a WGPUTextureView of the host's. Make one with NewNative.
type NativeView struct{ raw uintptr }

// NewNative is the handle of kind H for raw, the C pointer of a WGPUDevice,
// WGPUQueue, WGPUCommandEncoder or WGPUTextureView, as the host's own binding
// of wgpu-native holds it: NewNative[NativeDevice](uintptr(device)). The kind
// is the type argument; it is not checked, and nor is raw past being non-zero
// (zero is the none that NewDevice and Begin refuse).
//
// It is the one unsafe boundary of the API, and so the one exception to the rule
// that no exported name takes a uintptr. Raw has to be a live handle of that kind
// from the pinned wgpu-native (v29.0.1.1) that the host loaded: a handle that is
// not what its type says crashes in C, where nothing can catch it.
func NewNative[H NativeDevice | NativeQueue | NativeEncoder | NativeView](raw uintptr) H {
	return H(struct{ raw uintptr }{raw})
}
