package pathmask

import (
	"image"
	"image/draw"
	"math"

	"golang.org/x/image/vector"
)

// Pixels is the whole pixels the outline touches that lie in clip.
func (outline Outline) Pixels(clip image.Rectangle) image.Rectangle {
	if len(outline.points) == 0 {
		return image.Rectangle{}
	}
	low, high := outline.points[0], outline.points[0]
	for _, at := range outline.points {
		low.x, low.y = min(low.x, at.x), min(low.y, at.y)
		high.x, high.y = max(high.x, at.x), max(high.y, at.y)
	}
	return PixelsOf(low.x, low.y, high.x, high.y, clip)
}

// PixelsOf is the whole pixels around the bounds from x0, y0 to x1, y1 that
// lie in clip. No number becomes an int before it is cut to the clip, so no
// size of bounds overflows; bounds that are not numbers hold no pixel.
func PixelsOf(x0, y0, x1, y1 float64, clip image.Rectangle) image.Rectangle {
	x0, y0 = max(math.Floor(x0), float64(clip.Min.X)), max(math.Floor(y0), float64(clip.Min.Y))
	x1, y1 = min(math.Ceil(x1), float64(clip.Max.X)), min(math.Ceil(y1), float64(clip.Max.Y))
	if !(x1 > x0 && y1 > y0) {
		return image.Rectangle{}
	}
	return image.Rect(int(x0), int(y0), int(x1), int(y1))
}

const (
	// floatingSide is a side past which x/image/vector rasterises in floating
	// point. Below it, it takes a fixed point that cuts the step of an edge in x
	// short on every row and adds up what it lost, up to a pixel over 500 rows
	// (TestLongSlopedEdgesStayWhereTheyAre, which fails should the library move
	// its threshold). So the rasteriser is always made longer than this.
	floatingSide = 513
	// keptTexels is the largest rasteriser whose buffer is kept for the next
	// mask.
	keptTexels = 1 << 20
)

// Rasterizer makes the masks of outlines and reuses its buffer. The zero value
// is ready; it is used by one goroutine at a time.
type Rasterizer struct {
	kept vector.Rasterizer
	// rows counts the rows of pixels the edges given to the rasteriser span,
	// which is what it walks. The tests hold the work to the window with it.
	rows int
}

// Mask is the coverage of the outline in the pixels of window, one byte a pixel,
// by the non-zero rule (the file comment of stroke.go says where an edge pixel
// wound twice differs). The result starts at 0, 0, and its rows are as long as
// the window is wide.
func (rasterizer *Rasterizer) Mask(outline Outline, window image.Rectangle) *image.Alpha {
	width, height := max(window.Dx(), 0), max(window.Dy(), 0)
	mask := image.NewAlpha(image.Rect(0, 0, width, height))
	if width == 0 || height == 0 {
		return mask
	}
	// The longer side is the one made longer: the buffer then grows with the
	// shorter one.
	across, down := width, height
	if across >= down {
		across = max(across, floatingSide)
	} else {
		down = max(down, floatingSide)
	}
	raster := &rasterizer.kept
	if across*down > keptTexels {
		raster = &vector.Rasterizer{}
	}
	raster.Reset(across, down)
	// After Reset, which sets it back to Over.
	raster.DrawOp = draw.Src
	origin := point{float64(window.Min.X), float64(window.Min.Y)}
	size := point{float64(width), float64(height)}
	first := 0
	for _, end := range outline.ends {
		polygon := outline.points[first:end]
		// The rasteriser closes nothing by itself: the last edge goes back to
		// the first point.
		for i, from := range polygon {
			to := polygon[(i+1)%len(polygon)]
			rasterizer.edge(raster, from.minus(origin), to.minus(origin), size)
		}
		first = end
	}
	raster.Draw(mask, mask.Rect, image.Opaque, image.Point{})
	return mask
}

// edge gives the rasteriser one edge of a polygon, cut to the window. The
// rasteriser walks every row and column an edge spans, outside its bounds too,
// so far ends would cost without bound and overflow its fixed point. What lies
// above or below covers no row of the window and is dropped. What lies left or
// right still winds the pixels of its rows, so it is moved onto that side of
// the window, where it winds them alike.
func (rasterizer *Rasterizer) edge(raster *vector.Rasterizer, from, to, size point) {
	if max(from.y, to.y) <= 0 || min(from.y, to.y) >= size.y {
		return
	}
	// cutY is the point of the edge at the height it is cut to, which the
	// result has exactly.
	cutY := func(end point) point {
		y := min(max(end.y, 0), size.y)
		if y == end.y {
			return end
		}
		return point{from.x + (y-from.y)*(to.x-from.x)/(to.y-from.y), y}
	}
	start, end := cutY(from), cutY(to)
	cuts := [2]float64{0, size.x}
	if start.x > end.x {
		cuts = [2]float64{size.x, 0}
	}
	pen := start
	for _, x := range cuts {
		if (start.x < x) == (end.x < x) {
			continue
		}
		y := start.y + (x-start.x)*(end.y-start.y)/(end.x-start.x)
		cut := point{x, min(max(y, min(start.y, end.y)), max(start.y, end.y))}
		rasterizer.line(raster, pen, cut, size.x)
		pen = cut
	}
	rasterizer.line(raster, pen, end, size.x)
}

func (rasterizer *Rasterizer) line(raster *vector.Rasterizer, from, to point, width float64) {
	rasterizer.rows += int(math.Ceil(max(from.y, to.y)) - math.Floor(min(from.y, to.y)))
	raster.MoveTo(float32(min(max(from.x, 0), width)), float32(from.y))
	raster.LineTo(float32(min(max(to.x, 0), width)), float32(to.y))
}
