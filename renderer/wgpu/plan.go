// Which Canvas call becomes which shape and which anti-aliasing. The branches
// are those of the reference, renderer/ebiten's canvas.go; a rounded shape is
// then covered by its signed distance, not as the reference covers it. Each
// plan function returns the instance without its quad, and false when the call
// draws nothing.

package wgpurender

import (
	"image"
	"image/color"
	"math"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// whole reports whether all four edges of box are on whole pixels.
func whole(box render.Box) bool {
	for _, edge := range [4]float32{box.X0, box.Y0, box.X1, box.Y1} {
		if !wholeNumber(edge) {
			return false
		}
	}
	return true
}

func wholeNumber(value float32) bool { return value == float32(math.Trunc(float64(value))) }

// shaped is an instance of one or two colors. A color that is zero in every
// channel changes nothing under source-over; one of zero alpha and some color
// is kept, for it adds light.
func shaped(kind shapeKind, box render.Box, params [4]float32, top, bottom color.RGBA) (instance, bool) {
	if top == (color.RGBA{}) && bottom == (color.RGBA{}) {
		return instance{}, false
	}
	return instance{
		box:    [4]float32{box.X0, box.Y0, box.X1, box.Y1},
		params: params,
		top:    packColor(top),
		bottom: packColor(bottom),
		kind:   kind,
	}, true
}

// sorted is box with its edges in order: the reference covers the rectangle of
// an inverted box too.
func sorted(box render.Box) render.Box {
	return render.Box{X0: min(box.X0, box.X1), Y0: min(box.Y0, box.Y1), X1: max(box.X0, box.X1), Y1: max(box.Y0, box.Y1)}
}

func planFillRect(box render.Box, clr color.RGBA) (instance, bool) {
	rule := aaCentre
	if !whole(box) {
		rule = aaVector8
	}
	return shaped(kindOf(shapeRect, rule, 0, false), sorted(box), [4]float32{}, clr, clr)
}

func planFillRectGradient(box render.Box, top, bottom color.RGBA) (instance, bool) {
	rule := aaCentre
	if !whole(box) {
		rule = aaTriangles4
	}
	// Every vertex of an upside down box takes the top color in the reference.
	if box.Y1 < box.Y0 {
		bottom = top
	}
	return shaped(kindOf(shapeRect, rule, 0, top != bottom), sorted(box), [4]float32{}, top, bottom)
}

// cornerRadius is the radius of the corners of a rounded shape in box, as the
// reference clamps it: radius to a whole number of at least one and at most
// half the shorter side, cut to whole pixels. Below one the box is too small to
// round.
func cornerRadius(box render.Box, radius float32) float32 {
	rounded := float32(max(1, math.Round(float64(radius))))
	return min(rounded, float32(math.Floor(float64(min(box.X1-box.X0, box.Y1-box.Y0))/2)))
}

func planFillRoundRect(box render.Box, radius float32, corners render.Corners, top, bottom color.RGBA) (instance, bool) {
	// Written so that a radius that is not a number is a square fill.
	if !(radius >= 1) || corners == 0 {
		if top == bottom {
			return planFillRect(box, top)
		}
		return planFillRectGradient(box, top, bottom)
	}
	r := cornerRadius(box, radius)
	if !(r >= 1) {
		return planFillRectGradient(box, top, bottom)
	}
	kind := kindOf(shapeRoundFill, aaSDF, corners, top != bottom)
	return shaped(kind, box, [4]float32{r}, top, bottom)
}

func planStrokeRect(box render.Box, width float32, clr color.RGBA) (instance, bool) {
	if !(width > 0) {
		return instance{}, false
	}
	rule := aaCentre
	if !whole(box) || !wholeNumber(width) {
		rule = aaVector8
	}
	// The reference fills the box when the lines of a whole border meet.
	if rule == aaCentre && (width >= box.X1-box.X0-width || width >= box.Y1-box.Y0-width) {
		return planFillRect(box, clr)
	}
	return shaped(kindOf(shapeFrame, rule, 0, false), box, [4]float32{0, 0, width}, clr, clr)
}

// planStrokeRoundRect keeps the width as it is along the whole outline, cut to
// half the shorter side, where the outline is a fill. The reference does
// otherwise: it cuts the width to the radius, and in the corners to whole
// pixels, so that they are empty below a width of one.
func planStrokeRoundRect(box render.Box, radius, width float32, clr color.RGBA) (instance, bool) {
	if !(radius >= 1) {
		return planStrokeRect(box, width, clr)
	}
	r := cornerRadius(box, radius)
	if !(r >= 1) {
		return planStrokeRect(box, width, clr)
	}
	if !(width > 0) {
		return instance{}, false
	}
	width = min(width, min(box.X1-box.X0, box.Y1-box.Y0)/2)
	kind := kindOf(shapeRing, aaSDF, render.CornersAll, false)
	return shaped(kind, box, [4]float32{r, 0, width}, clr, clr)
}

// lineLimit bounds the coordinates of a line's corners, so that the shader's
// 32-bit integers hold them in 256ths of a pixel and the differences of two.
const lineLimit = 1 << 20

// planStrokeLine gives the shader the four corners of the stroke as the
// reference's rasteriser sees them: computed in float32 and snapped to 256ths
// of a pixel, in the box and then the params. A distance from the line would
// put the samples that lie near an edge on another side. They run clockwise on
// the screen, which the edge tests of the shader rely on.
func planStrokeLine(x0, y0, x1, y1, width float32, clr color.RGBA) (instance, bool) {
	from, to := vertex{x0, y0}, vertex{x1, y1}
	along := to.minus(from)
	if !(width > 0) || along == (vertex{}) {
		return instance{}, false
	}
	side := along.perpendicular().unit().times(width / 2)
	var corners [8]float32
	for i, corner := range [4]vertex{from.minus(side), to.minus(side), to.plus(side), from.plus(side)} {
		for axis, value := range [2]float32{corner.x, corner.y} {
			if math.IsNaN(float64(value)) {
				return instance{}, false
			}
			corners[2*i+axis] = float32(snap(min(max(value, -lineLimit), lineLimit)))
		}
	}
	planned, drawn := shaped(kindOf(shapeLine, aaVector8, 0, false), render.Box{}, [4]float32{}, clr, clr)
	planned.box, planned.params = [4]float32(corners[:4]), [4]float32(corners[4:])
	return planned, drawn
}

// boundsOf is the rectangle an instance draws within: its box, and for a line
// the one around its corners.
func boundsOf(planned instance) render.Box {
	box := render.Box{X0: planned.box[0], Y0: planned.box[1], X1: planned.box[2], Y1: planned.box[3]}
	if planned.kind.shape() != shapeLine {
		return box
	}
	bounds := render.Box{X0: box.X0, Y0: box.Y0, X1: box.X0, Y1: box.Y0}
	for _, corner := range [3]vertex{{box.X1, box.Y1}, {planned.params[0], planned.params[1]}, {planned.params[2], planned.params[3]}} {
		bounds.X0, bounds.Y0 = min(bounds.X0, corner.x), min(bounds.Y0, corner.y)
		bounds.X1, bounds.Y1 = max(bounds.X1, corner.x), max(bounds.Y1, corner.y)
	}
	return bounds
}

// quadOf is the whole pixels around bounds, grown by one for what lies off a
// pixel's centre, cut to clip, in the normalised device coordinates of a target
// of size. It reports false when no pixel is left, as for bounds that are not
// numbers. No number becomes an int, so no size of box overflows.
func quadOf(bounds render.Box, clip image.Rectangle, size image.Point) ([4]float32, bool) {
	x0, y0 := math.Floor(float64(bounds.X0))-1, math.Floor(float64(bounds.Y0))-1
	x1, y1 := math.Ceil(float64(bounds.X1))+1, math.Ceil(float64(bounds.Y1))+1
	x0, y0 = max(x0, float64(clip.Min.X)), max(y0, float64(clip.Min.Y))
	x1, y1 = min(x1, float64(clip.Max.X)), min(y1, float64(clip.Max.Y))
	if !(x1 > x0 && y1 > y0) {
		return [4]float32{}, false
	}
	across := func(edge float64) float32 { return float32(2*edge/float64(size.X) - 1) }
	down := func(edge float64) float32 { return float32(1 - 2*edge/float64(size.Y)) }
	return [4]float32{across(x0), down(y0), across(x1), down(y1)}, true
}

// pictured is an instance of programPicture that covers box.
func pictured(kind shape, box [4]float32, params [4]float32, clr color.RGBA) instance {
	return instance{box: box, params: params, top: packColor(clr), kind: kindOf(kind, aaCentre, 0, false)}
}

// tie is how far an edge of a picture that lies on a pixel centre is moved.
const tie = 1.0 / 1024

// pictureEdge is where an edge of a picture or a mask is drawn. One that lies on
// a pixel centre is taken as just past it, as the reference decides such a tie:
// the centre on a left or top edge is outside, the one on a right or bottom edge
// inside, and each pixel takes the texel before the boundary it lies on.
func pictureEdge(at float64) float32 {
	if at-math.Floor(at) == 0.5 {
		at += tie
	}
	return float32(at)
}

// pictureBox is the box of a picture width by height pixels at left, top.
func pictureBox(left, top, width, height float64) [4]float32 {
	return [4]float32{pictureEdge(left), pictureEdge(top), pictureEdge(left + width), pictureEdge(top + height)}
}

// linearEdge is where the reference draws an edge of a picture it samples
// linearly: not where it lies, but moved to 0, 5, 11 or 16 sixteenths of its
// pixel, from below 3 sixteenths, below 8, below 13 and above. So a picture
// drawn at its own size a quarter of a pixel off is blended 11 to 5, and one an
// eighth off is copied. Measured on renderer/ebiten under Xvfb and Mesa at every
// 64th of a pixel (pictures_test.go has what it drew); why it is so was not
// looked into. It is copied because a program that changes renderers then sees
// the same picture; true positions would be this function left out, and a limit
// of its own for draw-image.
func linearEdge(at float64) float32 {
	pixel := math.Floor(at)
	switch part := at - pixel; {
	case part < 3.0/16:
		return float32(pixel)
	case part < 8.0/16:
		return float32(pixel + 5.0/16)
	case part < 13.0/16:
		return float32(pixel + 11.0/16)
	}
	return float32(pixel + 1)
}

// planImage is a picture of size scaled into a box at left, top, over which its
// texels are spread evenly. A nearest picture is drawn where it lies; a linear
// one has each edge of its box moved by linearEdge. The params are the texels a
// pixel along each axis, which the shader multiplies by: WGSL rounds a product
// exactly and a quotient only closely.
func planImage(size image.Point, left, top, scale float64, filter render.Filter) (instance, bool) {
	inverse := float32(1 / scale)
	if !(scale > 0 && inverse > 0) || inverse > math.MaxFloat32 {
		return instance{}, false
	}
	width, height := float64(size.X)*scale, float64(size.Y)*scale
	box := pictureBox(left, top, width, height)
	across, down := inverse, inverse
	if filter == render.FilterLinear {
		box = [4]float32{linearEdge(left), linearEdge(top), linearEdge(left + width), linearEdge(top + height)}
		// A picture so small that its edges meet covers no pixel.
		if !(box[2] > box[0] && box[3] > box[1]) {
			return instance{}, false
		}
		across, down = float32(size.X)/(box[2]-box[0]), float32(size.Y)/(box[3]-box[1])
	}
	return pictured(shapeImage, box, [4]float32{across, down, float32(filter)}, color.RGBA{}), true
}

// planMask is clr through a mask of size at left, top.
func planMask(size image.Point, left, top float64, clr color.RGBA) (instance, bool) {
	box := pictureBox(left, top, float64(size.X), float64(size.Y))
	return pictured(shapeMask, box, [4]float32{}, clr), clr != (color.RGBA{})
}
