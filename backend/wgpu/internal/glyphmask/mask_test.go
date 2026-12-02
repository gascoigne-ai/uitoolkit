package glyphmask

import (
	"cmp"
	"image"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/math/fixed"

	"github.com/gascoigne-ai/uitoolkit/internal/text"
)

// liberation is the font of the golden suite.
const liberation = "../../../../internal/rendertest/testdata/LiberationSans-Regular.ttf"

func testFonts(t testing.TB) map[string]*text.FontSource {
	t.Helper()
	suiteFont, err := os.ReadFile(liberation)
	if err != nil {
		t.Fatal(err)
	}
	fonts := map[string]*text.FontSource{}
	for name, data := range map[string][]byte{"Liberation Sans": suiteFont, "Go Regular": goregular.TTF, "Go Mono": gomono.TTF} {
		source, err := text.NewFontSource(data)
		if err != nil {
			t.Fatal(err)
		}
		fonts[name] = source
	}
	return fonts
}

type point struct{ x, y float64 }

// drift is how far, in steps of 255, the fixed point of x/image/vector may leave
// a pixel from its area after rows rows: it cuts the step of a sloped edge short
// on every row, 11 steps over 24 rows and 44 over 96.
func drift(rows int) float64 { return math.Ceil(float64(rows) * 11 / 24) }

func polygon(corners ...point) []text.OutlineSegment {
	var outline []text.OutlineSegment
	for i, corner := range append(corners, corners[0]) {
		op := text.OutlineLine
		if i == 0 {
			op = text.OutlineMove
		}
		outline = append(outline, text.OutlineSegment{Op: op, Args: [3][2]float32{{float32(corner.x), float32(corner.y)}}})
	}
	return outline
}

// clipped is the part of a polygon on the side of a line where keep is not
// negative.
func clipped(corners []point, keep func(point) float64) []point {
	var result []point
	for i, from := range corners {
		to := corners[(i+1)%len(corners)]
		before, after := keep(from), keep(to)
		if before >= 0 {
			result = append(result, from)
		}
		if (before >= 0) != (after >= 0) {
			at := before / (before - after)
			result = append(result, point{from.x + (to.x-from.x)*at, from.y + (to.y-from.y)*at})
		}
	}
	return result
}

func shoelace(corners []point) float64 {
	sum := 0.0
	for i, from := range corners {
		to := corners[(i+1)%len(corners)]
		sum += from.x*to.y - to.x*from.y
	}
	return sum / 2
}

// areaInPixel is how much of the pixel at x, y a convex polygon covers.
func areaInPixel(corners []point, x, y int) float64 {
	corners = clipped(corners, func(at point) float64 { return at.x - float64(x) })
	corners = clipped(corners, func(at point) float64 { return float64(x+1) - at.x })
	corners = clipped(corners, func(at point) float64 { return at.y - float64(y) })
	corners = clipped(corners, func(at point) float64 { return float64(y+1) - at.y })
	return math.Abs(shoelace(corners))
}

func TestPolygonsAreCoveredByTheirAreaAtEveryBin(t *testing.T) {
	shapes := map[string][]point{
		"square":   {{1, 1}, {13, 1}, {13, 13}, {1, 13}},
		"triangle": {{1, 1}, {17.5, 9.25}, {4.25, 22}},
	}
	size := image.Pt(24, 24)
	for name, corners := range shapes {
		t.Run(name, func(t *testing.T) {
			for bin := range 8 {
				pen := fixed.Point26_6{X: fixed.Int26_6(bin * 8), Y: 24}
				var rasterizer Rasterizer

				mask, ok := rasterizer.Mask(polygon(corners...), pen, size)

				if !ok || mask.Rect != image.Rect(0, 0, size.X, size.Y) {
					t.Fatalf("bin %d: mask %v, %t", bin, mask, ok)
				}
				moved := slices.Clone(corners)
				for i := range moved {
					moved[i] = point{moved[i].x + float64(pen.X)/64, moved[i].y + float64(pen.Y)/64}
				}
				worst, wanted, got := 0.0, 0.0, uint8(0)
				var where image.Point
				for y := range size.Y {
					for x := range size.X {
						area := areaInPixel(moved, x, y) * 255
						if gap := math.Abs(float64(mask.AlphaAt(x, y).A) - area); gap > worst {
							worst, wanted, got, where = gap, area, mask.AlphaAt(x, y).A, image.Pt(x, y)
						}
					}
				}
				if limit := drift(size.Y) + 1; worst > limit {
					t.Errorf("bin %d: pixel %v is %d, its area is %.1f of 255; off by more than %v", bin, where, got, wanted, limit)
				}
			}
		})
	}
}

// edge is one straight piece of a flattened outline.
type edge struct{ from, to point }

// flattened is the outline moved by pen as straight edges, each curve cut into
// steps pieces, which is far finer than any rasteriser cuts a glyph, and each
// contour closed.
func flattened(outline []text.OutlineSegment, pen fixed.Point26_6) []edge {
	const steps = 64
	var edges []edge
	var first, last point
	add := func(to point) {
		edges = append(edges, edge{last, to})
		last = to
	}
	moved := func(at [2]float32) point {
		return point{float64(at[0]) + float64(pen.X)/64, float64(at[1]) + float64(pen.Y)/64}
	}
	between := func(from, to point, at float64) point {
		return point{from.x + (to.x-from.x)*at, from.y + (to.y-from.y)*at}
	}
	for _, segment := range outline {
		switch segment.Op {
		case text.OutlineMove:
			if last != first {
				add(first)
			}
			first = moved(segment.Args[0])
			last = first
		case text.OutlineLine:
			add(moved(segment.Args[0]))
		case text.OutlineQuad:
			from, control, to := last, moved(segment.Args[0]), moved(segment.Args[1])
			for i := 1; i <= steps; i++ {
				at := float64(i) / steps
				add(between(between(from, control, at), between(control, to, at), at))
			}
		case text.OutlineCube:
			from, one, two, to := last, moved(segment.Args[0]), moved(segment.Args[1]), moved(segment.Args[2])
			for i := 1; i <= steps; i++ {
				at := float64(i) / steps
				middle := between(one, two, at)
				add(between(between(between(from, one, at), middle, at), between(middle, between(two, to, at), at), at))
			}
		}
	}
	if last != first {
		add(first)
	}
	return edges
}

// covered is how much of each pixel of a mask the edges hold by the non-zero
// rule: the exact width held along 64 lines through each row of pixels. It
// shares nothing with x/image/vector.
func covered(edges []edge, size image.Point) []float64 {
	const lines = 64
	result := make([]float64, size.X*size.Y)
	type crossing struct {
		x    float64
		turn int
	}
	var crossings []crossing
	for line := range size.Y * lines {
		y := (float64(line) + 0.5) / lines
		crossings = crossings[:0]
		for _, one := range edges {
			if (one.from.y <= y) == (one.to.y <= y) {
				continue
			}
			turn := 1
			if one.to.y < one.from.y {
				turn = -1
			}
			x := one.from.x + (y-one.from.y)*(one.to.x-one.from.x)/(one.to.y-one.from.y)
			crossings = append(crossings, crossing{x, turn})
		}
		slices.SortFunc(crossings, func(one, other crossing) int { return cmp.Compare(one.x, other.x) })
		winding := 0
		for i, one := range crossings {
			winding += one.turn
			if winding == 0 || i+1 == len(crossings) {
				continue
			}
			for x := max(int(one.x), 0); x < size.X && float64(x) < crossings[i+1].x; x++ {
				held := min(crossings[i+1].x, float64(x+1)) - max(one.x, float64(x))
				result[line/lines*size.X+x] += max(held, 0) / lines
			}
		}
	}
	return result
}

// sample is one glyph of one font at one size and bin.
type sample struct {
	source *text.FontSource
	size   float64
	glyph  text.Glyph
}

// samplesOf is every glyph of the characters at every bin it was placed at:
// prefixes of several lengths move each character across the bins.
func samplesOf(source *text.FontSource, characters string, size float64) []sample {
	type placed struct {
		id  text.GlyphID
		pen fixed.Point26_6
	}
	seen := map[placed]bool{}
	var samples []sample
	for prefix := range 12 {
		for _, char := range characters {
			glyphs := source.AppendGlyphs(nil, strings.Repeat("l", prefix)+string(char), size)
			glyph := glyphs[len(glyphs)-1]
			if at := (placed{glyph.ID, glyph.Pen}); !seen[at] && !glyph.Mask.Empty() {
				seen[at] = true
				samples = append(samples, sample{source, size, glyph})
			}
		}
	}
	return samples
}

const corpus = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789.,:;!?@#$%&*()[]{}<>=+-_/\\|\"'`^~"

// The sizes use 8, 4, 2 and 1 bins.
var corpusSizes = []float64{12, 13, 16.5, 26, 41, 75}

// flatness is how far, in steps of 255, a pixel may be off its area because
// x/image/vector draws a curve as straight pieces: it keeps a curve as one
// piece while the curve strays from it by less than 0.145 px, and a strip of
// that width across a pixel is 37 of 255.
const flatness = 37

// A mask is held to a rasteriser written apart from the library. The limit is
// for the fixed point of the library and for how it flattens curves.
func TestMasksCoverWhatAnotherRasteriserCovers(t *testing.T) {
	var rasterizer Rasterizer
	for name, source := range testFonts(t) {
		worst, over, count := 0.0, 0, 0
		for _, size := range corpusSizes {
			for _, one := range samplesOf(source, corpus, size) {
				outline := source.AppendOutline(nil, one.glyph.ID, size)
				if len(outline) == 0 {
					continue
				}
				sides := one.glyph.Mask.Size()
				mask, ok := rasterizer.Mask(outline, one.glyph.Pen, sides)
				if !ok {
					t.Fatalf("%s %v: glyph %d refused", name, size, one.glyph.ID)
				}
				count++
				limit := drift(sides.Y) + 3 + flatness
				for i, area := range covered(flattened(outline, one.glyph.Pen), sides) {
					gap := math.Abs(float64(mask.Pix[i]) - area*255)
					worst = max(worst, gap)
					if gap > limit {
						if over++; over <= 3 {
							t.Errorf("%s %v: glyph %d, pen %v, pixel %d,%d is %d, its area %.1f of 255",
								name, size, one.glyph.ID, one.glyph.Pen, i%sides.X, i/sides.X, mask.Pix[i], area*255)
						}
					}
				}
			}
		}
		if count < 500 || over > 0 {
			t.Errorf("%s: %d masks, %d pixels off", name, count, over)
		}
		t.Logf("%s: %d masks, the worst pixel %.1f of 255 off", name, count, worst)
	}
}

// areaOff is the most, as a share of its area, that the coverage of a glyph at
// 75 px was measured to be off the area of its outline, rounded up: 0.662% on
// Metal's machine (arm64). It is what the straight pieces of the library and
// its fixed point leave (this limit and that of flatness are approved by the
// user, 2026-11-29).
const areaOff = 0.0067

// The whole of a mask adds up to the area of its outline: nothing is left out
// and nothing is filled that should not be. Small glyphs lose more to the
// straight pieces of their curves, so the glyphs here are those of 75 px.
func TestAMaskAddsUpToTheAreaOfItsOutline(t *testing.T) {
	var rasterizer Rasterizer
	for name, source := range testFonts(t) {
		worst := 0.0
		for _, one := range samplesOf(source, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789", 75) {
			outline := source.AppendOutline(nil, one.glyph.ID, 75)
			mask, ok := rasterizer.Mask(outline, one.glyph.Pen, one.glyph.Mask.Size())
			if !ok {
				t.Fatalf("%s: glyph %d refused", name, one.glyph.ID)
			}
			sum, area := 0.0, 0.0
			for _, value := range mask.Pix {
				sum += float64(value) / 255
			}
			for _, one := range covered(flattened(outline, one.glyph.Pen), mask.Rect.Size()) {
				area += one
			}
			off := math.Abs(sum-area) / area
			worst = max(worst, off)
			if off > areaOff {
				t.Errorf("%s: glyph %d adds up to %.1f px, its outline holds %.1f", name, one.glyph.ID, sum, area)
				break
			}
		}
		t.Logf("%s: the worst glyph is %.3f%% off", name, worst*100)
	}
}

func TestAnOutlineThatDoesNotFitItsMaskIsRefused(t *testing.T) {
	size := image.Pt(10, 8)
	inside := func(x, y float64) []text.OutlineSegment { return polygon(point{1, 1}, point{x, y}, point{1, 5}) }
	stray := func(x, y float32) []text.OutlineSegment {
		return append(polygon(point{1, 1}, point{5, 1}, point{1, 5}),
			text.OutlineSegment{Op: text.OutlineQuad, Args: [3][2]float32{{x, y}, {1, 1}}})
	}
	const sixtyFourth = 1.0 / 64
	notANumber := float32(math.NaN())
	tests := []struct {
		name    string
		outline []text.OutlineSegment
		pen     fixed.Point26_6
		size    image.Point
		fits    bool
	}{
		{"inside", inside(9, 7), fixed.Point26_6{}, size, true},
		{"on the far edges", inside(10, 8), fixed.Point26_6{}, size, true},
		// A box is cut to 1/64 px toward zero, so a point may lie that far
		// before the mask.
		{"a 64th before the left", inside(-sixtyFourth, 3), fixed.Point26_6{}, size, true},
		{"a 64th above the top", inside(3, -sixtyFourth), fixed.Point26_6{}, size, true},
		{"left", inside(-0.25, 3), fixed.Point26_6{}, size, false},
		{"above", inside(3, -0.25), fixed.Point26_6{}, size, false},
		{"right", inside(10.25, 3), fixed.Point26_6{}, size, false},
		{"below", inside(3, 8.25), fixed.Point26_6{}, size, false},
		{"moved out by the pen", inside(9, 7), fixed.Point26_6{X: 128}, size, false},
		{"a control point far off", stray(1e30, 1), fixed.Point26_6{}, size, false},
		{"a point that is not a number", stray(notANumber, 1), fixed.Point26_6{}, size, false},
		{"an infinite point", stray(1, float32(math.Inf(-1))), fixed.Point26_6{}, size, false},
		{"no width", inside(0, 3), fixed.Point26_6{}, image.Pt(0, 8), false},
		{"a negative height", inside(1, 1), fixed.Point26_6{}, image.Pt(10, -1), false},
		{"the longest side", inside(511, 7), fixed.Point26_6{}, image.Pt(MaxSide, 8), true},
		{"too wide", inside(9, 7), fixed.Point26_6{}, image.Pt(MaxSide+1, 8), false},
		{"too tall", inside(9, 7), fixed.Point26_6{}, image.Pt(10, MaxSide+1), false},
		{"an operation there is none of", []text.OutlineSegment{{Op: 9}}, fixed.Point26_6{}, size, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var rasterizer Rasterizer

			mask, ok := rasterizer.Mask(test.outline, test.pen, test.size)

			if ok != test.fits || ok != (mask != nil) {
				t.Errorf("mask %v, %t; want %t", mask != nil, ok, test.fits)
			}
			if !test.fits && rasterizer.rows != 0 {
				t.Errorf("%d rows walked for a refused outline", rasterizer.rows)
			}
		})
	}
}

// A glyph the renderer cannot put in a mask is drawn as a path, which is not as
// the reference draws it. No glyph of these fonts may go that way by mistake,
// as it would if the check were too strict about where a box is cut.
func TestEveryGlyphOfTheTestFontsFitsItsMask(t *testing.T) {
	var rasterizer Rasterizer
	for name, source := range testFonts(t) {
		refused, count := 0, 0
		var characters strings.Builder
		for char := rune(0x20); char <= 0xffff; char++ {
			if glyphs := source.AppendGlyphs(nil, string(char), 16); len(glyphs) == 1 && glyphs[0].ID != 0 {
				characters.WriteRune(char)
			}
		}
		// The sizes of the scene draw-text and of the scroll of code.
		for _, size := range []float64{12, 13, 16.25, 16.5, 19.5, 26} {
			for _, one := range samplesOf(source, characters.String(), size) {
				outline := source.AppendOutline(nil, one.glyph.ID, size)
				if len(outline) == 0 {
					continue
				}
				count++
				if _, ok := rasterizer.Mask(outline, one.glyph.Pen, one.glyph.Mask.Size()); !ok {
					if refused++; refused <= 3 {
						t.Errorf("%s %v: glyph %d, pen %v, mask %v is refused", name, size, one.glyph.ID, one.glyph.Pen, one.glyph.Mask)
					}
				}
			}
		}
		if refused > 0 || count < 600 {
			t.Errorf("%s: %d of %d glyphs refused", name, refused, count)
		}
		t.Logf("%s: %d masks of %d characters, all fit", name, count, len([]rune(characters.String())))
	}
}

// The rasteriser walks every row an edge spans: for an outline that fits, no
// more than the rows of the mask for each segment.
func TestWorkStaysInTheMask(t *testing.T) {
	size := image.Pt(MaxSide, MaxSide)
	var outline []text.OutlineSegment
	outline = append(outline, text.OutlineSegment{Op: text.OutlineMove})
	for i := range 100 {
		y := float32(i % 2 * MaxSide)
		outline = append(outline, text.OutlineSegment{Op: text.OutlineLine, Args: [3][2]float32{{float32(i), y}}})
	}
	var rasterizer Rasterizer

	if _, ok := rasterizer.Mask(outline, fixed.Point26_6{}, size); !ok {
		t.Fatal("refused")
	}

	if low, high := 99*MaxSide, len(outline)*(MaxSide+1); rasterizer.rows < low || rasterizer.rows > high {
		t.Errorf("%d rows walked, want from %d to %d", rasterizer.rows, low, high)
	}
}

// A rasteriser keeps its buffers between masks, which must not show.
func TestAMaskKeepsNothingOfTheOneBefore(t *testing.T) {
	square := polygon(point{1, 1}, point{9, 1}, point{9, 9}, point{1, 9})
	small := polygon(point{1, 1}, point{3, 1}, point{3, 3}, point{1, 3})
	var used, fresh Rasterizer
	first, _ := used.Mask(square, fixed.Point26_6{}, image.Pt(12, 12))
	before := slices.Clone(first.Pix)

	got, _ := used.Mask(small, fixed.Point26_6{}, image.Pt(5, 5))
	want, _ := fresh.Mask(small, fixed.Point26_6{}, image.Pt(5, 5))

	if !slices.Equal(got.Pix, want.Pix) {
		t.Errorf("a reused rasteriser draws %v, a new one %v", got.Pix, want.Pix)
	}
	if !slices.Equal(first.Pix, before) {
		t.Error("the first mask changed")
	}
}
