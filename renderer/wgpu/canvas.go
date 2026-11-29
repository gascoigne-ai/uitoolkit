package wgpurender

import (
	"image"
	"image/color"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// canvas is a render.Canvas that records instances for a target. It clips on
// the CPU, by cutting the whole-pixel quad of each instance, so no scissor is
// set and a Sub never splits a pass.
type canvas struct {
	device *Device
	target *target
	// clip lies inside the target.
	clip image.Rectangle
}

var _ render.Canvas = (*canvas)(nil)

// use panics when the target of the canvas may no longer be used.
func (c *canvas) use() {
	switch c.target.state {
	case targetReleased:
		panic("wgpurender: offscreen used after Release")
	case targetEnded:
		panic("wgpurender: the frame of this canvas has ended")
	}
}

// Bounds implements render.Canvas.
func (c *canvas) Bounds() image.Rectangle {
	c.use()
	return c.clip
}

// Sub implements render.Canvas.
func (c *canvas) Sub(clip image.Rectangle) render.Canvas {
	c.use()
	return &canvas{device: c.device, target: c.target, clip: c.clip.Intersect(clip)}
}

// record gives each planned instance its quad inside the clip and drops those
// with none.
func (c *canvas) record(planned instance, drawn bool) { c.recordFrom(planned, drawn, nil) }

// recordFrom is record for an instance that samples from.
func (c *canvas) recordFrom(planned instance, drawn bool, from *source) {
	if !drawn || c.device.lost {
		return
	}
	quad, covers := quadOf(boundsOf(planned), c.clip, c.target.size)
	if !covers {
		return
	}
	planned.quad = quad
	c.device.beforeWrite(c.target)
	c.device.frame.record(c.target, planned, from)
}

// FillRect implements render.Canvas.
func (c *canvas) FillRect(box render.Box, clr color.RGBA) {
	c.use()
	c.record(planFillRect(box, clr))
}

// FillRectGradient implements render.Canvas.
func (c *canvas) FillRectGradient(box render.Box, top, bottom color.RGBA) {
	c.use()
	c.record(planFillRectGradient(box, top, bottom))
}

// FillRoundRect implements render.Canvas.
func (c *canvas) FillRoundRect(box render.Box, radius float32, corners render.Corners, top, bottom color.RGBA) {
	c.use()
	c.record(planFillRoundRect(box, radius, corners, top, bottom))
}

// StrokeRect implements render.Canvas.
func (c *canvas) StrokeRect(box render.Box, width float32, clr color.RGBA) {
	c.use()
	c.record(planStrokeRect(box, width, clr))
}

// StrokeRoundRect implements render.Canvas.
func (c *canvas) StrokeRoundRect(box render.Box, radius, width float32, clr color.RGBA) {
	c.use()
	c.record(planStrokeRoundRect(box, radius, width, clr))
}

// StrokeLine implements render.Canvas.
func (c *canvas) StrokeLine(x0, y0, x1, y1, width float32, clr color.RGBA) {
	c.use()
	c.record(planStrokeLine(x0, y0, x1, y1, width, clr))
}

// FillPath implements render.Canvas.
func (c *canvas) FillPath(path *render.Path, clr color.RGBA) {
	c.use()
	c.drawPath(path, nil, clr)
}

// StrokePath implements render.Canvas.
func (c *canvas) StrokePath(path *render.Path, stroke render.Stroke, clr color.RGBA) {
	c.use()
	c.drawPath(path, &stroke, clr)
}

// DrawImage implements render.Canvas. A scale that is not a positive finite
// number draws nothing; the toolkit passes no other.
func (c *canvas) DrawImage(img render.Image, left, top, scale float64, filter render.Filter) {
	c.use()
	if from, size, ok := c.sample(img); ok {
		planned, drawn := planImage(size, left, top, scale, filter)
		c.recordFrom(planned, drawn, from)
	}
}

// DrawMask implements render.Canvas.
func (c *canvas) DrawMask(mask render.Image, left, top float64, clr color.RGBA) {
	c.use()
	if from, size, ok := c.sample(mask); ok {
		planned, drawn := planMask(size, left, top, clr)
		c.recordFrom(planned, drawn, from)
	}
}

// DrawText implements render.Canvas.
func (c *canvas) DrawText(render.Face, string, float64, float64, color.RGBA) {
	c.use()
	panic("wgpurender: DrawText comes with task 014")
}
