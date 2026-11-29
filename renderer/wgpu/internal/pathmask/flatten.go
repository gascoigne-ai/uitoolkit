// Package pathmask turns a path into the coverage bytes of its fill or of its
// stroke: it flattens the curves, builds the outline of a stroke as
// render.Stroke describes it, and rasterises the outline's closed polygons with
// golang.org/x/image/vector, in a window of whole pixels. A path may come from
// an untrusted file, so one call is bounded: MaxPoints limits what is built,
// and every edge is cut to the window before it is rasterised, so that far
// coordinates cost no more than near ones.
package pathmask

import (
	"math"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// MaxPoints is the most segments one call takes, and the most points it makes:
// those of the flattened path and of its outline together. A call past either
// draws nothing.
const MaxPoints = 1 << 18

const (
	// flatness is how far a control point may lie from the chord of a cubic
	// that is drawn as the chord, and an arc from the chords it is drawn as.
	flatness = 1.0 / 16
	// maxDepth is how often a cubic is halved at most.
	maxDepth = 16
	// samePoint is the distance below which a point is the one before it.
	samePoint = 1e-4
)

type point struct{ x, y float64 }

func (a point) plus(other point) point  { return point{a.x + other.x, a.y + other.y} }
func (a point) minus(other point) point { return point{a.x - other.x, a.y - other.y} }
func (a point) times(by float64) point  { return point{a.x * by, a.y * by} }
func (a point) length() float64         { return math.Hypot(a.x, a.y) }
func middle(a, b point) point           { return a.plus(b).times(0.5) }

// AppendFinite appends to dst the contours of segments whose coordinates are
// all finite, each starting with a VerbMove. A line or cubic that follows a
// VerbClose starts at the start of the closed contour; one with no contour
// before it starts at its own first point. A VerbClose with no contour to close
// is dropped. More than MaxPoints segments append nothing.
func AppendFinite(dst, segments []render.Segment) []render.Segment {
	if len(segments) > MaxPoints {
		return dst
	}
	var (
		first        = len(dst)
		start        [6]float32
		started      bool
		open, finite bool
	)
	end := func() {
		if open && !finite {
			dst = dst[:first]
		}
		open = false
	}
	begin := func(at [6]float32) {
		end()
		start = [6]float32{at[0], at[1]}
		first, open, started, finite = len(dst), true, true, isFinite(start[:2])
		dst = append(dst, render.Segment{Verb: render.VerbMove, Coords: start})
	}
	for _, segment := range segments {
		switch {
		case segment.Verb == render.VerbMove:
			begin(segment.Coords)
		case segment.Verb == render.VerbClose:
			if open {
				dst = append(dst, segment)
				end()
			}
		default:
			if !open && started {
				begin(start)
			} else if !open {
				begin(segment.Coords)
			}
			dst = append(dst, segment)
			finite = finite && isFinite(segment.Coords[:])
		}
	}
	end()
	return dst
}

func isFinite(values []float32) bool {
	for _, value := range values {
		if value-value != 0 {
			return false
		}
	}
	return true
}

// budget is how many points a call may still make. It turns negative once more
// were asked for.
type budget int

func (left *budget) spend() bool {
	if *left >= 0 {
		*left--
	}
	return *left >= 0
}

// contour is one flattened contour: no point is the one before it, and the last
// of a closed one is not its first.
type contour struct {
	points []point
	closed bool
}

func (flat *contour) add(next point) {
	if n := len(flat.points); n == 0 || next.minus(flat.points[n-1]).length() >= samePoint {
		flat.points = append(flat.points, next)
	}
}

// flatten is the finite contours of segments as lines. It reports false when the
// budget does not hold them.
func flatten(segments []render.Segment, left *budget) ([]contour, bool) {
	if len(segments) > MaxPoints {
		return nil, false
	}
	var contours []contour
	var pen point
	for _, segment := range AppendFinite(nil, segments) {
		at := segment.Coords
		pointAt := func(i int) point { return point{float64(at[i]), float64(at[i+1])} }
		if segment.Verb == render.VerbMove {
			contours = append(contours, contour{})
		}
		current := &contours[len(contours)-1]
		switch segment.Verb {
		case render.VerbMove, render.VerbLine:
			pen = pointAt(0)
			if left.spend() {
				current.add(pen)
			}
		case render.VerbCubic:
			curve := [4]point{pen, pointAt(0), pointAt(2), pointAt(4)}
			current.cubic(curve, 0, left)
			pen = curve[3]
		case render.VerbClose:
			current.close()
		}
		if *left < 0 {
			return nil, false
		}
	}
	return contours, true
}

// cubic adds the points of a curve after its first, halving it until it is flat.
func (flat *contour) cubic(curve [4]point, depth int, left *budget) {
	if depth == maxDepth || offChord(curve[1], curve[0], curve[3]) <= flatness && offChord(curve[2], curve[0], curve[3]) <= flatness {
		if left.spend() {
			flat.add(curve[3])
		}
		return
	}
	a, b, c := middle(curve[0], curve[1]), middle(curve[1], curve[2]), middle(curve[2], curve[3])
	ab, bc := middle(a, b), middle(b, c)
	half := middle(ab, bc)
	flat.cubic([4]point{curve[0], a, ab, half}, depth+1, left)
	if *left >= 0 {
		flat.cubic([4]point{half, bc, c, curve[3]}, depth+1, left)
	}
}

// offChord is the distance of a point from the chord from start to end, the
// segment and not its line: a control point on the line but past an end makes
// the curve run past that end.
func offChord(from, start, end point) float64 {
	chord, to := end.minus(start), from.minus(start)
	along := 0.0
	if square := chord.x*chord.x + chord.y*chord.y; square > 0 {
		along = min(max((to.x*chord.x+to.y*chord.y)/square, 0), 1)
	}
	return to.minus(chord.times(along)).length()
}

func (flat *contour) close() {
	flat.closed = true
	for n := len(flat.points); n > 1 && flat.points[n-1].minus(flat.points[0]).length() < samePoint; n-- {
		flat.points = flat.points[:n-1]
	}
}

// Outline is the closed polygons of one call, filled by the non-zero rule. The
// zero value holds none and covers nothing.
type Outline struct {
	points []point
	// ends is where each polygon ends in points.
	ends []int
}

// Fill is the outline of the inside of a path: every contour, closed. It holds
// nothing when the call is past MaxPoints.
func Fill(segments []render.Segment) Outline {
	left := budget(MaxPoints)
	contours, ok := flatten(segments, &left)
	if !ok {
		return Outline{}
	}
	var outline Outline
	for _, flat := range contours {
		// Fewer than three points enclose nothing.
		if len(flat.points) < 3 {
			continue
		}
		for _, at := range flat.points {
			if !left.spend() {
				return Outline{}
			}
			outline.points = append(outline.points, at)
		}
		outline.ends = append(outline.ends, len(outline.points))
	}
	return outline
}
