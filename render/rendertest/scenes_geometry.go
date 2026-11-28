// The scenes of the geometry stage: rectangles, rounded shapes, lines and
// their clips.

package rendertest

import (
	"image"
	"image/color"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// drawFillRect shows opaque and translucent rectangles that overlap, edges on
// and between pixels, strips a pixel wide and thinner, and rectangles partly
// and wholly off the surface. Stage: geometry.
func drawFillRect(_ stage, canvas render.Canvas) {
	canvas.FillRect(area(4, 4, 44, 36), red)
	canvas.FillRect(area(24, 20, 64, 52), glass)
	canvas.FillRect(area(52.25, 12.5, 78.75, 60.25), mist)
	// Upright strips: on the grid, across two pixels, half and a quarter wide.
	canvas.FillRect(area(84, 4, 85, 44), white)
	canvas.FillRect(area(89.5, 4, 90.5, 44), white)
	canvas.FillRect(area(95, 4, 95.5, 44), white)
	canvas.FillRect(area(100.25, 4, 100.5, 44), white)
	// Flat strips.
	canvas.FillRect(area(40, 68, 88, 69), white)
	canvas.FillRect(area(40, 73.5, 88, 74.5), white)
	canvas.FillRect(area(40, 79, 88, 79.5), white)
	canvas.FillRect(area(106, 16, 122, 28), amber)
	canvas.FillRect(area(106.5, 32.5, 122.5, 44.5), amber)
	// Past the edges, and wholly outside.
	canvas.FillRect(area(-12, 68, 28, 120), green)
	canvas.FillRect(area(112, -8, 140, 10), blue)
	canvas.FillRect(area(104, 76, 150, 130), glass)
	canvas.FillRect(area(48, 88, 96, 110), mist)
	canvas.FillRect(area(130, 40, 150, 60), red)
}

// drawFillRectGradient shows vertical gradients, opaque and fading out, on
// fractional edges, over each other and one pixel tall. Stage: geometry.
func drawFillRectGradient(_ stage, canvas render.Canvas) {
	transparent := color.RGBA{}
	canvas.FillRectGradient(area(4, 4, 36, 60), red, blue)
	canvas.FillRectGradient(area(40, 4, 72, 60), white, transparent)
	canvas.FillRectGradient(area(76.5, 4.25, 100.5, 60.75), amber, mist)
	canvas.FillRectGradient(area(86, 20, 124, 48), glass, transparent)
	canvas.FillRectGradient(area(4, 66, 124, 67), green, red)
	canvas.FillRectGradient(area(4, 70.5, 124, 71.5), green, red)
	canvas.FillRectGradient(area(4, 76, 124, 78), white, transparent)
	canvas.FillRectGradient(area(-8, 82.5, 60, 110), mist, white)
}

// drawFillRoundRect shows radii from half a pixel to more than half a side,
// every corner set in use, one color and gradients. Stage: geometry.
func drawFillRoundRect(_ stage, canvas render.Canvas) {
	shapes := []struct {
		box         render.Box
		radius      float32
		corners     render.Corners
		top, bottom color.RGBA
	}{
		{area(4, 4, 32, 30), 0.5, render.CornersAll, white, white},
		{area(36, 4, 64, 30), 4, render.CornersAll, red, red},
		{area(68, 4, 96, 30), 12, render.CornersAll, amber, blue},
		{area(100, 8, 124, 26), 30, render.CornersAll, green, green},
		{area(4, 36, 32, 62), 12, render.CornersTop, white, white},
		{area(36, 36, 64, 62), 12, render.CornersBottom, amber, red},
		{area(68, 36, 96, 62), 12, render.CornerBL, blue, blue},
		{area(80, 20, 118, 52), 8, render.CornersAll, glass, glass},
		{area(98.5, 44.25, 123.75, 66.5), 8, render.CornersAll, mist, color.RGBA{}},
		{area(4, 68, 28, 92), 30, render.CornersAll, white, mist},
		{area(34.5, 68.5, 70.5, 91.5), 4, render.CornersAll, mist, glass},
		{area(76, 70, 98, 92), 12, render.CornerBL, green, mist},
		{area(104, 72, 124, 90), 0.5, render.CornerBL, veil, veil},
	}
	for _, shape := range shapes {
		canvas.FillRoundRect(shape.box, shape.radius, shape.corners, shape.top, shape.bottom)
	}
}

// drawStrokeRect shows borders one, one and a half and three pixels wide
// inside boxes on whole and fractional pixels, translucent borders that cross
// and one that leaves the surface. Stage: geometry.
func drawStrokeRect(_ stage, canvas render.Canvas) {
	canvas.StrokeRect(area(4, 4, 40, 30), 1, white)
	canvas.StrokeRect(area(46, 4, 82, 30), 1.5, white)
	canvas.StrokeRect(area(88, 4, 124, 30), 3, white)
	canvas.StrokeRect(area(4.5, 36.5, 40.5, 62.5), 1, amber)
	canvas.StrokeRect(area(46.25, 36.75, 82.5, 62.25), 1.5, amber)
	canvas.StrokeRect(area(88.5, 36.5, 123.5, 62.5), 3, amber)
	canvas.StrokeRect(area(8, 68, 64, 90), 3, glass)
	canvas.StrokeRect(area(40, 74, 100, 93), 3, mist)
	canvas.StrokeRect(area(110, 70, 142, 110), 3, white)
}

// drawStrokeRoundRect shows rounded outlines of three radii by three widths,
// the largest radius more than half a side, with a translucent one across
// them. Stage: geometry.
func drawStrokeRoundRect(_ stage, canvas render.Canvas) {
	for row, radius := range []float32{3, 8, 20} {
		for column, width := range []float32{1, 2, 2.5} {
			left, top := float32(4+42*column), float32(3+31*row)
			if width != float32(int(width)) {
				left, top = left+0.5, top+0.5
			}
			canvas.StrokeRoundRect(area(left, top, left+36, top+27), radius, width, white)
		}
	}
	canvas.StrokeRoundRect(area(24, 18, 104, 78), 8, 3, glass)
}

// drawStrokeLine shows flat, upright and slanted lines half a pixel, one and
// three wide, on whole and fractional ends, translucent lines that cross and
// a line that leaves the surface. Stage: geometry.
func drawStrokeLine(_ stage, canvas render.Canvas) {
	for i, width := range []float32{0.5, 1, 3} {
		step := float32(7 * i)
		canvas.StrokeLine(4, 6+step, 56, 6+step, width, white)
		canvas.StrokeLine(4.25, 27.5+step, 56.75, 27.5+step, width, amber)
		canvas.StrokeLine(64+step, 4, 64+step, 42, width, white)
		canvas.StrokeLine(87.5+step, 4.25, 87.5+step, 42.75, width, amber)
	}
	canvas.StrokeLine(4.5, 50.5, 30.25, 92.75, 0.5, white)
	canvas.StrokeLine(18, 50, 46, 92, 1, white)
	canvas.StrokeLine(32.5, 50.25, 62.75, 92.5, 3, white)
	canvas.StrokeLine(70, 52, 124, 90, 8, glass)
	canvas.StrokeLine(70, 90, 124, 52, 8, mist)
	canvas.StrokeLine(66, 71.5, 126, 71.5, 3, veil)
	canvas.StrokeLine(108, 2, 140, 34, 1.5, green)
}

// subShape draws one shape of a cell whose top left is at left, top.
type subShape func(target render.Canvas, clr color.RGBA, left, top float32)

// drawSubCell draws shape twice at the same coordinates in cell, counted along
// rows of three: faint on the surface, then solid through a Sub that cuts it, so
// that the solid part lies on the faint one.
func drawSubCell(canvas render.Canvas, cell int, solid color.RGBA, shape subShape) {
	left, top := 1+42*(cell%3), 32*(cell/3)
	shape(canvas, faint, float32(left), float32(top))
	clip := image.Rect(left+7, top+7, left+33, top+25)
	shape(canvas.Sub(clip), solid, float32(left), float32(top))
}

// drawSubShapes shows each square shape of the stage in a cell of its own, as
// drawSubCell does; the cells it leaves empty are those of drawSubRoundShapes.
// Below, a Sub of a Sub shows what both clips share, and a Sub of two clips
// that share nothing draws nothing. Stage: geometry.
func drawSubShapes(_ stage, canvas render.Canvas) {
	drawSubCell(canvas, 0, red, func(target render.Canvas, clr color.RGBA, left, top float32) {
		target.FillRect(area(left+2, top+2, left+24, top+20), clr)
	})
	drawSubCell(canvas, 1, amber, func(target render.Canvas, clr color.RGBA, left, top float32) {
		target.FillRectGradient(area(left+14.5, top+2.5, left+38.5, top+29.5), clr, color.RGBA{A: clr.A})
	})
	drawSubCell(canvas, 3, white, func(target render.Canvas, clr color.RGBA, left, top float32) {
		target.StrokeRect(area(left+3, top+3, left+32, top+23), 5, clr)
	})
	drawSubCell(canvas, 5, glass, func(target render.Canvas, clr color.RGBA, left, top float32) {
		target.StrokeLine(left+1, top+3, left+39, top+29, 5, clr)
	})
	outer, inner := image.Rect(6, 70, 50, 94), image.Rect(28, 66, 70, 86)
	canvas.FillRect(area(6, 70, 50, 94), faint)
	canvas.FillRect(area(28, 66, 70, 86), faint)
	canvas.Sub(outer).Sub(inner).FillRect(everything, amber)

	first, second := image.Rect(76, 68, 96, 92), image.Rect(102, 68, 122, 92)
	canvas.FillRect(area(76, 68, 96, 92), faint)
	canvas.FillRect(area(102, 68, 122, 92), faint)
	nothing := canvas.Sub(first).Sub(second)
	nothing.FillRect(everything, red)
	nothing.FillRoundRect(everything, 8, render.CornersAll, red, red)
	nothing.StrokeLine(70, 68, 126, 92, 5, red)
}

// drawSubRoundShapes shows a rounded fill and a rounded outline that cross the
// edges of a Sub, as drawSubCell does. They have a scene of their own because a
// renderer may anti-alias rounded corners in its own way, and is then held to a
// looser tolerance there alone. Stage: geometry.
func drawSubRoundShapes(_ stage, canvas render.Canvas) {
	drawSubCell(canvas, 2, mist, func(target render.Canvas, clr color.RGBA, left, top float32) {
		target.FillRoundRect(area(left+2, top+2, left+38, top+30), 14, render.CornersAll, clr, clr)
	})
	drawSubCell(canvas, 4, green, func(target render.Canvas, clr color.RGBA, left, top float32) {
		target.StrokeRoundRect(area(left+3, top+3, left+37, top+29), 10, 5, clr)
	})
}
