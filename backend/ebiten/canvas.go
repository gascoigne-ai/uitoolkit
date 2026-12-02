package ebitenrender

import (
	"image"
	"image/color"

	"github.com/gascoigne-ai/uitoolkit/backend/ebiten/internal/draw"
	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Canvas is a render.Canvas that draws on an ebiten image. Device.NewCanvas
// and Sub make one; the zero value cannot draw.
type Canvas struct {
	device *Device
	dst    *ebiten.Image
}

var _ render.Canvas = (*Canvas)(nil)

// Bounds implements render.Canvas.
func (c *Canvas) Bounds() image.Rectangle { return c.dst.Bounds() }

// Sub implements render.Canvas.
func (c *Canvas) Sub(clip image.Rectangle) render.Canvas {
	part := c.dst.SubImage(c.Bounds().Intersect(clip)).(*ebiten.Image)
	return &Canvas{device: c.device, dst: part}
}

// FillRect implements render.Canvas.
func (c *Canvas) FillRect(box render.Box, clr color.RGBA) { draw.FillRect(c.dst, box, clr) }

// FillRectGradient implements render.Canvas.
func (c *Canvas) FillRectGradient(box render.Box, top, bottom color.RGBA) {
	draw.FillRectGradient(c.dst, box, top, bottom)
}

// FillRoundRect implements render.Canvas.
func (c *Canvas) FillRoundRect(box render.Box, radius float32, corners render.Corners, top, bottom color.RGBA) {
	draw.FillRoundRect(c.dst, &c.device.masks, box, radius, corners, top, bottom)
}

// StrokeRect implements render.Canvas.
func (c *Canvas) StrokeRect(box render.Box, width float32, clr color.RGBA) {
	draw.StrokeRect(c.dst, box, width, clr)
}

// StrokeRoundRect implements render.Canvas.
func (c *Canvas) StrokeRoundRect(box render.Box, radius, width float32, clr color.RGBA) {
	draw.StrokeRoundRect(c.dst, &c.device.masks, box, radius, width, clr)
}

// StrokeLine implements render.Canvas.
func (c *Canvas) StrokeLine(x0, y0, x1, y1, width float32, clr color.RGBA) {
	draw.StrokeLine(c.dst, x0, y0, x1, y1, width, clr)
}

// FillPath implements render.Canvas.
func (c *Canvas) FillPath(path *render.Path, clr color.RGBA) { draw.FillPath(c.dst, path, clr) }

// StrokePath implements render.Canvas.
func (c *Canvas) StrokePath(path *render.Path, stroke render.Stroke, clr color.RGBA) {
	draw.StrokePath(c.dst, path, stroke, clr)
}

// DrawImage implements render.Canvas.
func (c *Canvas) DrawImage(img render.Image, left, top, scale float64, filter render.Filter) {
	draw.DrawImage(c.dst, pictureOf(img), left, top, scale, filter)
}

// DrawMask implements render.Canvas.
func (c *Canvas) DrawMask(mask render.Image, left, top float64, clr color.RGBA) {
	draw.DrawMask(c.dst, pictureOf(mask), left, top, clr)
}

// DrawText implements render.Canvas. It draws content as it is: tabs are not
// expanded and no second pass adds weight.
func (c *Canvas) DrawText(face render.Face, content string, left, top float64, clr color.RGBA) {
	source, ok := face.Source.(*FontSource)
	if !ok {
		panic("ebitenrender: font source from another renderer")
	}
	options := &text.DrawOptions{}
	options.GeoM.Translate(left, top)
	options.ColorScale.ScaleWithColor(clr)
	text.Draw(c.dst, content, source.face(face.Size), options)
}
