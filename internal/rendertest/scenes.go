package rendertest

import (
	"image"
	"image/color"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// The size of the surface every scene draws on, small enough that a golden is
// looked at as a whole.
const (
	sceneW = 128
	sceneH = 96
)

// backdrop fills the surface before each scene, so that every golden is
// opaque.
var backdrop = color.RGBA{32, 32, 36, 255}

// scene is one picture of the suite. Its name is the stem of its golden. It
// draws the same every time: no clock, no random numbers, no iteration over a
// map; it builds its images in code and releases its offscreens before it
// returns. The ops of one scene belong to one stage of a renderer being
// written (geometry, pictures and paths, or text), which its doc comment
// names.
type scene struct {
	name string
	draw func(on stage, canvas render.Canvas)
}

// stage is what a scene draws with besides the canvas.
type stage struct {
	device render.Device
	font   render.FontSource
}

// scenes is the suite in the order it runs. It is a slice and not a map
// because the order of drawing and allocating is part of what a renderer does.
// Revisit if a scene needs more than a name and a draw func, or past about 60
// scenes.
var scenes = []scene{
	{"fill-rect", drawFillRect},
	{"fill-rect-gradient", drawFillRectGradient},
	{"fill-round-rect", drawFillRoundRect},
	{"stroke-rect", drawStrokeRect},
	{"stroke-round-rect", drawStrokeRoundRect},
	{"stroke-line", drawStrokeLine},
	{"sub-shapes", drawSubShapes},
	{"sub-round-shapes", drawSubRoundShapes},
	{"fill-path", drawFillPath},
	{"stroke-path-caps", drawStrokePathCaps},
	{"stroke-path-joins", drawStrokePathJoins},
	{"draw-image", drawDrawImage},
	{"draw-mask", drawDrawMask},
	{"offscreen", drawOffscreen},
	{"sub-pictures", drawSubPictures},
	{"draw-text", drawDrawText},
}

// The colors of the scenes, alpha-premultiplied. The translucent ones show a
// renderer that reads them as straight alpha.
var (
	white = color.RGBA{230, 230, 236, 255}
	red   = color.RGBA{220, 60, 50, 255}
	green = color.RGBA{60, 180, 90, 255}
	blue  = color.RGBA{60, 110, 230, 255}
	amber = color.RGBA{240, 180, 40, 255}
	glass = color.RGBA{120, 40, 10, 160}
	mist  = color.RGBA{20, 90, 140, 160}
	veil  = color.RGBA{150, 150, 150, 150}
	// faint marks where a shape would be without a clip, and guide lines.
	faint = color.RGBA{60, 60, 60, 70}
)

// everything is more than the surface, so that only a clip bounds it.
var everything = area(-sceneW, -sceneH, 2*sceneW, 2*sceneH)

func area(x0, y0, x1, y1 float32) render.Box { return render.Box{X0: x0, Y0: y0, X1: x1, Y1: y1} }

// polyline is the open path through points, given as x, y pairs.
func polyline(points ...float32) *render.Path {
	var path render.Path
	addContour(&path, points)
	return &path
}

// polygon is the closed path through points, given as x, y pairs.
func polygon(points ...float32) *render.Path {
	path := polyline(points...)
	path.Close()
	return path
}

// addContour adds a contour through points, given as x, y pairs, to path.
func addContour(path *render.Path, points []float32) {
	path.MoveTo(points[0], points[1])
	for i := 2; i < len(points); i += 2 {
		path.LineTo(points[i], points[i+1])
	}
}

// checkerPicture is 8 by 8 pixels in cells of two: opaque amber and
// translucent blue, with a red cell at the top left and a transparent one at
// the bottom right to show which way round it was drawn.
func checkerPicture() *image.RGBA {
	picture := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := range 8 {
		for x := range 8 {
			clr := amber
			if (x/2+y/2)%2 == 1 {
				clr = color.RGBA{20, 60, 120, 128}
			}
			switch {
			case x < 2 && y < 2:
				clr = red
			case x >= 6 && y >= 6:
				clr = color.RGBA{}
			}
			picture.SetRGBA(x, y, clr)
		}
	}
	return picture
}

// The size of maskPicture.
const (
	maskW = 40
	maskH = 16
)

// maskPicture is a mask whose upper half is an alpha ramp from left to right
// and whose lower half is a checker of cells of two pixels, opaque and
// transparent on the left, opaque and weak on the right.
func maskPicture() *image.RGBA {
	picture := image.NewRGBA(image.Rect(0, 0, maskW, maskH))
	for y := range maskH {
		for x := range maskW {
			alpha := uint8(x * 255 / (maskW - 1))
			if y >= maskH/2 {
				alpha = 255
				if (x/2+y/2)%2 == 1 {
					alpha = 0
					if x >= maskW/2 {
						alpha = 96
					}
				}
			}
			picture.SetRGBA(x, y, color.RGBA{alpha, alpha, alpha, alpha})
		}
	}
	return picture
}
