//go:build (darwin || linux) && (amd64 || arm64)

// Surfaces, the textures of a window. wgpu-native does not report most misuse of
// one: it ends the process. Each method says what it relies on, and the caller
// holds to it.

package webgpu

import (
	"fmt"
	"runtime"
)

// CreateSurface makes the surface of a window. The addresses in source are of
// what source says they are; other ones end the process.
func (library *Library) CreateSurface(instance Instance, source SurfaceSource) (Surface, error) {
	var frame callFrame
	defer frame.release()
	descriptor, err := describeSurface(&frame, source, runtime.GOOS)
	if err != nil {
		return 0, fmt.Errorf("create surface: %w", err)
	}
	return created("surface", library.functions.instanceCreateSurface(instance, descriptor))
}

// SurfaceCapabilities is what surface takes from a device of adapter.
func (library *Library) SurfaceCapabilities(surface Surface, adapter Adapter) (SurfaceCapabilities, error) {
	var frame callFrame
	defer frame.release()
	raw := &surfaceCapabilities{}
	frame.pin(raw)
	if status := library.functions.surfaceGetCapabilities(surface, adapter, raw); status != statusSuccess {
		return SurfaceCapabilities{}, fmt.Errorf("surface capabilities: status %d", status)
	}
	// The arrays belong to wgpu-native until FreeMembers.
	capabilities := copyCapabilities(raw)
	library.functions.surfaceCapabilitiesFreeMembers(*raw)
	return capabilities, nil
}

// ConfigureSurface sets what the textures of surface are, before the first
// CurrentTexture and again for a new size. device is one RequestDevice made on
// the adapter the surface was asked about. No texture of the surface is held:
// one presented but not yet released counts, as releasing it afterwards ends the
// process too. Format, usage and alpha mode are ones SurfaceCapabilities lists.
// A surface that lists no format, which is what one whose window is gone does,
// is not to be configured: that ends the process, also after SurfaceLost.
func (library *Library) ConfigureSurface(surface Surface, device Device, configuration SurfaceConfiguration) error {
	var frame callFrame
	defer frame.release()
	descriptor, err := describeConfiguration(&frame, device, configuration)
	if err != nil {
		return fmt.Errorf("configure surface: %w", err)
	}
	library.functions.surfaceConfigure(surface, descriptor)
	return nil
}

// UnconfigureSurface gives back what ConfigureSurface set up. A surface that is
// not configured stays as it is.
func (library *Library) UnconfigureSurface(surface Surface) {
	library.functions.surfaceUnconfigure(surface)
}

// CurrentTexture acquires the texture of the next frame of a configured surface
// and says what the frame does. The texture is not zero when the action draws.
// The caller then presents it and releases it, in that order, before it
// configures the surface again or releases it. Acquiring again while a texture
// is neither presented nor released ends the process, as does acquiring from a
// surface that is not configured. A texture released without a Present may keep
// its place until the next ConfigureSurface: on Vulkan, after a few of those,
// every frame is a SurfaceSkip.
func (library *Library) CurrentTexture(surface Surface) (Texture, SurfaceAction, error) {
	var frame callFrame
	defer frame.release()
	raw := &surfaceTexture{}
	frame.pin(raw)
	library.functions.surfaceGetCurrentTexture(surface, raw)
	action, unused, err := surfaceFrame(*raw)
	if unused != 0 {
		library.ReleaseTexture(unused)
		return 0, action, err
	}
	return raw.Texture, action, err
}

// Present shows the texture CurrentTexture gave, once the commands that draw
// into it are submitted.
func (library *Library) Present(surface Surface) error {
	if status := library.functions.surfacePresent(surface); status != statusSuccess {
		return fmt.Errorf("present: status %d", status)
	}
	return nil
}

// ReleaseSurface releases a surface, none of whose textures is held: releasing
// it while one is ends the process.
func (library *Library) ReleaseSurface(surface Surface) { library.functions.surfaceRelease(surface) }
