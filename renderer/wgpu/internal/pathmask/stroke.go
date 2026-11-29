// The outline of a stroke. It is a sum of pieces that all wind one way: a
// rectangle for each segment, a wedge on the outer side of each corner and the
// caps. For that the inner side of a corner goes through the vertex itself. A
// pixel inside the stroke is then wound once or more, never zero times and
// never against, so there is no hole and no seam between pieces. The
// rasteriser takes the absolute sum of signed areas, cut to one, so a pixel on
// an edge where two pieces overlap (an inner corner, segments shorter than the
// width, a path that crosses itself or turns right back) is covered too much,
// never too little.

package pathmask

import (
	"math"
	"slices"

	"github.com/gascoigne-ai/uitoolkit/render"
)

const (
	// straight is the sine of the angle between two segments below which they
	// are taken to run along one line, on or back.
	straight = 1e-6
	// maxArcChords is the most chords of one arc.
	maxArcChords = 256
)

// stroker builds the outline of one stroke.
type stroker struct {
	stroke  render.Stroke
	half    float64
	outline Outline
	left    budget
}

// Stroke is the outline of a path stroked as stroke says. A width that is not a
// positive finite number draws nothing, nor does a contour of one point, with
// any cap. It holds nothing when the call is past MaxPoints. A MiterLimit is
// compared in float32, its own type, so that a limit of exactly the ratio of a
// corner keeps its point.
func Stroke(segments []render.Segment, stroke render.Stroke) Outline {
	half := float64(stroke.Width) / 2
	if !(half > 0) || math.IsInf(half, 1) {
		return Outline{}
	}
	building := stroker{stroke: stroke, half: half, left: MaxPoints}
	contours, ok := flatten(segments, &building.left)
	if !ok {
		return Outline{}
	}
	for _, flat := range contours {
		building.contour(flat)
		if building.left < 0 {
			return Outline{}
		}
	}
	return building.outline
}

// contour adds the outline of one contour: two rings for a closed one, and for
// an open one a single polygon out along one side and back along the other.
// Walking the points backwards gives the other side.
func (building *stroker) contour(flat contour) {
	if len(flat.points) < 2 {
		return
	}
	back := slices.Clone(flat.points)
	slices.Reverse(back)
	if flat.closed {
		building.ring(flat.points, true)
		building.end()
		building.ring(back, false)
		building.end()
		return
	}
	building.side(flat.points, true)
	building.side(back, false)
	building.end()
}

func (building *stroker) emit(at point) {
	if building.left.spend() {
		building.outline.points = append(building.outline.points, at)
	}
}

func (building *stroker) end() {
	building.outline.ends = append(building.outline.ends, len(building.outline.points))
}

// direction is the unit vector from one point to another, which differ.
func direction(from, to point) point {
	along := to.minus(from)
	return along.times(1 / along.length())
}

// normal is a direction turned by a right angle: the side a walk draws on.
func normal(of point) point { return point{-of.y, of.x} }

// offset is half the width away from a point toward a unit vector, or a sum of
// them.
func (building *stroker) offset(from, toward point) point {
	return from.plus(toward.times(building.half))
}

// side walks an open contour along one side and caps its far end.
func (building *stroker) side(points []point, first bool) {
	last := len(points) - 1
	building.emit(building.offset(points[0], normal(direction(points[0], points[1]))))
	for i := 1; i < last && building.left >= 0; i++ {
		building.join(points[i], direction(points[i-1], points[i]), direction(points[i], points[i+1]), first)
	}
	along := direction(points[last-1], points[last])
	building.emit(building.offset(points[last], normal(along)))
	building.cap(points[last], along)
}

// ring walks a closed contour along one side, with a join at every point.
func (building *stroker) ring(points []point, first bool) {
	n := len(points)
	for i := 0; i < n && building.left >= 0; i++ {
		before, at, after := points[(i+n-1)%n], points[i], points[(i+1)%n]
		building.join(at, direction(before, at), direction(at, after), first)
	}
}

// join takes a side from the segment that arrives at a vertex in the direction
// in to the one that leaves it in out. first tells the first walk of the two of
// a contour: where a path turns right back, both sides are the outer one, and
// only the first walk draws the round of it, which would be wound twice else.
func (building *stroker) join(at, in, out point, first bool) {
	cross, dot := in.x*out.y-in.y*out.x, in.x*out.x+in.y*out.y
	building.emit(building.offset(at, normal(in)))
	switch {
	case math.Abs(cross) < straight && dot > 0:
		// One line: no join, and no miter that rounding would send away.
	case math.Abs(cross) < straight:
		// Turning right back, a miter would have no end: it is flat, as a
		// bevel is.
		if building.stroke.Join == render.LineJoinRound && first {
			building.arc(at, normal(in), -math.Pi)
		}
	case cross > 0:
		// This is the inner side: through the vertex.
		building.emit(at)
	case building.stroke.Join == render.LineJoinRound:
		building.arc(at, normal(in), math.Atan2(cross, dot))
	case building.stroke.Join == render.LineJoinMiter:
		// The miter's length over the width is one over the sine of half the
		// angle inside the corner.
		ratio := 1 / math.Sqrt((1+dot)/2)
		if float32(ratio) <= building.stroke.MiterLimit && !math.IsInf(ratio, 1) {
			building.emit(building.offset(at, normal(in).plus(normal(out)).times(1/(1+dot))))
		}
	}
	building.emit(building.offset(at, normal(out)))
}

// cap closes the end of an open side: from the side's last point to the one
// across the end.
func (building *stroker) cap(at, along point) {
	across := normal(along)
	switch building.stroke.Cap {
	case render.LineCapSquare:
		building.emit(building.offset(at, across.plus(along)))
		building.emit(building.offset(at, along.minus(across)))
	case render.LineCapRound:
		building.arc(at, across, -math.Pi)
	}
}

// arc adds the points between the ends of an arc of radius half the width, which
// starts toward from and turns by angle. They lie on the circle, so the chords
// leave out at most the flatness.
func (building *stroker) arc(centre, from point, angle float64) {
	chords := arcChords(math.Abs(angle), building.half)
	for i := 1; i < chords; i++ {
		sin, cos := math.Sincos(angle * float64(i) / float64(chords))
		building.emit(building.offset(centre, point{from.x*cos - from.y*sin, from.x*sin + from.y*cos}))
	}
}

// arcChords is how many chords an arc of angle and radius takes: enough to stay
// within the flatness, at least one for each quarter turn.
func arcChords(angle, radius float64) int {
	// A radius below half the flatness has no such angle: clamped, one chord
	// may span a whole turn.
	step := 2 * math.Acos(max(1-flatness/radius, -1))
	needed := max(math.Ceil(angle/step), math.Ceil(angle/(math.Pi/2)-1e-9))
	return int(min(needed, maxArcChords))
}
