package main

import (
	"image"
	"image/color"
	"slices"

	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// recordingDevice is a device whose offscreens also keep the calls made on
// them. The calls are carried out by the device it wraps, with its fonts, so
// the calls kept are those that made the pixels. A rendertest.Canvas alone
// could not say that: with its fonts the view would be laid out differently.
type recordingDevice struct {
	render.Device
	// fault, when set, draws wrong: it stands between the calls kept and the
	// renderer, for the controls of the class check.
	fault func(render.Canvas) render.Canvas
	// read are the calls that painted what ReadPixels last returned.
	read []rendertest.Op
}

func (device *recordingDevice) NewOffscreen(width, height int) render.Offscreen {
	inner := device.Device.NewOffscreen(width, height)
	return &recordingOffscreen{
		recordingCanvas: recordingCanvas{inner: device.drawing(inner), ops: new([]rendertest.Op), device: device},
		offscreen:       inner,
	}
}

// drawing is what carries out the calls made on canvas.
func (device *recordingDevice) drawing(canvas render.Canvas) render.Canvas {
	if device.fault == nil {
		return canvas
	}
	return device.fault(canvas)
}

// recordingCanvas forwards every call of a render.Canvas and keeps it in ops,
// which it shares with its Subs.
type recordingCanvas struct {
	device *recordingDevice
	inner  render.Canvas
	ops    *[]rendertest.Op
}

var _ render.Canvas = recordingCanvas{}

func (canvas recordingCanvas) keep(op rendertest.Op) { *canvas.ops = append(*canvas.ops, op) }

func (canvas recordingCanvas) Bounds() image.Rectangle { return canvas.inner.Bounds() }

func (canvas recordingCanvas) Sub(clip image.Rectangle) render.Canvas {
	return recordingCanvas{inner: canvas.device.drawing(canvas.inner.Sub(clip)), ops: canvas.ops, device: canvas.device}
}

func (canvas recordingCanvas) FillRect(box render.Box, clr color.RGBA) {
	canvas.keep(rendertest.FillRect{Clip: canvas.Bounds(), Box: box, Color: clr})
	canvas.inner.FillRect(box, clr)
}

func (canvas recordingCanvas) FillRectGradient(box render.Box, top, bottom color.RGBA) {
	canvas.keep(rendertest.FillRectGradient{Clip: canvas.Bounds(), Box: box, Top: top, Bottom: bottom})
	canvas.inner.FillRectGradient(box, top, bottom)
}

func (canvas recordingCanvas) FillRoundRect(box render.Box, radius float32, corners render.Corners, top, bottom color.RGBA) {
	canvas.keep(rendertest.FillRoundRect{Clip: canvas.Bounds(), Box: box, Radius: radius, Corners: corners, Top: top, Bottom: bottom})
	canvas.inner.FillRoundRect(box, radius, corners, top, bottom)
}

func (canvas recordingCanvas) StrokeRect(box render.Box, width float32, clr color.RGBA) {
	canvas.keep(rendertest.StrokeRect{Clip: canvas.Bounds(), Box: box, Width: width, Color: clr})
	canvas.inner.StrokeRect(box, width, clr)
}

func (canvas recordingCanvas) StrokeRoundRect(box render.Box, radius, width float32, clr color.RGBA) {
	canvas.keep(rendertest.StrokeRoundRect{Clip: canvas.Bounds(), Box: box, Radius: radius, Width: width, Color: clr})
	canvas.inner.StrokeRoundRect(box, radius, width, clr)
}

func (canvas recordingCanvas) StrokeLine(x0, y0, x1, y1, width float32, clr color.RGBA) {
	canvas.keep(rendertest.StrokeLine{Clip: canvas.Bounds(), X0: x0, Y0: y0, X1: x1, Y1: y1, Width: width, Color: clr})
	canvas.inner.StrokeLine(x0, y0, x1, y1, width, clr)
}

func (canvas recordingCanvas) FillPath(path *render.Path, clr color.RGBA) {
	canvas.keep(rendertest.FillPath{Clip: canvas.Bounds(), Segments: slices.Clone(path.Segments()), Color: clr})
	canvas.inner.FillPath(path, clr)
}

func (canvas recordingCanvas) StrokePath(path *render.Path, stroke render.Stroke, clr color.RGBA) {
	canvas.keep(rendertest.StrokePath{Clip: canvas.Bounds(), Segments: slices.Clone(path.Segments()), Stroke: stroke, Color: clr})
	canvas.inner.StrokePath(path, stroke, clr)
}

func (canvas recordingCanvas) DrawImage(img render.Image, left, top, scale float64, filter render.Filter) {
	canvas.keep(rendertest.DrawImage{Clip: canvas.Bounds(), Image: img, Left: left, Top: top, Scale: scale, Filter: filter})
	canvas.inner.DrawImage(unrecorded(img), left, top, scale, filter)
}

func (canvas recordingCanvas) DrawMask(mask render.Image, left, top float64, clr color.RGBA) {
	canvas.keep(rendertest.DrawMask{Clip: canvas.Bounds(), Mask: mask, Left: left, Top: top, Color: clr})
	canvas.inner.DrawMask(unrecorded(mask), left, top, clr)
}

func (canvas recordingCanvas) DrawText(face render.Face, text string, left, top float64, clr color.RGBA) {
	canvas.keep(rendertest.DrawText{Clip: canvas.Bounds(), Face: face, Text: text, Left: left, Top: top, Color: clr})
	canvas.inner.DrawText(face, text, left, top, clr)
}

// unrecorded is img as the wrapped renderer knows it.
func unrecorded(img render.Image) render.Image {
	if recorded, ok := img.(*recordingOffscreen); ok {
		return recorded.offscreen
	}
	return img
}

type recordingOffscreen struct {
	recordingCanvas
	offscreen render.Offscreen
}

var _ render.Offscreen = (*recordingOffscreen)(nil)

// Clear starts the calls again: what came before it paints nothing.
func (recorded *recordingOffscreen) Clear() {
	*recorded.ops = nil
	recorded.offscreen.Clear()
}

func (recorded *recordingOffscreen) Release() { recorded.offscreen.Release() }

func (recorded *recordingOffscreen) ReadPixels() *image.RGBA {
	recorded.device.read = slices.Clone(*recorded.ops)
	return recorded.offscreen.ReadPixels()
}
