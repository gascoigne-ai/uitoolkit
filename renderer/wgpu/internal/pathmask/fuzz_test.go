package pathmask

import (
	"encoding/binary"
	"image"
	"math"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// segmentBytes is one segment of a fuzzed path: its verb and six float32.
const segmentBytes = 1 + 6*4

func fuzzedPath(data []byte) *render.Path {
	var path render.Path
	for ; len(data) >= segmentBytes; data = data[segmentBytes:] {
		var at [6]float32
		for i := range at {
			at[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[1+4*i:]))
		}
		switch render.Verb(data[0] % 4) {
		case render.VerbMove:
			path.MoveTo(at[0], at[1])
		case render.VerbLine:
			path.LineTo(at[0], at[1])
		case render.VerbCubic:
			path.CubicTo(at[0], at[1], at[2], at[3], at[4], at[5])
		case render.VerbClose:
			path.Close()
		}
	}
	return &path
}

func fuzzSeed(path *render.Path) []byte {
	var data []byte
	for _, segment := range path.Segments() {
		data = append(data, byte(segment.Verb))
		for _, value := range segment.Coords {
			data = binary.LittleEndian.AppendUint32(data, math.Float32bits(value))
		}
	}
	return data
}

// Any path and stroke, as an SVG may bring them, finish within the point budget
// and give a mask of their window, with work bounded by the window.
func FuzzStrokeAndMask(f *testing.F) {
	var curve render.Path
	curve.MoveTo(2, 2)
	curve.CubicTo(60, -10, -10, 60, 50, 50)
	curve.Close()
	curve.LineTo(10, 40)
	var far render.Path
	far.MoveTo(-3e38, 1e9)
	far.CubicTo(3e38, 3e38, float32(math.NaN()), 0, 5, 5)
	far.MoveTo(-1e30, -1e30)
	far.LineTo(1e30, 1e30)
	far.LineTo(1e30, -1e30)
	for _, path := range []*render.Path{&curve, &far, polyline(1, 1, 30, 1, 5, 1.000001, 5, 40)} {
		f.Add(fuzzSeed(path), float32(3), uint8(1), uint8(2), float32(4))
		f.Add(fuzzSeed(path), float32(1e30), uint8(0), uint8(0), float32(math.Inf(1)))
		f.Add(fuzzSeed(path), float32(1e-30), uint8(2), uint8(1), float32(-1))
	}
	window := image.Rect(-3, 5, 61, 53)
	f.Fuzz(func(t *testing.T, data []byte, width float32, lineCap, join uint8, limit float32) {
		path := fuzzedPath(data)
		stroke := render.Stroke{Width: width, Cap: render.LineCap(lineCap % 3), Join: render.LineJoin(join % 3), MiterLimit: limit}
		for _, outline := range []Outline{Fill(path.Segments()), Stroke(path.Segments(), stroke)} {
			if len(outline.points) > MaxPoints {
				t.Fatalf("%d points", len(outline.points))
			}
			if pixels := outline.Pixels(window); !pixels.In(window) {
				t.Fatalf("pixels %v outside %v", pixels, window)
			}
			var rasterizer Rasterizer
			mask := rasterizer.Mask(outline, window)
			if mask.Rect != image.Rect(0, 0, window.Dx(), window.Dy()) || len(mask.Pix) != window.Dx()*window.Dy() {
				t.Fatalf("a mask of %v and %d bytes", mask.Rect, len(mask.Pix))
			}
			if bound := workBound(outline, window.Dy()); rasterizer.rows > bound {
				t.Fatalf("walked %d rows, want at most %d", rasterizer.rows, bound)
			}
		}
	})
}
