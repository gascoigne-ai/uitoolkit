package shell

import (
	"image"
	"image/color"
	"slices"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// The host is drawn at every tick, and most ticks draw what the last one did.
// frameDiff finds that out, so Host.Draw can say "nothing new" and the renderer
// keeps the frame it has. It compares what is drawn, op by op and exactly, with
// no hash: a hash that collides leaves the screen out of date, the one failure
// worse than the work it saves. What is not known to be equal is different, so a
// mistake only costs a frame.
//
// A view tree could be compared instead (view.Dump), but it does not show the
// hover look, the caret phase, custom drawing, the resolved colors nor what is
// drawn on an offscreen; the calls to the canvas show all of them.

// opKind is which Canvas method an op is a call of.
type opKind uint8

const (
	opFillRect opKind = iota + 1
	opFillRectGradient
	opFillRoundRect
	opStrokeRect
	opStrokeRoundRect
	opStrokeLine
	opFillPath
	opStrokePath
	opDrawImage
	opDrawMask
	opDrawText
)

// imageStamp tells an image apart from every other and from itself before it
// was drawn on. id is never reused. gen grows each time an offscreen is drawn on.
type imageStamp struct{ id, gen uint64 }

// span is a part of the segments of a frame.
type span struct{ start, length int }

// op is one drawing call, and comparable: == says whether two calls draw the same.
type op struct {
	kind    opKind
	clip    image.Rectangle
	box     render.Box
	nums    [6]float32
	colors  [2]color.RGBA
	corners render.Corners
	stroke  render.Stroke
	filter  render.Filter
	face    render.Face
	text    string
	image   imageStamp
	segs    span
}

// frame is what one Draw did, in order. The access pattern is an append in call
// order and one comparison in the same order, so a slice is enough; the
// alternative, a hash, is refused above. Revisit it if the comparison shows in a
// profile or a frame passes 100000 ops.
type frame struct {
	bounds   image.Rectangle
	ops      []op
	segments []render.Segment
}

func (one *frame) reset(bounds image.Rectangle) {
	one.bounds, one.ops, one.segments = bounds, one.ops[:0], one.segments[:0]
}

// equal compares the segments of each op by value, as the two frames number them
// on their own.
func (one *frame) equal(other *frame) bool {
	if one.bounds != other.bounds || len(one.ops) != len(other.ops) {
		return false
	}
	for i := range one.ops {
		if one.ops[i] != other.ops[i] {
			return false
		}
		if !slices.Equal(one.segments[one.ops[i].segs.start:][:one.ops[i].segs.length],
			other.segments[other.ops[i].segs.start:][:other.ops[i].segs.length]) {
			return false
		}
	}
	return true
}

// frameDiff keeps the last frame that was new and the frame being drawn. The zero
// value is ready: before the first frame there is nothing to compare, and the
// first frame is new. It is used by one goroutine, the one that draws.
type frameDiff struct {
	last, next frame
	seen       bool
	// foreign numbers the images that no stampedDevice made, from the top of the
	// range down, so that none equals another or any frame's.
	foreign uint64
}

// begin starts a frame on a canvas of bounds. The size is part of the frame: the
// renderer starts a blank layer when it changes.
func (diff *frameDiff) begin(bounds image.Rectangle) { diff.next.reset(bounds) }

// canvas is screen with every call it takes noted in the frame.
func (diff *frameDiff) canvas(screen render.Canvas) render.Canvas {
	return &diffCanvas{inner: screen, diff: diff}
}

// differs reports whether the frame drawn since begin differs from the last new
// one, and keeps both as they are.
func (diff *frameDiff) differs() bool { return !diff.seen || !diff.last.equal(&diff.next) }

// end finishes the frame and reports whether it differs from the last new one.
// A frame that is not new is dropped, so the next one is still compared with the
// one on the screen.
func (diff *frameDiff) end() bool {
	if !diff.differs() {
		return false
	}
	diff.last, diff.next = diff.next, diff.last
	diff.seen = true
	return true
}

// forget says that what the last new frame drew is no longer on the screen, as
// when the caller clears it: the next frame is new.
func (diff *frameDiff) forget() { diff.seen = false }

func (diff *frameDiff) note(one op) { diff.next.ops = append(diff.next.ops, one) }

// notePath copies the segments, as the caller may change the path afterwards.
func (diff *frameDiff) notePath(one op, path *render.Path) {
	segments := path.Segments()
	one.segs = span{start: len(diff.next.segments), length: len(segments)}
	diff.next.segments = append(diff.next.segments, segments...)
	diff.note(one)
}

// stampOf is the stamp of image. An image no stampedDevice made gets one that no
// other has, so a frame that shows it is never equal to another.
func (diff *frameDiff) stampOf(img render.Image) imageStamp {
	switch img := img.(type) {
	case *stampedImage:
		return imageStamp{id: img.id}
	case *stampedOffscreen:
		return imageStamp{id: img.id, gen: *img.gen}
	}
	diff.foreign++
	return imageStamp{id: ^uint64(0) - diff.foreign}
}

// diffCanvas forwards every call and notes it. It forwards rather than replays,
// so the renderer sees the calls in the order it always did.
type diffCanvas struct {
	inner render.Canvas
	diff  *frameDiff
}

var _ render.Canvas = (*diffCanvas)(nil)

func (c *diffCanvas) Bounds() image.Rectangle { return c.inner.Bounds() }

func (c *diffCanvas) Sub(clip image.Rectangle) render.Canvas {
	return &diffCanvas{inner: c.inner.Sub(clip), diff: c.diff}
}

func (c *diffCanvas) FillRect(box render.Box, clr color.RGBA) {
	c.diff.note(op{kind: opFillRect, clip: c.inner.Bounds(), box: box, colors: [2]color.RGBA{clr}})
	c.inner.FillRect(box, clr)
}

func (c *diffCanvas) FillRectGradient(box render.Box, top, bottom color.RGBA) {
	c.diff.note(op{kind: opFillRectGradient, clip: c.inner.Bounds(), box: box, colors: [2]color.RGBA{top, bottom}})
	c.inner.FillRectGradient(box, top, bottom)
}

func (c *diffCanvas) FillRoundRect(box render.Box, radius float32, corners render.Corners, top, bottom color.RGBA) {
	c.diff.note(op{kind: opFillRoundRect, clip: c.inner.Bounds(), box: box, nums: [6]float32{radius}, corners: corners, colors: [2]color.RGBA{top, bottom}})
	c.inner.FillRoundRect(box, radius, corners, top, bottom)
}

func (c *diffCanvas) StrokeRect(box render.Box, width float32, clr color.RGBA) {
	c.diff.note(op{kind: opStrokeRect, clip: c.inner.Bounds(), box: box, nums: [6]float32{width}, colors: [2]color.RGBA{clr}})
	c.inner.StrokeRect(box, width, clr)
}

func (c *diffCanvas) StrokeRoundRect(box render.Box, radius, width float32, clr color.RGBA) {
	c.diff.note(op{kind: opStrokeRoundRect, clip: c.inner.Bounds(), box: box, nums: [6]float32{radius, width}, colors: [2]color.RGBA{clr}})
	c.inner.StrokeRoundRect(box, radius, width, clr)
}

func (c *diffCanvas) StrokeLine(x0, y0, x1, y1, width float32, clr color.RGBA) {
	c.diff.note(op{kind: opStrokeLine, clip: c.inner.Bounds(), nums: [6]float32{x0, y0, x1, y1, width}, colors: [2]color.RGBA{clr}})
	c.inner.StrokeLine(x0, y0, x1, y1, width, clr)
}

func (c *diffCanvas) FillPath(path *render.Path, clr color.RGBA) {
	c.diff.notePath(op{kind: opFillPath, clip: c.inner.Bounds(), colors: [2]color.RGBA{clr}}, path)
	c.inner.FillPath(path, clr)
}

func (c *diffCanvas) StrokePath(path *render.Path, stroke render.Stroke, clr color.RGBA) {
	c.diff.notePath(op{kind: opStrokePath, clip: c.inner.Bounds(), stroke: stroke, colors: [2]color.RGBA{clr}}, path)
	c.inner.StrokePath(path, stroke, clr)
}

func (c *diffCanvas) DrawImage(img render.Image, left, top, scale float64, filter render.Filter) {
	c.diff.note(op{kind: opDrawImage, clip: c.inner.Bounds(), image: c.diff.stampOf(img),
		nums: [6]float32{float32(left), float32(top), float32(scale)}, filter: filter})
	c.inner.DrawImage(unwrap(img), left, top, scale, filter)
}

func (c *diffCanvas) DrawMask(mask render.Image, left, top float64, clr color.RGBA) {
	c.diff.note(op{kind: opDrawMask, clip: c.inner.Bounds(), image: c.diff.stampOf(mask),
		nums: [6]float32{float32(left), float32(top)}, colors: [2]color.RGBA{clr}})
	c.inner.DrawMask(unwrap(mask), left, top, clr)
}

func (c *diffCanvas) DrawText(face render.Face, text string, left, top float64, clr color.RGBA) {
	c.diff.note(op{kind: opDrawText, clip: c.inner.Bounds(), face: face, text: text,
		nums: [6]float32{float32(left), float32(top)}, colors: [2]color.RGBA{clr}})
	c.inner.DrawText(face, text, left, top, clr)
}

// unwrap is the image the renderer made, for a canvas refuses another's.
func unwrap(img render.Image) render.Image {
	switch img := img.(type) {
	case *stampedImage:
		return img.Image
	case *stampedOffscreen:
		return img.Offscreen
	}
	return img
}

// stampedDevice makes the images and offscreens of the device it wraps, and
// numbers them. Images are copies that never change (see render.Device), so the
// number tells one; an offscreen also has a generation, which grows with every
// call that draws on it or clears it. The wrappers are all one goroutine's, the
// one that draws.
type stampedDevice struct {
	render.Device
	last uint64
}

var _ render.Device = (*stampedDevice)(nil)

func (device *stampedDevice) next() uint64 {
	device.last++
	return device.last
}

// NewImage implements render.Device.
func (device *stampedDevice) NewImage(source image.Image) render.Image {
	return &stampedImage{Image: device.Device.NewImage(source), id: device.next()}
}

// NewOffscreen implements render.Device.
func (device *stampedDevice) NewOffscreen(width, height int) render.Offscreen {
	inner := device.Device.NewOffscreen(width, height)
	gen := new(uint64)
	return &stampedOffscreen{Offscreen: inner, id: device.next(), gen: gen,
		bumping: bumpingCanvas{inner: inner, gen: gen}}
}

type stampedImage struct {
	render.Image
	id uint64
}

// stampedOffscreen is an Offscreen whose drawing calls, and those of its Subs,
// move gen. The Canvas methods are those of bumping; the others are the inner's.
type stampedOffscreen struct {
	render.Offscreen
	id      uint64
	gen     *uint64
	bumping bumpingCanvas
}

var _ render.Offscreen = (*stampedOffscreen)(nil)

func (off *stampedOffscreen) Sub(clip image.Rectangle) render.Canvas { return off.bumping.Sub(clip) }
func (off *stampedOffscreen) FillRect(box render.Box, clr color.RGBA) {
	off.bumping.FillRect(box, clr)
}
func (off *stampedOffscreen) FillRectGradient(box render.Box, top, bottom color.RGBA) {
	off.bumping.FillRectGradient(box, top, bottom)
}
func (off *stampedOffscreen) FillRoundRect(box render.Box, radius float32, corners render.Corners, top, bottom color.RGBA) {
	off.bumping.FillRoundRect(box, radius, corners, top, bottom)
}
func (off *stampedOffscreen) StrokeRect(box render.Box, width float32, clr color.RGBA) {
	off.bumping.StrokeRect(box, width, clr)
}
func (off *stampedOffscreen) StrokeRoundRect(box render.Box, radius, width float32, clr color.RGBA) {
	off.bumping.StrokeRoundRect(box, radius, width, clr)
}
func (off *stampedOffscreen) StrokeLine(x0, y0, x1, y1, width float32, clr color.RGBA) {
	off.bumping.StrokeLine(x0, y0, x1, y1, width, clr)
}
func (off *stampedOffscreen) FillPath(path *render.Path, clr color.RGBA) {
	off.bumping.FillPath(path, clr)
}
func (off *stampedOffscreen) StrokePath(path *render.Path, stroke render.Stroke, clr color.RGBA) {
	off.bumping.StrokePath(path, stroke, clr)
}
func (off *stampedOffscreen) DrawImage(img render.Image, left, top, scale float64, filter render.Filter) {
	off.bumping.DrawImage(img, left, top, scale, filter)
}
func (off *stampedOffscreen) DrawMask(mask render.Image, left, top float64, clr color.RGBA) {
	off.bumping.DrawMask(mask, left, top, clr)
}
func (off *stampedOffscreen) DrawText(face render.Face, text string, left, top float64, clr color.RGBA) {
	off.bumping.DrawText(face, text, left, top, clr)
}

// Clear implements render.Offscreen.
func (off *stampedOffscreen) Clear() {
	*off.gen++
	off.Offscreen.Clear()
}

// bumpingCanvas forwards to inner and moves gen at each call that draws.
type bumpingCanvas struct {
	inner render.Canvas
	gen   *uint64
}

var _ render.Canvas = bumpingCanvas{}

func (c bumpingCanvas) Bounds() image.Rectangle { return c.inner.Bounds() }
func (c bumpingCanvas) Sub(clip image.Rectangle) render.Canvas {
	return bumpingCanvas{inner: c.inner.Sub(clip), gen: c.gen}
}
func (c bumpingCanvas) FillRect(box render.Box, clr color.RGBA) {
	*c.gen++
	c.inner.FillRect(box, clr)
}
func (c bumpingCanvas) FillRectGradient(box render.Box, top, bottom color.RGBA) {
	*c.gen++
	c.inner.FillRectGradient(box, top, bottom)
}
func (c bumpingCanvas) FillRoundRect(box render.Box, radius float32, corners render.Corners, top, bottom color.RGBA) {
	*c.gen++
	c.inner.FillRoundRect(box, radius, corners, top, bottom)
}
func (c bumpingCanvas) StrokeRect(box render.Box, width float32, clr color.RGBA) {
	*c.gen++
	c.inner.StrokeRect(box, width, clr)
}
func (c bumpingCanvas) StrokeRoundRect(box render.Box, radius, width float32, clr color.RGBA) {
	*c.gen++
	c.inner.StrokeRoundRect(box, radius, width, clr)
}
func (c bumpingCanvas) StrokeLine(x0, y0, x1, y1, width float32, clr color.RGBA) {
	*c.gen++
	c.inner.StrokeLine(x0, y0, x1, y1, width, clr)
}
func (c bumpingCanvas) FillPath(path *render.Path, clr color.RGBA) {
	*c.gen++
	c.inner.FillPath(path, clr)
}
func (c bumpingCanvas) StrokePath(path *render.Path, stroke render.Stroke, clr color.RGBA) {
	*c.gen++
	c.inner.StrokePath(path, stroke, clr)
}
func (c bumpingCanvas) DrawImage(img render.Image, left, top, scale float64, filter render.Filter) {
	*c.gen++
	c.inner.DrawImage(unwrap(img), left, top, scale, filter)
}
func (c bumpingCanvas) DrawMask(mask render.Image, left, top float64, clr color.RGBA) {
	*c.gen++
	c.inner.DrawMask(unwrap(mask), left, top, clr)
}
func (c bumpingCanvas) DrawText(face render.Face, text string, left, top float64, clr color.RGBA) {
	*c.gen++
	c.inner.DrawText(face, text, left, top, clr)
}

// discardCanvas is a canvas that draws nothing, for a frame that is only to be
// compared.
type discardCanvas struct{ bounds image.Rectangle }

var _ render.Canvas = discardCanvas{}

func (c discardCanvas) Bounds() image.Rectangle { return c.bounds }
func (c discardCanvas) Sub(clip image.Rectangle) render.Canvas {
	return discardCanvas{bounds: c.bounds.Intersect(clip)}
}
func (discardCanvas) FillRect(render.Box, color.RGBA)                                           {}
func (discardCanvas) FillRectGradient(render.Box, color.RGBA, color.RGBA)                       {}
func (discardCanvas) FillRoundRect(render.Box, float32, render.Corners, color.RGBA, color.RGBA) {}
func (discardCanvas) StrokeRect(render.Box, float32, color.RGBA)                                {}
func (discardCanvas) StrokeRoundRect(render.Box, float32, float32, color.RGBA)                  {}
func (discardCanvas) StrokeLine(float32, float32, float32, float32, float32, color.RGBA)        {}
func (discardCanvas) FillPath(*render.Path, color.RGBA)                                         {}
func (discardCanvas) StrokePath(*render.Path, render.Stroke, color.RGBA)                        {}
func (discardCanvas) DrawImage(render.Image, float64, float64, float64, render.Filter)          {}
func (discardCanvas) DrawMask(render.Image, float64, float64, color.RGBA)                       {}
func (discardCanvas) DrawText(render.Face, string, float64, float64, color.RGBA)                {}
