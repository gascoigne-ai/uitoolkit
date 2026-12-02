package text

import (
	"math"
	"slices"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
)

// maxOutlineSegments is the longest outline AppendOutline gives. A font file
// says how long its outlines are, and it is untrusted.
const maxOutlineSegments = 1 << 16

// OutlineOp is what an OutlineSegment does.
type OutlineOp uint8

// The outline operations. A contour starts with OutlineMove and is closed by
// whoever fills it.
const (
	// OutlineMove starts a contour at Args[0].
	OutlineMove OutlineOp = iota
	// OutlineLine is a straight line to Args[0].
	OutlineLine
	// OutlineQuad is a quadratic curve with the control point Args[0] to
	// Args[1].
	OutlineQuad
	// OutlineCube is a cubic curve with the control points Args[0] and
	// Args[1] to Args[2].
	OutlineCube
)

// OutlineSegment is one step of a glyph's outline: x and y pairs in pixels from
// the glyph's origin, y down. The points its operation does not use are zero.
// It is not a render.Segment, whose curves are all cubic: a quadratic curve
// stays one here, because raising it to a cubic changes how it is flattened and
// so the coverage of the pixels along it.
type OutlineSegment struct {
	Op   OutlineOp
	Args [3][2]float32
}

// outlineOps is each operation of go-text as ours, with the points it uses.
var outlineOps = [...]struct {
	op     OutlineOp
	points int
}{
	opentype.SegmentOpMoveTo: {OutlineMove, 1},
	opentype.SegmentOpLineTo: {OutlineLine, 1},
	opentype.SegmentOpQuadTo: {OutlineQuad, 2},
	opentype.SegmentOpCubeTo: {OutlineCube, 3},
}

// AppendOutline appends to dst the outline of glyph id at size. For a Glyph
// that AppendGlyphs gave for the same size, moving it by Pen puts it in the
// mask. The outline is the plain one, also for a color, SVG or bitmap glyph.
//
// Nothing is appended for a glyph without an outline, for a number the font has
// no glyph for, for a size that is not a positive finite number, for an outline
// of more than 65536 segments or with a point that is not finite, for a
// composite glyph that would take go-text more than a work budget to expand
// (see maxOutlineWork), and for a font that makes the parser panic.
func (f *FontSource) AppendOutline(dst []OutlineSegment, id GlyphID, size float64) (outline []OutlineSegment) {
	// go-text numbers glyphs in 16 bits: a larger number would wrap.
	if !validSize(size) || id > math.MaxUint16 {
		return dst
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	defer recoverFont("no outline, the font made the parser panic", func() { outline = dst })
	if _, over := f.overBudget[font.GID(id)]; over {
		return dst
	}
	data, ok := f.face.GlyphDataOutline(font.GID(id))
	if !ok {
		return dst
	}
	return appendScaled(dst, data.Segments, f.scale(toFixed(size)))
}

// appendScaled appends segments, which are in font units with y up, in pixels
// with y down. It appends nothing if there are more than maxOutlineSegments or
// a point is not finite.
func appendScaled(dst []OutlineSegment, segments []font.Segment, scale float32) []OutlineSegment {
	if len(segments) > maxOutlineSegments {
		return dst
	}
	result := slices.Grow(dst, len(segments))
	for _, segment := range segments {
		kind := outlineOps[segment.Op]
		scaled := OutlineSegment{Op: kind.op}
		for i, point := range segment.Args[:kind.points] {
			x, y := point.X*scale, point.Y*-scale
			if !finite(x) || !finite(y) {
				return dst
			}
			scaled.Args[i] = [2]float32{x, y}
		}
		result = append(result, scaled)
	}
	return result
}

func finite(value float32) bool {
	return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0)
}
