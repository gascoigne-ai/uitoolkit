// The scenes of the stage of pictures and paths: filled and stroked paths,
// images, masks, offscreens and their clips.

package rendertest

import (
	"image"
	"image/color"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// drawFillPath shows the non-zero winding rule. The curved path has an open
// subpath that runs the way its outer one does, so it makes no hole. Two
// squares that run one way stay filled where they overlap, and a square that
// runs the other way is a hole. The middle of the star, which its outline
// goes round twice, is filled. Stage: pictures and paths.
func drawFillPath(_ stage, canvas render.Canvas) {
	var curved render.Path
	curved.MoveTo(4.5, 4)
	curved.LineTo(50, 8.25)
	curved.CubicTo(60, 30, 30, 62, 8, 48)
	curved.Close()
	addContour(&curved, []float32{16, 16, 34, 18, 20, 36})
	canvas.FillPath(&curved, blue)

	var squares render.Path
	for _, contour := range [][]float32{
		{66, 4, 100, 4, 100, 36, 66, 36},
		{84, 18, 116, 18, 116, 48, 84, 48},
		{71, 9, 71, 21, 80, 21, 80, 9}, // the other way round
	} {
		addContour(&squares, contour)
		squares.Close()
	}
	canvas.FillPath(&squares, green)

	canvas.FillPath(polygon(96, 50, 108.9, 89.8, 75.1, 65.2, 116.9, 65.2, 83.1, 89.8), amber)
	canvas.FillPath(polygon(30.5, 38.25, 90.5, 70.5, 6.25, 92.75), glass)
}

// drawStrokePathCaps shows one open line eight pixels wide with each cap:
// butt, round and square from the top. The thin lines mark the path and where
// its ends are. Stage: pictures and paths.
func drawStrokePathCaps(_ stage, canvas render.Canvas) {
	thin := render.Stroke{Width: 1}
	strokes := []render.Stroke{
		{Width: 8, Cap: render.LineCapButt, Join: render.LineJoinBevel},
		{Width: 8, Cap: render.LineCapRound, Join: render.LineJoinBevel},
		{Width: 8, Cap: render.LineCapSquare, Join: render.LineJoinBevel},
	}
	for i, clr := range []color.RGBA{blue, green, mist} {
		top := float32(32 * i)
		path := polyline(16, top+20, 52, top+20, 80.5, top+10, 112, top+22.5)
		canvas.StrokePath(path, strokes[i], clr)
		canvas.StrokePath(path, thin, white)
	}
	canvas.StrokePath(polyline(16, 2, 16, 94), thin, veil)
	canvas.StrokePath(polyline(112, 2, 112, 94), thin, veil)
}

// drawStrokePathJoins shows the joins. Above, from the left: a miter limit of
// 4 on a corner of 60 degrees, which stays pointed, and on one of 20 degrees,
// which is past the limit and is cut off; no miter limit, which cuts off; a
// bevel; a round join. Below, closed triangles with a miter, a bevel and a
// translucent round join, whose first corner is joined like the others. Stage:
// pictures and paths.
func drawStrokePathJoins(_ stage, canvas render.Canvas) {
	miter := render.Stroke{Width: 6, Join: render.LineJoinMiter, MiterLimit: 4}
	sharp := render.Stroke{Width: 6, Join: render.LineJoinMiter}
	bevel := render.Stroke{Width: 6, Join: render.LineJoinBevel}
	round := render.Stroke{Width: 6, Join: render.LineJoinRound}
	canvas.StrokePath(polyline(5, 40, 15, 22.7, 25, 40), miter, white)
	canvas.StrokePath(polyline(33.1, 49.6, 38, 22, 42.9, 49.6), miter, amber)
	canvas.StrokePath(polyline(51, 40, 61, 22.7, 71, 40), sharp, white)
	canvas.StrokePath(polyline(77, 40, 87, 22.7, 97, 40), bevel, green)
	canvas.StrokePath(polyline(103, 40, 113, 22.7, 123, 40), round, red)
	canvas.StrokePath(polygon(8, 86, 22, 62, 36, 86), miter, white)
	canvas.StrokePath(polygon(50, 86, 64, 62, 78, 86), bevel, green)
	canvas.StrokePath(polygon(92.5, 86.25, 106.5, 62.25, 120.5, 86.25), round, glass)
}

// drawDrawImage shows a picture with translucent pixels at its own size and
// scaled, with both filters, on whole and fractional positions, over itself
// and past the edges. Stage: pictures and paths.
func drawDrawImage(on stage, canvas render.Canvas) {
	picture := on.device.NewImage(checkerPicture())
	draws := []struct {
		left, top, scale float64
		filter           render.Filter
	}{
		{4, 4, 1, render.FilterNearest},
		{16, 4, 2.5, render.FilterNearest},
		{40, 4, 2.5, render.FilterLinear},
		{66.5, 4.25, 1, render.FilterNearest},
		{78.5, 4.25, 1, render.FilterLinear},
		{90.25, 4.75, 2.5, render.FilterLinear},
		{4, 30, 5, render.FilterNearest},
		{50, 30, 5, render.FilterLinear},
		{78.5, 50.25, 5, render.FilterNearest},
		{-24, 74, 5, render.FilterNearest},
		{114, -6, 3, render.FilterLinear},
	}
	for _, call := range draws {
		canvas.DrawImage(picture, call.left, call.top, call.scale, call.filter)
	}
}

// drawDrawMask shows a mask painted in opaque and translucent colors, on
// whole and fractional positions, over a panel, over itself and past the
// edges. Stage: pictures and paths.
func drawDrawMask(on stage, canvas render.Canvas) {
	mask := on.device.NewImage(maskPicture())
	canvas.DrawMask(mask, 4, 4, white)
	canvas.DrawMask(mask, 52.5, 4.25, amber)
	canvas.FillPath(polygon(2, 26, 126, 26, 126, 52, 2, 52), veil)
	canvas.DrawMask(mask, 4, 30, glass)
	canvas.DrawMask(mask, 52.5, 30.25, red)
	canvas.DrawMask(mask, 12, 56, mist)
	canvas.DrawMask(mask, 32.25, 64.75, glass)
	canvas.DrawMask(mask, 80, 60, green)
	canvas.DrawMask(mask, 110, 86, white)
	canvas.DrawMask(mask, -20, 78, blue)
	canvas.DrawMask(mask, 100, -8, white)
}

// drawOffscreen draws on an offscreen, directly and through a Sub, draws it
// on the surface, then clears it and draws something else on it. The first
// picture (top left) must survive the Clear; the later ones show the second
// drawing over a panel, which shows through what Clear left transparent:
// whole, through a Sub of the surface, and at half the size. Stage: pictures
// and paths.
func drawOffscreen(on stage, canvas render.Canvas) {
	off := on.device.NewOffscreen(40, 30)
	defer off.Release()
	off.FillPath(polygon(0, 0, 40, 0, 40, 30, 0, 30), mist)
	off.FillPath(polygon(2, 28, 14, 3, 26, 28), amber)
	off.Sub(image.Rect(22, 6, 36, 24)).FillPath(polygon(29, 0, 48, 15, 29, 30, 10, 15), red)
	canvas.DrawImage(off, 4, 4, 1, render.FilterLinear)

	canvas.FillPath(polygon(2, 42, 126, 42, 126, 94, 2, 94), veil)
	off.Clear()
	off.FillPath(polygon(20, 1, 39, 29, 1, 29), green)
	off.FillPath(polygon(0, 8, 40, 8, 40, 16, 0, 16), glass)
	canvas.DrawImage(off, 4, 52, 1, render.FilterLinear)
	canvas.Sub(image.Rect(56, 58, 82, 76)).DrawImage(off, 50, 52, 1, render.FilterLinear)
	canvas.DrawImage(off, 96.5, 56.25, 0.5, render.FilterLinear)
}

// drawSubPictures draws an image, a mask, a filled path and a stroked path
// through a Sub that cuts each. The thin frame round the image and the faint
// shapes show where the rest would be. The last goes through a Sub of a Sub.
// Stage: pictures and paths.
func drawSubPictures(on stage, canvas render.Canvas) {
	picture := on.device.NewImage(checkerPicture())
	canvas.StrokePath(polygon(15.5, 7.5, 48.5, 7.5, 48.5, 40.5, 15.5, 40.5), render.Stroke{Width: 1}, veil)
	canvas.Sub(image.Rect(22, 14, 42, 34)).DrawImage(picture, 16, 8, 4, render.FilterNearest)

	mask := on.device.NewImage(maskPicture())
	canvas.DrawMask(mask, 76, 16, faint)
	canvas.Sub(image.Rect(86, 20, 106, 28)).DrawMask(mask, 76, 16, amber)

	diamond := polygon(32, 50, 60, 72, 32, 94, 4, 72)
	canvas.FillPath(diamond, faint)
	canvas.Sub(image.Rect(14, 60, 46, 82)).FillPath(diamond, green)

	zigzag := polyline(70, 86, 82, 56, 96, 86, 110, 56, 122, 86)
	stroke := render.Stroke{Width: 6, Cap: render.LineCapRound, Join: render.LineJoinRound}
	canvas.StrokePath(zigzag, stroke, faint)
	canvas.Sub(image.Rect(76, 62, 116, 96)).Sub(image.Rect(64, 48, 104, 78)).StrokePath(zigzag, stroke, white)
}
