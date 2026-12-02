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

// targetKind tells an offscreen from the main target of a frame: the view the
// frame ends on, or the UI layer of an embedded frame.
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
	// texture is zero for a main target on a view that is not the renderer's.
	texture webgpu.Texture
	view    webgpu.TextureView
	format  webgpu.TextureFormat
	size    image.Point
	// sampled is what draws an offscreen as an image, made the first time one
	// is asked for.
	sampled *source
	// mainSampled is whether the main pass of the open frame samples the
	// offscreen as it is now. That pass runs after every offscreen pass, so
	// what it samples is copied aside before the offscreen is written again.
	mainSampled bool
}

// source is a texture that instances of programPicture sample: a picture, a
// path mask, a page of the glyph atlas, an offscreen or a snapshot of one.
type source struct {
	bind webgpu.BindGroup
	// target is the offscreen the texture is, and nil for a texture that
	// nothing draws on.
	target *target
}

// run is consecutive instances of one pass that need no change of pipeline or
// texture.
type run struct {
	program program
	// source is nil for programGeometry.
	source *source
	count  uint32
}

// appendRun adds one instance to runs, in the last run when it fits there, so
// that paint order is kept.
func appendRun(runs []run, from *source) []run {
	wanted := run{program: programGeometry, source: from}
	if from != nil {
		wanted.program = programPicture
	}
	if last := len(runs) - 1; last < 0 || runs[last].source != from {
		runs = append(runs, wanted)
	}
	runs[len(runs)-1].count++
	return runs
}

// pass draws its runs on one target with the instances of its list from first
// on. With copy set it is no render pass but a copy into a snapshot, and has no
// target.
type pass struct {
	target *target
	load   loadOp
	first  uint32
	runs   []run
	copy   *textureCopy
}

// frame is the commands recorded since the last submit. It is encoded as the
// offscreen passes and the copies among them in the order they were recorded and
// then the one main pass, whatever order the operations of the two came in.
type frame struct {
	offscreenPasses    []pass
	offscreenInstances []instance
	// main is the target of the open frame; nil in every other phase.
	main          *target
	mainRuns      []run
	mainInstances []instance
	// cursor is where in the instance buffer the next encode writes. Within an
	// open frame it only advances, so what commands not yet submitted may read
	// is never overwritten.
	cursor uint64
	phase  framePhase
	// host is what the open frame is encoded into when it ends; it is zero in a
	// frame that the renderer submits itself.
	host hostFrame
}

// framePhase is where a Device is between the frames.
type framePhase uint8

const (
	// phaseIdle has no frame open, and nothing the renderer has not submitted
	// reads what it holds.
	phaseIdle framePhase = iota
	// phaseOpen has a frame open: frame.main is its target.
	phaseOpen
	// phaseEncoded is after End: the frame lies in an encoder that the host may
	// not have submitted yet.
	phaseEncoded
	// phaseReleased is after Release.
	phaseReleased
)

// hostFrame is the host's part of a frame: what Begin is given, borrowed until
// End.
//
// End reads the fields and never asks what kind of target it was: a view is
// loaded and kept, a texture cleared, and the format is that of the view.
type hostFrame struct {
	encoder webgpu.CommandEncoder
	view    webgpu.TextureView
	format  webgpu.TextureFormat
	// viewport is the rectangle of the view the UI lies in; zero is all of it.
	viewport image.Rectangle
	load     loadOp
}

// record adds one instance on a target, which samples from when that is not
// nil; consecutive ones on a target share a pass.
func (frame *frame) record(on *target, one instance, from *source) {
	if on.kind == targetMain {
		if from != nil && from.target != nil {
			from.target.mainSampled = true
		}
		frame.mainRuns = appendRun(frame.mainRuns, from)
		frame.mainInstances = append(frame.mainInstances, one)
		return
	}
	if last := len(frame.offscreenPasses) - 1; last < 0 || frame.offscreenPasses[last].target != on {
		frame.offscreenPasses = append(frame.offscreenPasses, pass{target: on, first: uint32(len(frame.offscreenInstances))})
	}
	current := &frame.offscreenPasses[len(frame.offscreenPasses)-1]
	current.runs = appendRun(current.runs, from)
	frame.offscreenInstances = append(frame.offscreenInstances, one)
}

// clear starts a pass that clears an offscreen, unless the last pass has just
// done so.
func (frame *frame) clear(on *target) {
	if last := len(frame.offscreenPasses) - 1; last >= 0 {
		before := frame.offscreenPasses[last]
		if before.target == on && before.load == loadClear && len(before.runs) == 0 {
			return
		}
	}
	first := uint32(len(frame.offscreenInstances))
	frame.offscreenPasses = append(frame.offscreenPasses, pass{target: on, load: loadClear, first: first})
}

// snapshot copies what an offscreen holds into a texture of its own and has the
// main pass sample that, where it sampled the offscreen: the copy runs after
// what was recorded on the offscreen so far and before what comes. One is made
// for each time the offscreen is written after the main pass sampled it, and is
// released when the frame ends.
//
// The main pass was not split instead: it is the frame's one pass on its main
// target, in an embedded frame the pass of the UI layer, encoded after every
// offscreen pass. A write was not refused either, for a program that draws a
// picture, then draws it anew is a valid one.
func (device *Device) snapshot(of *target) {
	of.mainSampled = false
	gone, made := device.newSampled(of.size, offscreenFormat)
	if !made {
		return
	}
	device.frame.offscreenPasses = append(device.frame.offscreenPasses, pass{
		first: uint32(len(device.frame.offscreenInstances)),
		copy:  &textureCopy{from: of.texture, to: gone.texture, width: of.size.X, height: of.size.Y},
	})
	taken := &source{bind: gone.bind}
	for i := range device.frame.mainRuns {
		if device.frame.mainRuns[i].source == of.sampled {
			device.frame.mainRuns[i].source = taken
		}
	}
	// A frame is open, so this is released after it.
	device.deferred = append(device.deferred, gone)
}

// beforeWrite is called before a draw or a clear on a target is recorded.
func (device *Device) beforeWrite(on *target) {
	if on.mainSampled {
		device.snapshot(on)
	}
}

// beginFrame opens a frame that ends on view, which keeps what it holds, and
// returns the canvas of it. An sRGB format is refused.
func (device *Device) beginFrame(view webgpu.TextureView, format webgpu.TextureFormat, size image.Point) (render.Canvas, error) {
	switch {
	case device.frame.phase == phaseOpen:
		return nil, errors.New("begin frame: a frame is open")
	case format == webgpu.TextureFormatRGBA8UnormSrgb || format == webgpu.TextureFormatBGRA8UnormSrgb:
		return nil, fmt.Errorf("begin frame: format %d is sRGB; give a view that is not, the colors are blended as they are", format)
	case size.X < 1 || size.Y < 1:
		return nil, fmt.Errorf("begin frame: size %v is empty", size)
	}
	if device.frame.phase == phaseEncoded {
		if err := device.settle(); err != nil {
			return nil, fmt.Errorf("begin frame: %w", err)
		}
	}
	return device.openFrame(&target{kind: targetMain, view: view, format: format, size: size}), nil
}

// openFrame makes main the target of a new frame and returns its canvas. All
// that was submitted or encoded before may be written over: it has gone to the
// queue.
func (device *Device) openFrame(main *target) render.Canvas {
	device.frame.main, device.frame.phase, device.frame.cursor = main, phaseOpen, 0
	return &canvas{device: device, target: main, clip: image.Rectangle{Max: main.size}}
}

// closeFrame drops what was recorded on the main target of the open frame and
// ends its canvas.
func (device *Device) closeFrame() {
	for _, one := range device.frame.mainRuns {
		if one.source != nil && one.source.target != nil {
			one.source.target.mainSampled = false
		}
	}
	// Cleared, and not only cut: a run keeps its picture from being collected.
	clear(device.frame.mainRuns)
	device.frame.mainRuns = device.frame.mainRuns[:0]
	device.frame.mainInstances = device.frame.mainInstances[:0]
	device.frame.main.state = targetEnded
	device.frame.main, device.frame.host = nil, hostFrame{}
}

// settle ends what an encoded frame held back: the epoch of the glyph atlas, the
// deferred releases and the place of the cursor. The host has by now submitted
// the frame or dropped it. What was recorded since and is not yet submitted
// names pages and views like any recorded pass, so it is submitted first.
func (device *Device) settle() error {
	device.frame.phase = phaseIdle
	return device.flush(nil)
}

// endFrame submits the offscreen passes and the main pass of the open frame and
// closes it. On an error nothing was submitted and what was recorded is gone.
func (device *Device) endFrame() error {
	main := device.frame.main
	if device.frame.phase != phaseOpen || device.frame.host != (hostFrame{}) {
		return errors.New("end frame: no frame is open")
	}
	passes, instances := device.frame.offscreenPasses, device.frame.offscreenInstances
	if len(device.frame.mainRuns) > 0 {
		passes = append(passes, pass{target: main, first: uint32(len(instances)), runs: device.frame.mainRuns})
		instances = append(instances, device.frame.mainInstances...)
	}
	err := device.encode(passes, instances, nil, device.port.submit)
	device.dropRecorded()
	// Nothing recorded is left, submitted or not.
	device.endEpoch()
	device.closeFrame()
	device.frame.phase = phaseIdle
	if err != nil {
		return fmt.Errorf("end frame: %w", err)
	}
	device.releaseDeferred()
	return nil
}

// flush submits the offscreen passes, and then the copy, without the main pass
// of an open frame, which stays pending.
func (device *Device) flush(copied *readbackCopy) error {
	// An open frame's main pass is still to come, and an encoded frame may not
	// be submitted. Writes to the queue land before its next submit, whoever
	// makes it, so what either reads is neither written over nor released.
	pending := device.frame.phase != phaseIdle
	if !pending {
		device.frame.cursor = 0
	}
	err := device.encode(device.frame.offscreenPasses, device.frame.offscreenInstances, copied, device.port.submit)
	device.dropRecorded()
	// What is pending names pages.
	if !pending {
		device.endEpoch()
	}
	if err != nil {
		return err
	}
	if !pending {
		device.releaseDeferred()
	}
	return nil
}

func (device *Device) dropRecorded() {
	// Cleared, and not only cut: a run keeps its picture from being collected.
	clear(device.frame.offscreenPasses)
	device.frame.offscreenPasses = device.frame.offscreenPasses[:0]
	device.frame.offscreenInstances = device.frame.offscreenInstances[:0]
}

// encode sends passes over instances in one go, to a submit or into an encoder
// of the host's, with one write of the instance buffer at the cursor.
func (device *Device) encode(passes []pass, instances []instance, copied *readbackCopy, send func(encodeWork) error) error {
	if device.lost {
		return errDeviceLost
	}
	// Nothing recorded names a collected picture: a run would have kept it.
	device.deferred = append(device.deferred, device.collected.take()...)
	if len(passes) == 0 && copied == nil {
		return nil
	}
	work := encodeWork{instances: instanceBytes(instances), copy: copied, passes: make([]encodedPass, len(passes))}
	for i, one := range passes {
		encoded, err := device.encodedPass(one)
		if err != nil {
			return err
		}
		work.passes[i] = encoded
	}
	if len(work.instances) > 0 {
		if err := device.reserve(device.frame.cursor + uint64(len(work.instances))); err != nil {
			return err
		}
		work.buffer, work.offset = device.buffer, device.frame.cursor
	}
	if err := send(work); err != nil {
		if device.checkLost(err) {
			return fmt.Errorf("%w: %w", errDeviceLost, err)
		}
		return err
	}
	device.frame.cursor += uint64(len(work.instances))
	return nil
}

// encodedPass is one pass as the port takes it, with the pipelines of its runs.
func (device *Device) encodedPass(recorded pass) (encodedPass, error) {
	if recorded.copy != nil {
		return encodedPass{copy: recorded.copy}, nil
	}
	encoded := encodedPass{view: recorded.target.view, load: recorded.load, first: recorded.first}
	for _, one := range recorded.runs {
		pipeline, err := device.pipelines.get(device.port, pipelineKey{program: one.program, format: recorded.target.format, samples: 1})
		if err != nil {
			return encodedPass{}, err
		}
		run := encodedRun{pipeline: pipeline, count: one.count}
		if one.source != nil {
			run.bind = one.source.bind
		}
		encoded.runs = append(encoded.runs, run)
	}
	return encoded, nil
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

// endEpoch ends the epoch of the glyph atlas: no recorded pass is left that
// names a page of it. What it lets go is released with what else is deferred.
func (device *Device) endEpoch() {
	device.deferred = append(device.deferred, device.atlas.endEpoch()...)
}

func (device *Device) releaseDeferred() {
	for _, gone := range device.deferred {
		device.port.release(gone)
	}
	device.deferred = device.deferred[:0]
}
