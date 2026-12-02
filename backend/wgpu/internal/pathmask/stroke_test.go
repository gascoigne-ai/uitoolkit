package pathmask

import (
	"image"
	"math"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
)

func TestButtCapsEndAtTheEnds(t *testing.T) {
	line := polyline(10, 10, 30, 10)

	exact(t, stroked(line, render.Stroke{Width: 4}), image.Rect(10, 8, 30, 12), image.Rectangle{})

	// From 8.5 to 11.5: the edge rows are covered by half.
	mask := stroked(line, render.Stroke{Width: 3})
	for _, y := range []int{8, 11} {
		if got := int(mask.AlphaAt(20, y).A); got < 127 || got > 129 {
			t.Errorf("row %d is %d, want 128 within 1", y, got)
		}
	}
	expect(t, mask, 20, 9, 255)
	expect(t, mask, 20, 7, 0)
}

func TestSquareCapsReachHalfTheWidthPastTheEnds(t *testing.T) {
	mask := stroked(polyline(10, 10, 30, 10), render.Stroke{Width: 4, Cap: render.LineCapSquare})

	exact(t, mask, image.Rect(8, 8, 32, 12), image.Rectangle{})
}

func TestRoundCapsAreHalfCircles(t *testing.T) {
	mask := stroked(polyline(10, 10, 30, 10), render.Stroke{Width: 4, Cap: render.LineCapRound})

	compare(t, mask, oracle(nearPolyline(2, point{10, 10}, point{30, 10})), oracleSlack+arcSlack)
	within(t, "area", area(mask), 80+4*math.Pi, 0.005)
}

func TestMiterAndBevelFollowTheLimit(t *testing.T) {
	corner := polyline(10, 10, 30, 10, 30, 30)
	tests := []struct {
		name  string
		limit float32
		tip   uint8
	}{
		{"limit 4 keeps the point", 4, 255},
		{"limit 1.41 bevels", 1.41, 0},
		{"limit 0 bevels", 0, 0},
		{"a limit below 1 bevels", 0.5, 0},
		{"a limit that is not a number bevels", float32(math.NaN()), 0},
		// Compared in float32, the type of MiterLimit: in float64 the
		// float32 nearest to √2 is below it.
		{"limit exactly √2 keeps the point", float32(math.Sqrt2), 255},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mask := stroked(corner, render.Stroke{Width: 4, MiterLimit: test.limit})

			// The pixel inside the corner of the miter point at 32,8.
			expect(t, mask, 31, 8, test.tip)
			expect(t, mask, 29, 8, 255)
			expect(t, mask, 31, 11, 255)
		})
	}
}

// The corners of 60 and 20 degrees of the scene stroke-path-joins.
func TestMiterLimitOfTheSceneCorners(t *testing.T) {
	stroke := render.Stroke{Width: 6, MiterLimit: 4}
	top := func(coords ...float32) float64 {
		outline := Stroke(polyline(coords...).Segments(), stroke)
		lowest := math.Inf(1)
		for _, at := range outline.points {
			lowest = min(lowest, at.y)
		}
		return lowest
	}

	// At 60 degrees the tip is w/2 over sin(30°), twice 3, above the corner.
	sixty := float32(10 * math.Sqrt(3))
	if got, want := top(5, 40, 15, 40-sixty, 25, 40), float64(40-sixty)-6; math.Abs(got-want) > 1e-3 {
		t.Errorf("the 60 degree corner reaches %.4f, want %.4f", got, want)
	}
	// At 20 degrees the limit cuts it off, next to the corner itself.
	if got := top(33.1, 49.6, 38, 22, 42.9, 49.6); got < 21 || got > 22 {
		t.Errorf("the 20 degree corner reaches %.4f, want a bevel just above 22", got)
	}
}

func TestRoundJoinsMatchTheDistanceFromTheLine(t *testing.T) {
	path := polyline(70, 86, 82, 56, 96, 86, 110, 56, 122, 86)
	stroke := render.Stroke{Width: 6, Cap: render.LineCapRound, Join: render.LineJoinRound}
	want := oracle(nearPolyline(3, point{70, 86}, point{82, 56}, point{96, 86}, point{110, 56}, point{122, 86}))

	mask := stroked(path, stroke)

	// An inner corner is covered too much where two pieces share a pixel.
	compareOver(t, mask, want, oracleSlack+arcSlack, 4)
	within(t, "area", area(mask), sum(want), 0.005)
}

func TestAClosedSquareHasAMiterAtEveryCorner(t *testing.T) {
	mask := stroked(polygon(10, 10, 30, 10, 30, 30, 10, 30), render.Stroke{Width: 2, MiterLimit: 4})

	exact(t, mask, image.Rect(9, 9, 31, 31), image.Rect(11, 11, 29, 29))
}

// A path that ends where it starts and then closes has no segment of no length
// and no sixth corner.
func TestAClosingPointOnTheStartIsDropped(t *testing.T) {
	mask := stroked(polygon(10, 10, 30, 10, 30, 30, 10, 30, 10, 10), render.Stroke{Width: 2, MiterLimit: 4})

	exact(t, mask, image.Rect(9, 9, 31, 31), image.Rect(11, 11, 29, 29))
}

// segmentBodies is the union of the rectangles of the segments, which every
// join and cap covers.
func segmentBodies(reach float64, points ...point) func(point) bool {
	return func(spot point) bool {
		for i := 1; i < len(points); i++ {
			start, end := points[i-1], points[i]
			dx, dy := end.x-start.x, end.y-start.y
			length := math.Hypot(dx, dy)
			along := ((spot.x-start.x)*dx + (spot.y-start.y)*dy) / length
			aside := ((spot.y-start.y)*dx - (spot.x-start.x)*dy) / length
			if along >= 0 && along <= length && math.Abs(aside) <= reach {
				return true
			}
		}
		return false
	}
}

func fullyCovered(t *testing.T, mask *image.Alpha, want []float64) {
	t.Helper()
	full := 0
	for i, value := range want {
		if value < 255 {
			continue
		}
		full++
		if got := mask.AlphaAt(i%side, i/side).A; got < 254 {
			t.Fatalf("pixel %d,%d is %d inside the stroke: a seam or a hole", i%side, i/side, got)
		}
	}
	if full == 0 {
		t.Fatal("the oracle covers no pixel fully")
	}
}

func TestNoSeamOrHoleWherePiecesMeet(t *testing.T) {
	t.Run("an inner corner", func(t *testing.T) {
		mask := stroked(polyline(10, 30, 20, 10, 30, 30), render.Stroke{Width: 6, MiterLimit: 4})
		fullyCovered(t, mask, oracle(segmentBodies(3, point{10, 30}, point{20, 10}, point{30, 30})))
	})
	t.Run("64 collinear segments of half a pixel", func(t *testing.T) {
		coords := []float32{10, 10}
		for i := 1; i <= 64; i++ {
			coords = append(coords, 10+float32(i)/2, 10)
		}
		mask := stroked(polyline(coords...), render.Stroke{Width: 4})
		exact(t, mask, image.Rect(10, 8, 42, 12), image.Rectangle{})
	})
	t.Run("a figure of eight that crosses itself", func(t *testing.T) {
		path := polygon(10, 10, 40, 40, 40, 10, 10, 40)
		want := oracle(nearPolyline(2, point{10, 10}, point{40, 40}, point{40, 10}, point{10, 40}, point{10, 10}))
		mask := stroked(path, render.Stroke{Width: 4, Join: render.LineJoinRound})
		fullyCovered(t, mask, want)
		over := 0
		for i, value := range want {
			if float64(mask.AlphaAt(i%side, i/side).A)-value > 8 {
				over++
			}
		}
		if over > 4 {
			t.Errorf("%d pixels are over the oracle by more than 8, want at most 4", over)
		}
		compareOver(t, mask, want, oracleSlack+arcSlack, 4)
	})
}

// compareOver is compare with up to over pixels allowed to be covered too
// much, as where two pieces of an outline each cover a part of one pixel.
func compareOver(t *testing.T, got *image.Alpha, want []float64, slack float64, over int) {
	t.Helper()
	much := 0
	for i, value := range want {
		found := float64(got.AlphaAt(i%side, i/side).A)
		if found > value+slack {
			much++
		}
		if found < value-slack {
			t.Errorf("pixel %d,%d is %.0f, under the oracle %.1f", i%side, i/side, found, value)
		}
	}
	if much > over {
		t.Errorf("%d pixels are over the oracle by more than %.0f, want at most %d", much, slack, over)
	}
}

func finitePoints(t *testing.T, outline Outline) {
	t.Helper()
	for _, at := range outline.points {
		if math.IsNaN(at.x+at.y) || math.IsInf(at.x+at.y, 0) {
			t.Fatalf("outline point %v", at)
		}
	}
}

func TestACusp(t *testing.T) {
	path := polyline(10, 10, 30, 10, 15, 10)
	t.Run("round is a half circle", func(t *testing.T) {
		outline := Stroke(path.Segments(), render.Stroke{Width: 4, Join: render.LineJoinRound})
		finitePoints(t, outline)
		want := oracle(func(spot point) bool {
			if spot.x < 30 {
				return spot.x >= 10 && math.Abs(spot.y-10) <= 2
			}
			return math.Hypot(spot.x-30, spot.y-10) <= 2
		})
		mask := drawn(outline)
		compare(t, mask, want, oracleSlack+arcSlack)
		within(t, "area", area(mask), 80+2*math.Pi, 0.005)
	})
	for name, join := range map[string]render.LineJoin{"miter": render.LineJoinMiter, "bevel": render.LineJoinBevel} {
		t.Run(name+" is a flat end", func(t *testing.T) {
			outline := Stroke(path.Segments(), render.Stroke{Width: 4, Join: join, MiterLimit: 1000})
			finitePoints(t, outline)
			exact(t, drawn(outline), image.Rect(10, 8, 30, 12), image.Rectangle{})
		})
	}
}

func TestANearlyStraightCornerHasNoSpike(t *testing.T) {
	outline := Stroke(polyline(10, 10, 20, 10, 30, 10.000001).Segments(), render.Stroke{Width: 4, MiterLimit: 4})

	finitePoints(t, outline)
	for _, at := range outline.points {
		if at.y < 7.999 || at.y > 12.001 {
			t.Errorf("outline point %v lies outside the stroke", at)
		}
	}
	mask := drawn(outline)
	expect(t, mask, 20, 9, 255)
	for y := range side {
		for x := range side {
			if (y < 8 || y >= 12) && mask.AlphaAt(x, y).A != 0 {
				t.Fatalf("pixel %d,%d is covered", x, y)
			}
		}
	}
}

func TestAThinRoundStrokeHasFiniteArcs(t *testing.T) {
	stroke := render.Stroke{Width: 0.01, Cap: render.LineCapRound, Join: render.LineJoinRound}

	outline := Stroke(polyline(10, 10, 30, 10, 30, 30).Segments(), stroke)

	finitePoints(t, outline)
	if n := len(outline.points); n < 8 || n > 64 {
		t.Errorf("%d points for two caps and a join of a thin line", n)
	}
}

func TestRejectedStrokes(t *testing.T) {
	line := polyline(10, 10, 30, 10)
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	for name, width := range map[string]float32{"zero": 0, "negative": -1, "not a number": nan, "infinite": inf} {
		t.Run("width "+name, func(t *testing.T) {
			if outline := Stroke(line.Segments(), render.Stroke{Width: width}); len(outline.points) != 0 {
				t.Errorf("%d points", len(outline.points))
			}
		})
	}
	t.Run("a contour that is not finite is dropped alone", func(t *testing.T) {
		var path render.Path
		path.MoveTo(10, 40)
		path.LineTo(nan, 40)
		path.MoveTo(10, 10)
		path.LineTo(30, 10)
		path.MoveTo(10, 60)
		path.CubicTo(20, 60, inf, 60, 30, 60)
		exact(t, stroked(&path, render.Stroke{Width: 4}), image.Rect(10, 8, 30, 12), image.Rectangle{})
	})
	for name, lineCap := range map[string]render.LineCap{"butt": render.LineCapButt, "round": render.LineCapRound, "square": render.LineCapSquare} {
		t.Run("a point alone draws nothing, "+name, func(t *testing.T) {
			var path render.Path
			path.MoveTo(10, 10)
			path.LineTo(10, 10)
			path.MoveTo(20, 20)
			path.LineTo(20.00001, 20)
			path.Close()
			path.MoveTo(30, 30)
			if outline := Stroke(path.Segments(), render.Stroke{Width: 4, Cap: lineCap}); len(outline.points) != 0 {
				t.Errorf("%d points", len(outline.points))
			}
		})
	}
}

func TestPastThePointBudgetACallDrawsNothing(t *testing.T) {
	var long render.Path
	long.MoveTo(0, 0)
	for i := range MaxPoints {
		long.LineTo(float32(i%2)*50+10, float32(i%3)*20+10)
	}
	// Far off its chord, so that it is halved to the last depth on every
	// processor. A curve this far out along its chord is not: how far it is
	// halved hangs on the last bit of a product, which arm64 fuses into the sum
	// that follows and amd64 does not.
	var wild render.Path
	wild.MoveTo(0, 0)
	for range 8 {
		wild.CubicTo(3e38, 3e38, -3e38, 3e38, 10, 10)
	}
	// Few segments whose outline is long: every join is a full arc.
	var arcs render.Path
	arcs.MoveTo(0, 0)
	for i := range 5000 {
		arcs.LineTo(float32(1-i%2)*40, float32(i%2))
	}
	round := render.Stroke{Width: 2000, Join: render.LineJoinRound}
	tests := map[string]func() Outline{
		"too many segments, stroked": func() Outline { return Stroke(long.Segments(), render.Stroke{Width: 1}) },
		"too many segments, filled":  func() Outline { return Fill(long.Segments()) },
		"cubics, stroked":            func() Outline { return Stroke(wild.Segments(), render.Stroke{Width: 1}) },
		"cubics, filled":             func() Outline { return Fill(wild.Segments()) },
		"the outline alone":          func() Outline { return Stroke(arcs.Segments(), round) },
	}
	for name, call := range tests {
		t.Run(name, func(t *testing.T) {
			if outline := call(); len(outline.points) != 0 {
				t.Errorf("%d points", len(outline.points))
			}
		})
	}
	// What is under the budget still draws.
	if outline := Fill(polygon(0, 0, 10, 0, 10, 10).Segments()); len(outline.points) == 0 {
		t.Error("a triangle draws nothing")
	}
}
