package glyphmask

import (
	"encoding/binary"
	"image"
	"math"
	"testing"

	"golang.org/x/image/math/fixed"

	"github.com/gascoigne-ai/uitoolkit/internal/text"
)

// encoded is an outline as the fuzz target reads one: for each segment a byte
// of its operation and six float32.
func encoded(outline []text.OutlineSegment) []byte {
	var data []byte
	for _, segment := range outline {
		data = append(data, byte(segment.Op))
		for _, at := range segment.Args {
			data = binary.LittleEndian.AppendUint32(data, math.Float32bits(at[0]))
			data = binary.LittleEndian.AppendUint32(data, math.Float32bits(at[1]))
		}
	}
	return data
}

func decoded(data []byte) []text.OutlineSegment {
	const length = 1 + 6*4
	var outline []text.OutlineSegment
	for ; len(data) >= length; data = data[length:] {
		segment := text.OutlineSegment{Op: text.OutlineOp(data[0] % 5)}
		for i := range 6 {
			segment.Args[i/2][i%2] = math.Float32frombits(binary.LittleEndian.Uint32(data[1+4*i:]))
		}
		outline = append(outline, segment)
	}
	return outline
}

// FuzzGlyphMask gives the rasteriser any outline, pen and size, which stand for
// what a hostile font may give: it refuses them or makes a mask of that size,
// and walks no more rows than the mask has for each segment.
func FuzzGlyphMask(f *testing.F) {
	triangle := polygon(point{1, 1}, point{9, 2}, point{3, 8})
	f.Add(encoded(triangle), int32(0), int32(0), int16(10), int16(10))
	curves := []text.OutlineSegment{
		{Op: text.OutlineMove, Args: [3][2]float32{{1, 1}}},
		{Op: text.OutlineQuad, Args: [3][2]float32{{500, 1}, {1, 500}}},
		{Op: text.OutlineCube, Args: [3][2]float32{{500, 500}, {2, 3}, {1, 1}}},
	}
	f.Add(encoded(curves), int32(32), int32(63), int16(MaxSide), int16(MaxSide))
	f.Add(encoded(polygon(point{-1.0 / 64, 1e30}, point{math.NaN(), 1}, point{3, 8})), int32(1<<30), int32(-5), int16(4), int16(4))
	f.Add(encoded(triangle[1:]), int32(0), int32(0), int16(1), int16(-1))
	f.Fuzz(func(t *testing.T, data []byte, penX, penY int32, width, height int16) {
		outline := decoded(data)
		size := image.Pt(int(width), int(height))
		var rasterizer Rasterizer

		mask, ok := rasterizer.Mask(outline, fixed.Point26_6{X: fixed.Int26_6(penX), Y: fixed.Int26_6(penY)}, size)

		if ok != (mask != nil) {
			t.Fatalf("mask %v, %t", mask != nil, ok)
		}
		if !ok {
			if rasterizer.rows != 0 {
				t.Fatalf("%d rows walked for a refused outline", rasterizer.rows)
			}
			return
		}
		if mask.Rect != (image.Rectangle{Max: size}) || len(mask.Pix) != size.X*size.Y {
			t.Fatalf("a mask of %v for %v", mask.Rect, size)
		}
		if limit := len(outline) * (size.Y + 2); rasterizer.rows > limit {
			t.Fatalf("%d rows walked for %d segments in %v, over %d", rasterizer.rows, len(outline), size, limit)
		}
	})
}
