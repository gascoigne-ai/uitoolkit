// The textures a canvas samples: the pictures of NewImage, and what drawing one
// and a mask share with offscreens drawn as images.

package draw

import (
	"fmt"
	"image"
	imagedraw "image/draw"
	"runtime"
	"sync"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// maxTextureSide is the longest side of a texture on a device of default
// limits, which is what the renderer asks for: WebGPU's maxTextureDimension2D.
const maxTextureSide = 8192

// picture is a render.Image of NewImage: a texture of its own, premultiplied
// RGBA. render.Image has no Release, so the texture goes when the garbage
// collector has taken the picture.
type picture struct {
	device *Device
	size   image.Point
	// source is what the runs point at, which keeps the picture alive for as
	// long as a recorded pass samples it.
	source source
}

var _ render.Image = (*picture)(nil)

// Bounds implements render.Image.
func (p *picture) Bounds() image.Rectangle { return image.Rectangle{Max: p.size} }

// NewImage implements render.Device. It panics when the picture is empty or has
// a side past maxTextureSide, or the GPU makes no texture.
func (device *Device) NewImage(img image.Image) render.Image {
	device.use()
	size := img.Bounds().Size()
	if size.X < 1 || size.Y < 1 || size.X > maxTextureSide || size.Y > maxTextureSide {
		panic(fmt.Sprintf("wgpurender: image of %d by %d pixels", size.X, size.Y))
	}
	pixels := image.NewRGBA(image.Rectangle{Max: size})
	imagedraw.Draw(pixels, pixels.Rect, img, img.Bounds().Min, imagedraw.Src)
	made := &picture{device: device, size: size}
	gone, ok := device.newSampled(size, webgpu.TextureFormatRGBA8Unorm)
	if !ok {
		return made
	}
	device.port.writeTexture(gone.texture, pixels.Pix, pixels.Stride, pixels.Rect)
	made.source.bind = gone.bind
	// Neither the function nor the handles refer to the picture, or it would
	// never be collected.
	runtime.AddCleanup(made, device.collected.add, gone)
	return made
}

// newSampled makes a texture to sample, with its view and bind group. It reports
// false when the GPU device is lost, and panics on any other error: no call that
// needs a texture returns one.
func (device *Device) newSampled(size image.Point, format webgpu.TextureFormat) (release, bool) {
	if device.lost {
		return release{}, false
	}
	texture, view, err := device.port.newTexture(size.X, size.Y, format)
	if err == nil {
		var bind webgpu.BindGroup
		if bind, err = device.port.bindGroup(view); err == nil {
			return release{texture: texture, view: view, bind: bind}, true
		}
		device.port.release(release{texture: texture, view: view})
	}
	if device.checkLost(err) {
		return release{}, false
	}
	panic(fmt.Errorf("wgpurender: texture of %d by %d pixels: %w", size.X, size.Y, err))
}

// sample is what a canvas draws an image from, and the size of the image. It
// panics for an image of another renderer or Device and for the offscreen the
// canvas draws on. It reports false on a lost device.
func (c *canvas) sample(img render.Image) (*source, image.Point, bool) {
	switch from := img.(type) {
	case *picture:
		if from.device == c.device {
			return &from.source, from.size, !c.device.lost
		}
	case *offscreen:
		if from.device == c.device {
			from.use()
			if from.target == c.target {
				panic("wgpurender: an offscreen drawn on itself")
			}
			return c.device.sourceOf(from.target), from.target.size, !c.device.lost
		}
	}
	panic("render: image from another renderer")
}

// sourceOf is what draws an offscreen as an image, with the bind group the first
// time. It is nil on a lost device.
func (device *Device) sourceOf(of *target) *source {
	if of.sampled == nil && !device.lost {
		bind, err := device.port.bindGroup(of.view)
		if err != nil {
			if device.checkLost(err) {
				return nil
			}
			panic(fmt.Errorf("wgpurender: draw an offscreen: %w", err))
		}
		of.sampled = &source{bind: bind, target: of}
	}
	return of.sampled
}

// collector gathers what the cleanups of collected pictures leave to release.
// They run on a goroutine of their own, and releasing there would be the wrong
// one, and might free what a recorded pass names; the next submit takes the
// list instead.
type collector struct {
	mutex sync.Mutex
	gone  []release
}

func (c *collector) add(gone release) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.gone = append(c.gone, gone)
}

func (c *collector) take() []release {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	taken := c.gone
	c.gone = nil
	return taken
}
