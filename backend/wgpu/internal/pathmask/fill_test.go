package pathmask

import (
	"image"
	"math"
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
)

func addContour(path *render.Path, coords ...float32) {
	path.MoveTo(coords[0], coords[1])
	for i := 2; i < len(coords); i += 2 {
		path.LineTo(coords[i], coords[i+1])
	}
}

// The shapes of the scene fill-path.
func TestFillIsNonZero(t *testing.T) {
	t.Run("squares one way and the other", func(t *testing.T) {
		var squares render.Path
		for _, contour := range [][]float32{
			{66, 4, 100, 4, 100, 36, 66, 36},
			{84, 18, 116, 18, 116, 48, 84, 48},
			{71, 9, 71, 21, 80, 21, 80, 9},
		} {
			addContour(&squares, contour...)
			squares.Close()
		}
		mask := drawn(Fill(squares.Segments()))
		expect(t, mask, 75, 15, 0)   // inside the square the other way round
		expect(t, mask, 90, 25, 255) // the overlap
		expect(t, mask, 68, 6, 255)
		expect(t, mask, 110, 40, 255)
		expect(t, mask, 110, 10, 0)
	})
	t.Run("the middle of a star", func(t *testing.T) {
		star := polygon(96, 50, 108.9, 89.8, 75.1, 65.2, 116.9, 65.2, 83.1, 89.8)
		expect(t, drawn(Fill(star.Segments())), 96, 72, 255)
	})
	t.Run("an open subpath that runs the same way makes no hole", func(t *testing.T) {
		var curved render.Path
		curved.MoveTo(4.5, 4)
		curved.LineTo(50, 8.25)
		curved.CubicTo(60, 30, 30, 62, 8, 48)
		curved.Close()
		addContour(&curved, 16, 16, 34, 18, 20, 36)
		mask := drawn(Fill(curved.Segments()))
		expect(t, mask, 22, 22, 255)
		expect(t, mask, 40, 20, 255)
		expect(t, mask, 55, 55, 0)
	})
}

func TestFillOfAWholeSquareIsExact(t *testing.T) {
	// Left open: a fill closes every contour.
	mask := drawn(Fill(polyline(10, 10, 30, 10, 30, 30, 10, 30).Segments()))

	exact(t, mask, image.Rect(10, 10, 30, 30), image.Rectangle{})
}

func TestFillOfACircleOfCubicsHasItsArea(t *testing.T) {
	const r, centre = 20, 40
	const k = r * 0.5522847498
	var circle render.Path
	circle.MoveTo(centre+r, centre)
	circle.CubicTo(centre+r, centre+k, centre+k, centre+r, centre, centre+r)
	circle.CubicTo(centre-k, centre+r, centre-r, centre+k, centre-r, centre)
	circle.CubicTo(centre-r, centre-k, centre-k, centre-r, centre, centre-r)
	circle.CubicTo(centre+k, centre-r, centre+r, centre-k, centre+r, centre)
	circle.Close()

	mask := drawn(Fill(circle.Segments()))

	within(t, "area", area(mask), math.Pi*r*r, 0.002)
}

// A cubic whose control points lie on the line of its ends and past them is
// not that line from end to end: it runs out and back.
func TestAFlatCubicThatOvershootsKeepsItsReach(t *testing.T) {
	var path render.Path
	path.MoveTo(40, 10)
	path.CubicTo(100, 10, -20, 10, 40, 10)

	outline := Stroke(path.Segments(), render.Stroke{Width: 4})

	left, right := math.Inf(1), math.Inf(-1)
	for _, at := range outline.points {
		left, right = min(left, at.x), max(right, at.x)
	}
	// The curve reaches 40 ± 60·√3/6.
	want := 60 * math.Sqrt(3) / 6
	if math.Abs(left-(40-want)) > 0.1 || math.Abs(right-(40+want)) > 0.1 {
		t.Errorf("the stroke runs from %.2f to %.2f, want %.2f to %.2f", left, right, 40-want, 40+want)
	}
}

func TestContoursAfterCloseAndWithoutAMove(t *testing.T) {
	var path render.Path
	path.Close() // nothing to close
	path.LineTo(1, 2)
	path.LineTo(3, 4)
	path.Close()
	path.LineTo(5, 6) // from the start of the closed contour
	path.MoveTo(7, 8)
	path.Close()
	path.CubicTo(1, 1, 2, 2, 3, 3)

	got := AppendFinite(nil, path.Segments())

	move := func(x, y float32) render.Segment {
		return render.Segment{Verb: render.VerbMove, Coords: [6]float32{x, y}}
	}
	line := func(x, y float32) render.Segment {
		return render.Segment{Verb: render.VerbLine, Coords: [6]float32{x, y}}
	}
	closing := render.Segment{Verb: render.VerbClose}
	want := []render.Segment{
		move(1, 2), line(1, 2), line(3, 4), closing,
		move(1, 2), line(5, 6),
		move(7, 8), closing,
		move(7, 8), {Verb: render.VerbCubic, Coords: [6]float32{1, 1, 2, 2, 3, 3}},
	}
	if !slices.Equal(got, want) {
		t.Errorf("segments\n%v\nwant\n%v", got, want)
	}
}

func TestPixelsAreThoseTheOutlineTouches(t *testing.T) {
	outline := Fill(polygon(10.5, 11, 20.25, 11, 20.25, 30.75).Segments())

	if got, want := outline.Pixels(surface), image.Rect(10, 11, 21, 31); got != want {
		t.Errorf("pixels %v, want %v", got, want)
	}
	if got, want := outline.Pixels(image.Rect(0, 0, 15, 15)), image.Rect(10, 11, 15, 15); got != want {
		t.Errorf("clipped pixels %v, want %v", got, want)
	}
	if got := outline.Pixels(image.Rect(40, 40, 50, 50)); !got.Empty() {
		t.Errorf("pixels outside the clip %v", got)
	}
}

// A window cuts the outline: the edges are clipped to it before they reach the
// rasteriser, which must not change a pixel.
func TestAWindowHoldsWhatTheWholeMaskHoldsThere(t *testing.T) {
	tests := []struct {
		name   string
		size   int
		window image.Rectangle
	}{
		{"a window inside", 400, image.Rect(113, 97, 242, 219)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := float32(test.size)
			var path render.Path
			addContour(&path, s*0.02, s*0.4, s*0.97, s*0.03, s*0.7, s*0.98, s*0.31, s*0.05, s*0.98, s*0.8)
			path.CubicTo(s*0.5, s*1.0, s*0.0, s*0.7, s*0.02, s*0.4)
			path.Close()
			for name, outline := range map[string]Outline{
				"fill":   Fill(path.Segments()),
				"stroke": Stroke(path.Segments(), render.Stroke{Width: s / 20, MiterLimit: 4}),
			} {
				var rasterizer Rasterizer
				whole := rasterizer.Mask(outline, image.Rect(0, 0, test.size, test.size))
				part := rasterizer.Mask(outline, test.window)
				differ, worst := 0, 0
				for y := range test.window.Dy() {
					for x := range test.window.Dx() {
						want := int(whole.AlphaAt(test.window.Min.X+x, test.window.Min.Y+y).A)
						gap := int(part.AlphaAt(x, y).A) - want
						worst = max(worst, gap, -gap)
						if gap != 0 {
							differ++
						}
					}
				}
				if worst > 1 {
					t.Errorf("%s: %d pixels differ, worst %d, want at most 1", name, differ, worst)
				}
				if area(part) == 0 {
					t.Errorf("%s: the window is empty", name)
				}
			}
		})
	}
}

// workBound is the most rows of pixels a rasteriser may walk for an outline in
// a window height rows tall: an edge clipped to it walks each row once, and
// one more for each of its three pieces.
func workBound(outline Outline, height int) int { return len(outline.points) * (height + 3) }

// The rasteriser walks every row and column between the ends of an edge, in or
// out of its bounds, so far coordinates would hang it.
func TestFarCoordinatesCostNoMoreThanTheWindow(t *testing.T) {
	for _, far := range []float32{1e9, 3e38} {
		outline := Fill(polygon(-far, -far, far, -far, far, far, -far, far).Segments())
		var rasterizer Rasterizer
		mask := rasterizer.Mask(outline, surface)

		exact(t, mask, surface, image.Rectangle{})
		if bound := workBound(outline, side); rasterizer.rows > bound || rasterizer.rows == 0 {
			t.Errorf("%g: walked %d rows, want some and at most %d", far, rasterizer.rows, bound)
		}
	}
}

// trapezoidArea is the exact coverage of one pixel by the shape between two
// straight sides that run from the height top to bottom, from 0 to 1.
func trapezoidArea(x, y int, top, bottom float64, left, right func(float64) float64) float64 {
	const lines = 64
	covered := 0.0
	for line := range lines {
		height := float64(y) + (float64(line)+0.5)/lines
		if height < top || height > bottom {
			continue
		}
		covered += max(min(right(height), float64(x+1))-max(left(height), float64(x)), 0)
	}
	return covered / lines
}

// The fixed point of x/image/vector, which it takes up to 512 pixels a side,
// cuts the step of an edge in x short on every row and adds up what it lost:
// after 200 rows an edge lay 0.4 pixel from where it is.
func TestLongSlopedEdgesStayWhereTheyAre(t *testing.T) {
	for _, rows := range []int{24, 96, 500} {
		worst := 0.0
		for step := range 12 {
			slope := 0.02 + float64(step)*0.079
			top, bottom := 0.2, float64(rows)-0.2
			left := func(height float64) float64 { return 3.3 + slope*(height-top) }
			right := func(height float64) float64 { return left(height) + 7*(height-top)/(bottom-top) }
			outline := Outline{points: []point{{left(top), top}, {right(bottom), bottom}, {left(bottom), bottom}}, ends: []int{3}}
			width := int(right(bottom)) + 2

			var rasterizer Rasterizer
			mask := rasterizer.Mask(outline, image.Rect(0, 0, width, rows))

			for y := range rows {
				for x := range width {
					want := 255 * trapezoidArea(x, y, top, bottom, left, right)
					worst = max(worst, math.Abs(float64(mask.AlphaAt(x, y).A)-want))
				}
			}
		}
		if worst > oracleSlack {
			t.Errorf("%d rows: a pixel is %.0f from its area, want at most %.0f", rows, worst, oracleSlack)
		}
	}
}

// Along edges hundreds of rows long two masks add up float32 differently, so
// here the cut one is held to the exact area: a window that the sides cross at
// its top, bottom, left and right.
func TestALongEdgeCutByAWindowStaysWhereItIs(t *testing.T) {
	const top, bottom = 0.2, 899.8
	left := func(height float64) float64 { return 3.3 + 0.71*(height-top) }
	right := func(height float64) float64 { return left(height) + 190*(height-top)/(bottom-top) }
	outline := Outline{points: []point{{left(top), top}, {right(bottom), bottom}, {left(bottom), bottom}}, ends: []int{3}}
	for name, window := range map[string]image.Rectangle{
		"a large window":       image.Rect(150, 120, 750, 700),
		"a window of one side": image.Rect(300, 400, 340, 480),
	} {
		t.Run(name, func(t *testing.T) {
			var rasterizer Rasterizer

			mask := rasterizer.Mask(outline, window)

			worst := 0.0
			for y := range window.Dy() {
				for x := range window.Dx() {
					want := 255 * trapezoidArea(window.Min.X+x, window.Min.Y+y, top, bottom, left, right)
					worst = max(worst, math.Abs(float64(mask.AlphaAt(x, y).A)-want))
				}
			}
			if worst > oracleSlack {
				t.Errorf("a pixel is %.1f from its area, want at most %.0f", worst, oracleSlack)
			}
			if area(mask) == 0 {
				t.Error("the window is empty")
			}
		})
	}
}
