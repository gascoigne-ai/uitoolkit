//go:build (linux || darwin) && (amd64 || arm64)

package wgpuwindow

import (
	"context"
	"errors"
	"fmt"
	"image"
	"slices"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	wgpurender "github.com/gascoigne-ai/uitoolkit/renderer/wgpu"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/install"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// requestTimeout bounds the wait for an adapter and a device.
const requestTimeout = time.Minute

// nativeSurface is the presenter port over a surface of wgpu-native. It makes
// the instance, the adapter and the device the surface and the renderer use, as
// a program that embeds the renderer does: wgpurender is given the device and
// draws into the encoder and the view of each frame.
type nativeSurface struct {
	library *webgpu.Library
	surface webgpu.Surface
	adapter webgpu.Adapter
	// about is what the adapter told of itself, converted once.
	about  Adapter
	device webgpu.Device
	queue  webgpu.Queue
	// renderer is the Device of the window. The Window releases it, ahead of
	// close.
	renderer *wgpurender.Device
	// choice is made when the window is, for the renderer is made for the
	// format of its views.
	choice surfaceChoice
	// size is that of the last configure, zero before the first, and held is the
	// texture acquired and not yet presented, zero when there is none.
	size image.Point
	held webgpu.Texture
	// captureUsage and capture are those of settings.
	captureUsage webgpu.TextureUsage
	capture      func(webgpu.Texture, webgpu.TextureFormat, image.Point)
	// undo releases what was made, the last first.
	undo []func()
}

// openSurface loads wgpu-native and makes a surface of the window, a device
// that can show it and the renderer on that device. backends is the graphics API
// of the system.
func openSurface(asked settings, backends webgpu.InstanceBackend, source webgpu.SurfaceSource) (*nativeSurface, error) {
	library, libraryPath, err := loadLibrary(asked, install.Resolve, webgpu.Load)
	if err != nil {
		return nil, err
	}
	native := &nativeSurface{library: library, captureUsage: asked.captureUsage, capture: asked.capture}
	if err := native.open(libraryPath, backends, source); err != nil {
		native.close()
		return nil, err
	}
	return native, nil
}

// loadLibrary resolves the wgpu-native the settings ask for, which may download
// it, and loads it. It returns the path it loaded, for the renderer is to
// load the same file: with no path it would look for the platform's name and
// load a second copy, or none.
func loadLibrary(asked settings,
	resolve func(context.Context, install.Request) (install.Library, error),
	load func(string) (*webgpu.Library, error)) (*webgpu.Library, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), install.InstallTimeout)
	defer cancel()
	found, err := resolve(ctx, install.Request{Path: asked.libraryPath, NoDownload: asked.noDownload})
	if err != nil {
		return nil, "", err
	}
	library, err := load(found.Path)
	if err != nil && found.Origin == install.OriginSearchPath {
		return nil, "", fmt.Errorf("%w (downloads are off, by NoDownload or %s=1: turn them on, give LibraryPath or %s, or run make wgpu-native)",
			err, install.NoDownloadVariable, install.LibraryVariable)
	}
	return library, found.Path, err
}

func (native *nativeSurface) open(libraryPath string, backends webgpu.InstanceBackend, source webgpu.SurfaceSource) error {
	library := native.library
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	instance, err := library.CreateInstance(backends)
	if err != nil {
		return err
	}
	native.undo = append(native.undo, func() { library.ReleaseInstance(instance) })
	// wgpu-native ends the process when a surface is made by an instance with no
	// driver behind it, so one is asked for any adapter first.
	found, _, err := library.RequestAdapter(ctx, instance, webgpu.AdapterOptions{})
	if err != nil {
		return err
	}
	library.ReleaseAdapter(found)
	surface, err := library.CreateSurface(instance, source)
	if err != nil {
		return err
	}
	native.surface = surface
	adapter, info, err := library.RequestAdapter(ctx, instance, webgpu.AdapterOptions{CompatibleSurface: surface})
	if err != nil {
		library.ReleaseSurface(surface)
		return err
	}
	native.adapter = adapter
	native.about = adapterOf(info)
	// The surface goes before the adapter and the instance.
	native.undo = append(native.undo,
		func() { library.ReleaseAdapter(adapter) }, func() { library.ReleaseSurface(surface) })
	capabilities, err := library.SurfaceCapabilities(surface, adapter)
	if err != nil {
		return err
	}
	if native.choice, err = chooseSurface(capabilities); err != nil {
		return fmt.Errorf("adapter %s: %w", info.Device, err)
	}
	device, queue, err := library.RequestDevice(ctx, instance, adapter, webgpu.DeviceOptions{Label: "wgpu window"})
	if err != nil {
		return err
	}
	native.device, native.queue = device, queue
	native.undo = append(native.undo, func() {
		library.ReleaseQueue(queue)
		library.ReleaseDevice(device)
	})
	native.renderer, err = wgpurender.NewDevice(wgpurender.NewNative[wgpurender.NativeDevice](uintptr(device)),
		wgpurender.NewNative[wgpurender.NativeQueue](uintptr(queue)), native.choice.drawFormat, wgpurender.LibraryPath(libraryPath))
	return err
}

// reported is the errors the device has given on its own since the last call.
func (native *nativeSurface) reported() error {
	return errors.Join(native.library.DeviceErrors(native.device)...)
}

// configure implements presenter. wgpu-native ends the process when a surface
// that takes nothing is configured, which is what one whose window is gone is,
// so what it takes is read each time.
func (native *nativeSurface) configure(pixels image.Point) error {
	capabilities, err := native.library.SurfaceCapabilities(native.surface, native.adapter)
	if err != nil {
		return err
	}
	if !slices.Contains(capabilities.Formats, native.choice.format) {
		return fmt.Errorf("the surface no longer lists format %d among its %d: is its window gone?",
			native.choice.format, len(capabilities.Formats))
	}
	err = native.library.ConfigureSurface(native.surface, native.device, webgpu.SurfaceConfiguration{
		Format: native.choice.format, ViewFormat: native.choice.viewFormat, AlphaMode: native.choice.alpha,
		Usage: webgpu.TextureUsageRenderAttachment | native.captureUsage&capabilities.Usages,
		Width: uint32(pixels.X), Height: uint32(pixels.Y),
	})
	if err != nil {
		return err
	}
	native.size = pixels
	return native.reported()
}

// acquire implements presenter.
func (native *nativeSurface) acquire() (webgpu.SurfaceAction, error) {
	texture, action, err := native.library.CurrentTexture(native.surface)
	native.held = texture
	return action, err
}

// present implements presenter. The frame is the texture cleared to opaque
// black with the UI laid over it.
func (native *nativeSurface) present(draw func(render.Canvas) bool) error {
	library, texture := native.library, native.held
	// The texture goes after the present, and before the surface is configured
	// again or released.
	defer func() {
		library.ReleaseTexture(texture)
		native.held = 0
	}()
	view, err := library.CreateViewAs(texture, native.choice.viewFormat)
	if err != nil {
		return err
	}
	defer library.ReleaseTextureView(view)
	encoder, err := library.CreateCommandEncoder(native.device)
	if err != nil {
		return err
	}
	// After an error the encoder is released unfinished, as End asks.
	defer library.ReleaseCommandEncoder(encoder)
	if err := native.encode(encoder, view, draw); err != nil {
		return err
	}
	commands, err := library.Finish(encoder)
	if err != nil {
		return err
	}
	defer library.ReleaseCommandBuffer(commands)
	// wgpu-native ends the process on a submit of commands that failed to
	// encode. The loss of the device is among these errors too.
	if err := native.reported(); err != nil {
		return err
	}
	library.Submit(native.queue, commands)
	if native.capture != nil {
		native.capture(texture, native.choice.format, native.size)
	}
	if err := library.Present(native.surface); err != nil {
		return err
	}
	return native.reported()
}

func (native *nativeSurface) encode(encoder webgpu.CommandEncoder, view webgpu.TextureView, draw func(render.Canvas) bool) error {
	pass, err := native.library.BeginRenderPass(encoder, webgpu.RenderPassOptions{
		Label: "wgpu window clear", Target: view, Clear: webgpu.Color{A: 1},
	})
	if err != nil {
		return err
	}
	native.library.EndPass(pass)
	native.library.ReleaseRenderPassEncoder(pass)
	// The size of the surface, not of the canvas the host's Layout asked for:
	// the renderer asks for the size of the view, and a UI layer smaller than
	// it leaves its edges without UI.
	if err := native.renderer.Resize(native.size.X, native.size.Y); err != nil {
		return err
	}
	canvas, err := native.renderer.Begin(wgpurender.NewNative[wgpurender.NativeEncoder](uintptr(encoder)),
		wgpurender.ViewTarget{View: wgpurender.NewNative[wgpurender.NativeView](uintptr(view))})
	if err != nil {
		return err
	}
	return native.renderer.End(draw(canvas))
}

// describe implements presenter.
func (native *nativeSurface) describe() (Adapter, string) {
	return native.about, native.library.Version()
}

// close implements presenter.
func (native *nativeSurface) close() {
	if native.held != 0 {
		native.library.ReleaseTexture(native.held)
		native.held = 0
	}
	if native.size != (image.Point{}) {
		native.library.UnconfigureSurface(native.surface)
	}
	for _, release := range slices.Backward(native.undo) {
		release()
	}
	native.undo = nil
}
