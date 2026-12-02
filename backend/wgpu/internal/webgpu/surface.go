package webgpu

import (
	"errors"
	"fmt"
	"slices"
	"unsafe"
)

// SurfaceSource is the window a surface draws into: an XlibWindow on Linux or
// a MetalLayer on macOS.
type SurfaceSource interface{ surfaceSource() }

// XlibWindow is a window of an X server: the address of the Display of Xlib
// that reaches it and the ID of the window. Both stay valid until the surface is
// released.
type XlibWindow struct {
	Display uintptr
	Window  uint64
}

// MetalLayer is the address of a CAMetalLayer. It stays valid until the surface
// is released.
type MetalLayer struct{ Layer uintptr }

func (XlibWindow) surfaceSource() {}
func (MetalLayer) surfaceSource() {}

// SurfaceCapabilities is what a surface takes from the adapter it was asked
// about, each list as wgpu-native orders it, the preferred format first. A
// surface whose window is gone lists no format.
type SurfaceCapabilities struct {
	Usages     TextureUsage
	Formats    []TextureFormat
	AlphaModes []CompositeAlphaMode
}

// SurfaceConfiguration says what the textures of a surface are. They are
// presented first in, first out, at the refresh of the screen.
type SurfaceConfiguration struct {
	// Format and AlphaMode come from SurfaceCapabilities; AlphaMode may also be
	// CompositeAlphaModeAuto.
	Format TextureFormat
	// ViewFormat is the format the textures are viewed in, when it is not
	// Format. It may differ from Format only in being sRGB or not.
	ViewFormat    TextureFormat
	Usage         TextureUsage
	Width, Height uint32
	AlphaMode     CompositeAlphaMode
}

// maxSurfaceSide is the longest side of a surface of a device with the default
// limits, which is what RequestDevice asks for.
const maxSurfaceSide = 8192

// maxSurfaceValues caps each list copied out of the capabilities of a surface.
const maxSurfaceValues = 256

// describeSurface is the descriptor of the surface of source on the platform
// goos. wgpu-native ends the process on a source of another platform or a zero
// address, so these are errors here.
func describeSurface(frame *callFrame, source SurfaceSource, goos string) (*surfaceDescriptor, error) {
	var chain *chainedStruct
	switch window := source.(type) {
	case XlibWindow:
		if goos != "linux" {
			return nil, fmt.Errorf("an Xlib window makes no surface on %s", goos)
		}
		if window.Display == 0 || window.Window == 0 {
			return nil, fmt.Errorf("incomplete Xlib source: display %#x, window %#x", window.Display, window.Window)
		}
		xlib := &surfaceSourceXlibWindow{
			Chain: chainedStruct{SType: sTypeSurfaceSourceXlibWindow}, Display: window.Display, Window: window.Window,
		}
		frame.pin(xlib)
		chain = &xlib.Chain
	case MetalLayer:
		if goos != "darwin" {
			return nil, fmt.Errorf("a Metal layer makes no surface on %s", goos)
		}
		if window.Layer == 0 {
			return nil, errors.New("the Metal source has no layer")
		}
		metal := &surfaceSourceMetalLayer{Chain: chainedStruct{SType: sTypeSurfaceSourceMetalLayer}, Layer: window.Layer}
		frame.pin(metal)
		chain = &metal.Chain
	default:
		return nil, errors.New("no window to make a surface of")
	}
	descriptor := &surfaceDescriptor{NextInChain: chain}
	frame.pin(descriptor)
	return descriptor, nil
}

// describeConfiguration is the descriptor of configuration. wgpu-native ends the
// process on a zero format and on a side that is zero or longer than the device
// takes, so these are errors here.
func describeConfiguration(frame *callFrame, device Device, configuration SurfaceConfiguration) (*surfaceConfiguration, error) {
	width, height := configuration.Width, configuration.Height
	if width == 0 || height == 0 || width > maxSurfaceSide || height > maxSurfaceSide {
		return nil, fmt.Errorf("surface of %dx%d: each side is from 1 to %d", width, height, maxSurfaceSide)
	}
	if configuration.Format == 0 {
		return nil, errors.New("surface with no format")
	}
	descriptor := &surfaceConfiguration{
		Device: device, Format: configuration.Format, Usage: configuration.Usage,
		Width: width, Height: height, AlphaMode: configuration.AlphaMode, PresentMode: presentModeFifo,
	}
	if view := configuration.ViewFormat; view != 0 && view != configuration.Format {
		views := &[1]TextureFormat{view}
		frame.pin(views)
		descriptor.ViewFormatCount, descriptor.ViewFormats = 1, &views[0]
	}
	frame.pin(descriptor)
	return descriptor, nil
}

// copyCapabilities copies what raw describes, before wgpu-native frees it.
func copyCapabilities(raw *surfaceCapabilities) SurfaceCapabilities {
	return SurfaceCapabilities{
		Usages:     raw.Usages,
		Formats:    copyList[TextureFormat](raw.Formats, raw.FormatCount),
		AlphaModes: copyList[CompositeAlphaMode](raw.AlphaModes, raw.AlphaModeCount),
	}
}

// copyList copies an array of C into Go, at most maxSurfaceValues of it.
func copyList[T any](data unsafe.Pointer, count uintptr) []T {
	if data == nil {
		return nil
	}
	return slices.Clone(unsafe.Slice((*T)(data), min(count, maxSurfaceValues)))
}

// surfaceFrame is what a frame does with what wgpu-native gave for it. unused
// is a texture the frame does not draw into, which the caller releases.
func surfaceFrame(raw surfaceTexture) (action SurfaceAction, unused Texture, err error) {
	action = surfaceActionFor(raw.Status)
	if action == SurfaceDraw || action == SurfaceDrawThenReconfigure {
		if raw.Texture == 0 {
			return SurfaceFail, 0, fmt.Errorf("surface texture: status %#x with no texture", uint32(raw.Status))
		}
		return action, 0, nil
	}
	if action == SurfaceFail {
		err = fmt.Errorf("surface texture: status %#x", uint32(raw.Status))
	}
	return action, raw.Texture, err
}

// surfaceStatus is WGPUSurfaceGetCurrentTextureStatus.
type surfaceStatus uint32

const (
	surfaceSuccessOptimal    surfaceStatus = 1
	surfaceSuccessSuboptimal surfaceStatus = 2
	surfaceTimeout           surfaceStatus = 3
	surfaceOutdated          surfaceStatus = 4
	surfaceLost              surfaceStatus = 5
	surfaceError             surfaceStatus = 6
	// surfaceOccluded is wgpu-native's own status (wgpu.h): the window is
	// hidden, so there is no texture. It lies far outside the standard range.
	surfaceOccluded surfaceStatus = 0x00030001
)

// SurfaceAction is what a frame does with a surface texture status. The zero
// value fails, so a status nobody listed is an error.
type SurfaceAction uint8

// The actions CurrentTexture tells a frame to take.
const (
	// SurfaceFail comes only with an error.
	SurfaceFail SurfaceAction = iota
	// SurfaceDraw draws into the texture and presents it.
	SurfaceDraw
	// SurfaceDrawThenReconfigure draws, presents, releases the texture and then
	// configures the surface again.
	SurfaceDrawThenReconfigure
	// SurfaceSkip draws and presents nothing in this frame.
	SurfaceSkip
	// SurfaceReconfigureThenSkip configures the surface again and draws nothing
	// in this frame.
	SurfaceReconfigureThenSkip
)

// surfaceActions is indexed by the standard statuses, which are dense. The
// live check of Outdated and Lost needs a window and belongs to the window
// package; here only this table is tested.
var surfaceActions = [...]SurfaceAction{
	surfaceSuccessOptimal:    SurfaceDraw,
	surfaceSuccessSuboptimal: SurfaceDrawThenReconfigure,
	surfaceTimeout:           SurfaceSkip,
	surfaceOutdated:          SurfaceReconfigureThenSkip,
	surfaceLost:              SurfaceReconfigureThenSkip,
	surfaceError:             SurfaceFail,
}

func surfaceActionFor(status surfaceStatus) SurfaceAction {
	// One native status does not fit the array; a second one would make this a
	// table of its own.
	if status == surfaceOccluded {
		return SurfaceSkip
	}
	if int(status) >= len(surfaceActions) {
		return SurfaceFail
	}
	return surfaceActions[status]
}
