package webgpu

import "fmt"

// AdapterInfo describes an adapter, in Go memory.
type AdapterInfo struct {
	Vendor       string
	Architecture string
	Device       string
	Description  string
	Backend      BackendType
	Type         AdapterType
	VendorID     uint32
	DeviceID     uint32
}

// AdapterOptions says which adapter is wanted; the zero value leaves the choice
// to wgpu-native.
type AdapterOptions struct {
	// ForceFallback asks for the software adapter.
	ForceFallback bool
	Backend       BackendType
}

// DeviceOptions describes a device. The device always gets the handlers for
// uncaptured errors and for its loss; what they receive is kept for
// DeviceErrors.
type DeviceOptions struct {
	Label string
	// OnError, when set, is also called with each of those errors, inside the C
	// callback. It must not call into the library.
	OnError func(DeviceError)
}

// DeviceError is an error a device reported on its own: a validation error that
// no error scope caught, or the loss of the device.
type DeviceError struct {
	Lost    bool
	Code    uint32
	Message string
}

// Error describes the error with the message of wgpu-native.
func (err DeviceError) Error() string {
	what := "error type"
	if err.Lost {
		what = "lost, reason"
	}
	return fmt.Sprintf("wgpu device %s %d: %s", what, err.Code, err.Message)
}

// TextureOptions describes a two-dimensional texture of one mip level and one
// sample.
type TextureOptions struct {
	Label  string
	Width  uint32
	Height uint32
	Format TextureFormat
	Usage  TextureUsage
}

// BufferOptions describes a buffer.
type BufferOptions struct {
	Label string
	Size  uint64
	Usage BufferUsage
}

// RenderPassOptions describes a pass that clears one color target and stores
// what it draws.
type RenderPassOptions struct {
	Label  string
	Target TextureView
	Clear  Color
}

// CopyRegion is the part of a texture, from its origin, that is copied into a
// buffer, and how its rows lie there. BytesPerRow is a multiple of 256.
type CopyRegion struct {
	Width       uint32
	Height      uint32
	BytesPerRow uint32
}

// maxDeviceErrors is how many errors of one device are kept until DeviceErrors
// reads them; the rest are only counted.
const maxDeviceErrors = 16
