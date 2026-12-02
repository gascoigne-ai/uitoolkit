// Package glyphmask makes the coverage mask of one glyph as Ebitengine's
// text/v2, the reference, makes it: the outline moved into the mask in float32
// and filled by golang.org/x/image/vector in a rasteriser of the mask's own
// size, which for a side under 513 px is its fixed point. A mask of the same
// outline is then the same bytes, so a renderer that places it where the
// reference does draws what the reference draws.
//
// It is apart from internal/pathmask on purpose. That package makes its
// rasteriser longer than the mask, so that the library takes floating point,
// and cuts edges to the mask: both change bytes.
package glyphmask

import (
	"image"
	"image/draw"
	"math"

	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	"github.com/gascoigne-ai/uitoolkit/internal/text"
)

// MaxSide is the longest side of a mask. It is under the side at which
// x/image/vector leaves its fixed point.
const MaxSide = 512

// slack is how far, in pixels, a point of an outline may lie outside its mask.
// A glyph's box is cut to 1/64 px toward zero, so a point may lie that far
// before the left or the top edge; twice that leaves room for how float32
// rounds. The rasteriser cuts what lies there, as it does for the reference.
const slack = 1.0 / 32

// points is how many of a segment's Args each operation uses.
var points = [...]int{text.OutlineMove: 1, text.OutlineLine: 1, text.OutlineQuad: 2, text.OutlineCube: 3}

// Rasterizer makes masks and reuses its buffers. The zero value is ready; it is
// used by one goroutine at a time.
type Rasterizer struct {
	raster vector.Rasterizer
	// picture is what the library fills, kept for the next mask: at most
	// MaxSide squared pixels of 4 bytes.
	picture []byte
	// rows counts the rows of pixels that the points of each segment of the
	// last mask span. The library walks the straight pieces it cuts a curve
	// into, which lie within those rows, so its work is a bounded multiple of
	// this. The tests hold the segments to the mask with it.
	rows int
}

// Mask is the coverage of outline, moved by pen, in a mask size pixels large,
// by the non-zero rule. It reports false, and does no work, for a side below 1
// or past MaxSide and for an outline that does not fit: one with a point,
// control points included, outside the mask. A font file is untrusted and the
// box of a glyph is only what the font says it is, so such an outline is for
// the caller to draw some other way, cut to what it draws on; the rasteriser
// would walk every row and column it spans, and cut the glyph to the box.
func (rasterizer *Rasterizer) Mask(outline []text.OutlineSegment, pen fixed.Point26_6, size image.Point) (*image.Alpha, bool) {
	rasterizer.rows = 0
	if size.X < 1 || size.Y < 1 || size.X > MaxSide || size.Y > MaxSide {
		return nil, false
	}
	// Each converted on its own, so that no machine fuses the division with the
	// sums below, which would round once where the reference rounds twice.
	biasX, biasY := float32(float32(pen.X)/64), float32(float32(pen.Y)/64)
	if !fits(outline, biasX, biasY, size) {
		return nil, false
	}
	raster := &rasterizer.raster
	raster.Reset(size.X, size.Y)
	// After Reset, which sets it back to Over.
	raster.DrawOp = draw.Src
	penY := float32(0)
	for _, segment := range outline {
		var x, y [3]float32
		low, high := penY, penY
		for i := range points[segment.Op] {
			x[i], y[i] = segment.Args[i][0]+biasX, segment.Args[i][1]+biasY
			low, high = min(low, y[i]), max(high, y[i])
			penY = y[i]
		}
		switch segment.Op {
		case text.OutlineMove:
			raster.MoveTo(x[0], y[0])
			continue
		case text.OutlineLine:
			raster.LineTo(x[0], y[0])
		case text.OutlineQuad:
			raster.QuadTo(x[0], y[0], x[1], y[1])
		case text.OutlineCube:
			raster.CubeTo(x[0], y[0], x[1], y[1], x[2], y[2])
		}
		rasterizer.rows += int(math.Ceil(float64(high)) - math.Floor(float64(low)))
	}
	// Once, at the end, as the reference does: not for each contour.
	raster.ClosePath()
	return rasterizer.draw(size), true
}

// draw fills what the rasteriser holds into a mask of size. It fills an RGBA
// picture and takes its alpha, as the reference does; into an image.Alpha the
// library adds up on another path.
func (rasterizer *Rasterizer) draw(size image.Point) *image.Alpha {
	need := 4 * size.X * size.Y
	if cap(rasterizer.picture) < need {
		rasterizer.picture = make([]byte, need)
	}
	picture := &image.RGBA{Pix: rasterizer.picture[:need], Stride: 4 * size.X, Rect: image.Rectangle{Max: size}}
	rasterizer.raster.Draw(picture, picture.Rect, image.Opaque, image.Point{})
	mask := image.NewAlpha(picture.Rect)
	for i := range mask.Pix {
		mask.Pix[i] = picture.Pix[4*i+3]
	}
	return mask
}

// fits reports whether every point of outline, moved by the bias, lies in a
// mask of size, or no more than slack outside it. A point that is not a number
// does not.
func fits(outline []text.OutlineSegment, biasX, biasY float32, size image.Point) bool {
	rightmost, lowest := float32(size.X)+slack, float32(size.Y)+slack
	for _, segment := range outline {
		if int(segment.Op) >= len(points) {
			return false
		}
		for _, at := range segment.Args[:points[segment.Op]] {
			x, y := at[0]+biasX, at[1]+biasY
			if !(x >= -slack && x <= rightmost && y >= -slack && y <= lowest) {
				return false
			}
		}
	}
	return true
}
