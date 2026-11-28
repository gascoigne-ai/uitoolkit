package wgpurender

import (
	"errors"
	"fmt"
	"image"
	"math/bits"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// offscreenFormat is the format of every offscreen. It is not sRGB: the
// reference blends in gamma space.
const offscreenFormat = webgpu.TextureFormatRGBA8Unorm

// targetKind tells an offscreen from the view a frame ends on.
type targetKind uint8

const (
	targetOffscreen targetKind = iota
	targetMain
)

// targetState is whether a target may still be used.
type targetState uint8

const (
	targetLive targetState = iota
	// targetReleased is an offscreen after Release.
	targetReleased
	// targetEnded is the main target of a frame that has ended.
	targetEnded
)

// target is a texture view that passes draw on. A canvas and its Subs share it.
type target struct {
	kind  targetKind
	state targetState
	// texture is zero for the main target, whose view the host owns.
	texture webgpu.Texture
	view    webgpu.TextureView
	format  webgpu.TextureFormat
	size    image.Point
}

// pass draws the instances first to first+count of its list on one target.
type pass struct {
	target       *target
	load         loadOp
	first, count uint32
}

// frame is the commands recorded since the last submit. It is encoded as the
// offscreen passes in the order they were recorded and then the one main pass,
// whatever order the operations of the two came in.
type frame struct {
	offscreenPasses    []pass
	offscreenInstances []instance
	// main is the target of the open frame; nil when no frame is open.
	main          *target
	mainInstances []instance
	// cursor is where in the instance buffer the next encode writes. Within an
	// open frame it only advances, so what commands not yet submitted may read
	// is never overwritten.
	cursor uint64
}

// record adds one instance on a target; consecutive ones on a target share a
// pass.
func (frame *frame) record(on *target, one instance) {
	if on.kind == targetMain {
		frame.mainInstances = append(frame.mainInstances, one)
		return
	}
	if last := len(frame.offscreenPasses) - 1; last < 0 || frame.offscreenPasses[last].target != on {
		frame.offscreenPasses = append(frame.offscreenPasses, pass{target: on, first: uint32(len(frame.offscreenInstances))})
	}
	frame.offscreenPasses[len(frame.offscreenPasses)-1].count++
	frame.offscreenInstances = append(frame.offscreenInstances, one)
}

// clear starts a pass that clears an offscreen, unless the last pass has just
// done so.
func (frame *frame) clear(on *target) {
	if last := len(frame.offscreenPasses) - 1; last >= 0 {
		before := frame.offscreenPasses[last]
		if before.target == on && before.load == loadClear && before.count == 0 {
			return
		}
	}
	first := uint32(len(frame.offscreenInstances))
	frame.offscreenPasses = append(frame.offscreenPasses, pass{target: on, load: loadClear, first: first})
}

// beginFrame opens a frame that ends on view, which keeps what it holds, and
// returns the canvas of it. An sRGB format is refused.
func (device *Device) beginFrame(view webgpu.TextureView, format webgpu.TextureFormat, size image.Point) (render.Canvas, error) {
	switch {
	case device.frame.main != nil:
		return nil, errors.New("begin frame: a frame is open")
	case format == webgpu.TextureFormatRGBA8UnormSrgb || format == webgpu.TextureFormatBGRA8UnormSrgb:
		return nil, fmt.Errorf("begin frame: format %d is sRGB; give a view that is not, the colors are blended as they are", format)
	case size.X < 1 || size.Y < 1:
		return nil, fmt.Errorf("begin frame: size %v is empty", size)
	}
	main := &target{kind: targetMain, view: view, format: format, size: size}
	device.frame.main, device.frame.cursor = main, 0
	return &canvas{device: device, target: main, clip: image.Rectangle{Max: size}}, nil
}

// endFrame submits the offscreen passes and the main pass of the open frame and
// closes it. On an error nothing was submitted and what was recorded is gone.
func (device *Device) endFrame() error {
	main := device.frame.main
	if main == nil {
		return errors.New("end frame: no frame is open")
	}
	passes, instances := device.frame.offscreenPasses, device.frame.offscreenInstances
	if count := uint32(len(device.frame.mainInstances)); count > 0 {
		passes = append(passes, pass{target: main, first: uint32(len(instances)), count: count})
		instances = append(instances, device.frame.mainInstances...)
	}
	err := device.encode(passes, instances, nil)
	device.dropRecorded()
	device.frame.mainInstances = device.frame.mainInstances[:0]
	device.frame.main, main.state = nil, targetEnded
	if err != nil {
		return fmt.Errorf("end frame: %w", err)
	}
	device.releaseDeferred()
	return nil
}

// flush submits the offscreen passes, and then the copy, without the main pass
// of an open frame, which stays pending.
func (device *Device) flush(copied *readbackCopy) error {
	open := device.frame.main != nil
	if !open {
		device.frame.cursor = 0
	}
	err := device.encode(device.frame.offscreenPasses, device.frame.offscreenInstances, copied)
	device.dropRecorded()
	if err != nil {
		return err
	}
	// The pending main pass may name what was released, so an open frame
	// releases nothing until it ends.
	if !open {
		device.releaseDeferred()
	}
	return nil
}

func (device *Device) dropRecorded() {
	device.frame.offscreenPasses = device.frame.offscreenPasses[:0]
	device.frame.offscreenInstances = device.frame.offscreenInstances[:0]
}

// encode submits passes over instances in one go, with one write of the
// instance buffer at the cursor.
func (device *Device) encode(passes []pass, instances []instance, copied *readbackCopy) error {
	if len(passes) == 0 && copied == nil {
		return nil
	}
	work := encodeWork{instances: instanceBytes(instances), copy: copied, passes: make([]encodedPass, len(passes))}
	for i, one := range passes {
		work.passes[i] = encodedPass{view: one.target.view, load: one.load, first: one.first, count: one.count}
		if one.count == 0 {
			continue
		}
		pipeline, err := device.pipelines.get(device.port, pipelineKey{format: one.target.format, samples: 1})
		if err != nil {
			return err
		}
		work.passes[i].pipeline = pipeline
	}
	if len(work.instances) > 0 {
		if err := device.reserve(device.frame.cursor + uint64(len(work.instances))); err != nil {
			return err
		}
		work.buffer, work.offset = device.buffer, device.frame.cursor
	}
	if err := device.port.submit(work); err != nil {
		return err
	}
	device.frame.cursor += uint64(len(work.instances))
	return nil
}

// reserve makes the instance buffer hold need bytes: when it does not, a new
// one of the next power of two takes its place. It never shrinks.
func (device *Device) reserve(need uint64) error {
	if need <= device.capacity {
		return nil
	}
	capacity := uint64(1) << bits.Len64(need-1)
	buffer, err := device.port.newBuffer(capacity, bufferInstances)
	if err != nil {
		return fmt.Errorf("instance buffer of %d bytes: %w", capacity, err)
	}
	if device.buffer != 0 {
		device.deferred = append(device.deferred, release{buffer: device.buffer})
	}
	device.buffer, device.capacity = buffer, capacity
	return nil
}

func (device *Device) releaseDeferred() {
	for _, gone := range device.deferred {
		device.port.release(gone)
	}
	device.deferred = device.deferred[:0]
}
