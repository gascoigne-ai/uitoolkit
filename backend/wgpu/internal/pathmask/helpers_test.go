package pathmask

import (
	"image"
	"math"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
)

const side = 128

var surface = image.Rect(0, 0, side, side)

func polyline(coords ...float32) *render.Path {
	var path render.Path
	path.MoveTo(coords[0], coords[1])
	for i := 2; i < len(coords); i += 2 {
		path.LineTo(coords[i], coords[i+1])
	}
	return &path
}

func polygon(coords ...float32) *render.Path {
	path := polyline(coords...)
	path.Close()
	return path
}

// drawn is the mask of an outline on the whole surface.
func drawn(outline Outline) *image.Alpha {
	var rasterizer Rasterizer
	return rasterizer.Mask(outline, surface)
}

func stroked(path *render.Path, stroke render.Stroke) *image.Alpha {
	return drawn(Stroke(path.Segments(), stroke))
}

// supersamples is how many samples a side the oracle takes of a pixel.
const supersamples = 16

// oracle is the coverage of each pixel of the surface, from 0 to 255, by
// sampling a description of the exact geometry.
func oracle(inside func(spot point) bool) []float64 {
	covered := make([]float64, side*side)
	for y := range side {
		for x := range side {
			count := 0
			for sy := range supersamples {
				for sx := range supersamples {
					spot := point{
						float64(x) + (float64(sx)+0.5)/supersamples,
						float64(y) + (float64(sy)+0.5)/supersamples,
					}
					if inside(spot) {
						count++
					}
				}
			}
			covered[y*side+x] = float64(count) * 255 / (supersamples * supersamples)
		}
	}
	return covered
}

// toSegment is the distance of spot from the segment from start to end.
func toSegment(spot, start, end point) float64 {
	dx, dy := end.x-start.x, end.y-start.y
	t := 0.0
	if length := dx*dx + dy*dy; length > 0 {
		t = min(max(((spot.x-start.x)*dx+(spot.y-start.y)*dy)/length, 0), 1)
	}
	return math.Hypot(spot.x-start.x-t*dx, spot.y-start.y-t*dy)
}

// nearPolyline is what a stroke with round caps and round joins covers.
func nearPolyline(reach float64, points ...point) func(point) bool {
	return func(spot point) bool {
		for i := 1; i < len(points); i++ {
			if toSegment(spot, points[i-1], points[i]) <= reach {
				return true
			}
		}
		return false
	}
}

// oracleSlack is what sampling and 8 bits cannot tell, and arcSlack what the
// chords of an arc may leave out of an edge pixel: a sixteenth of a pixel.
const (
	oracleSlack = 6.0
	arcSlack    = 255.0 / 16
)

func compare(t *testing.T, got *image.Alpha, want []float64, slack float64) {
	t.Helper()
	failures := 0
	for y := range side {
		for x := range side {
			value := float64(got.AlphaAt(x, y).A)
			if math.Abs(value-want[y*side+x]) > slack {
				if failures++; failures <= 5 {
					t.Errorf("pixel %d,%d is %.0f, the oracle %.1f", x, y, value, want[y*side+x])
				}
			}
		}
	}
	if failures > 5 {
		t.Errorf("%d pixels in all", failures)
	}
}

func area(mask *image.Alpha) float64 {
	sum := 0
	for _, value := range mask.Pix {
		sum += int(value)
	}
	return float64(sum) / 255
}

func sum(covered []float64) float64 {
	total := 0.0
	for _, value := range covered {
		total += value
	}
	return total / 255
}

func within(t *testing.T, name string, got, want, fraction float64) {
	t.Helper()
	if math.Abs(got-want) > want*fraction {
		t.Errorf("%s %.2f, want %.2f within %.1f%%", name, got, want, fraction*100)
	}
}

// exact asserts that the mask is 255 in filled less hole and 0 elsewhere.
func exact(t *testing.T, got *image.Alpha, filled, hole image.Rectangle) {
	t.Helper()
	for y := range side {
		for x := range side {
			want := uint8(0)
			at := image.Pt(x, y)
			if at.In(filled) && !at.In(hole) {
				want = 255
			}
			if value := got.AlphaAt(x, y).A; value != want {
				t.Fatalf("pixel %d,%d is %d, want %d", x, y, value, want)
			}
		}
	}
}

func expect(t *testing.T, mask *image.Alpha, x, y int, want uint8) {
	t.Helper()
	if got := mask.AlphaAt(x, y).A; got != want {
		t.Errorf("pixel %d,%d is %d, want %d", x, y, got, want)
	}
}
