package text_test

import (
	"image"
	"math"
	"slices"
	"testing"

	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/math/fixed"

	"github.com/gascoigne-ai/uitoolkit/internal/text"
)

func newSource(t testing.TB, data []byte) *text.FontSource {
	t.Helper()
	source, err := text.NewFontSource(data)
	if err != nil {
		t.Fatal(err)
	}
	return source
}

func glyphIDs(glyphs []text.Glyph) []text.GlyphID {
	ids := make([]text.GlyphID, len(glyphs))
	for i, glyph := range glyphs {
		ids[i] = glyph.ID
	}
	return ids
}

// glyphID is the glyph of one character.
func glyphID(t *testing.T, source *text.FontSource, char string) text.GlyphID {
	t.Helper()
	glyphs := source.AppendGlyphs(nil, char, 16)
	if len(glyphs) != 1 {
		t.Fatalf("AppendGlyphs(%q) = %d glyphs, want 1", char, len(glyphs))
	}
	return glyphs[0].ID
}

func TestEveryLineStartsAtTheLeftOnOneBaseline(t *testing.T) {
	source := newSource(t, goregular.TTF)
	one := source.AppendGlyphs(nil, "Hi", 16)
	if len(one) != 2 {
		t.Fatalf("AppendGlyphs(Hi) = %d glyphs, want 2", len(one))
	}
	// The line box starts at the top of the ascent: both capitals reach down
	// to the baseline, which is at the ascent, and up from there.
	baseline := int(math.Floor(source.Metrics(16).Ascent))
	for _, glyph := range one {
		if glyph.Mask.Min.Y < 0 || glyph.Mask.Min.Y >= baseline || glyph.Mask.Max.Y < baseline || glyph.Mask.Max.Y > baseline+2 {
			t.Errorf("mask %v does not stand on the baseline %d", glyph.Mask, baseline)
		}
	}
	if one[1].Mask.Min.X <= one[0].Mask.Min.X {
		t.Errorf("the second glyph at %v is not right of the first at %v", one[1].Mask, one[0].Mask)
	}
	want := slices.Concat(one, one)
	for _, lineBreak := range []string{"\n", "\r\n", "\r", "\v", "\f", "\u0085", "\u2028", "\u2029"} {
		content := "Hi" + lineBreak + "Hi"
		if got := source.AppendGlyphs(nil, content, 16); !slices.Equal(got, want) {
			t.Errorf("AppendGlyphs(%q) = %v, want %v", content, got, want)
		}
	}
}

func TestAppendGlyphsAppends(t *testing.T) {
	source := newSource(t, goregular.TTF)
	kept := text.Glyph{ID: 7}
	got := source.AppendGlyphs([]text.Glyph{kept}, "ab", 16)
	if len(got) != 3 || got[0] != kept {
		t.Errorf("AppendGlyphs = %v, want the glyph that was there and two more", got)
	}
	cases := []struct {
		name, content string
		size          float64
	}{
		{"no text", "", 16},
		{"only breaks", "\n\r\n", 16},
		{"size zero", "ab", 0},
		{"negative size", "ab", -1},
		{"size not a number", "ab", math.NaN()},
		{"infinite size", "ab", math.Inf(1)},
		{"size too large", "ab", 1 << 17},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := source.AppendGlyphs([]text.Glyph{kept}, testCase.content, testCase.size)
			if !slices.Equal(got, []text.Glyph{kept}) {
				t.Errorf("AppendGlyphs = %v, want what was there", got)
			}
		})
	}
}

func TestSpaceHasNoMask(t *testing.T) {
	source := newSource(t, goregular.TTF)
	glyphs := source.AppendGlyphs(nil, "a b", 16)
	if len(glyphs) != 3 {
		t.Fatalf("AppendGlyphs = %d glyphs, want 3", len(glyphs))
	}
	if glyphs[1].Mask != (image.Rectangle{}) || glyphs[1].Pen != (fixed.Point26_6{}) {
		t.Errorf("space = %+v, want no mask and no pen", glyphs[1])
	}
	if glyphs[0].Mask.Empty() || glyphs[2].Mask.Empty() {
		t.Errorf("letters have masks %v and %v, want both", glyphs[0].Mask, glyphs[2].Mask)
	}
}

func TestGlyphMasksHoldTheirOutlines(t *testing.T) {
	for _, data := range [][]byte{goregular.TTF, gomono.TTF} {
		source := newSource(t, data)
		for _, size := range []float64{9, 13.333, 26, 41, 96} {
			glyphs := source.AppendGlyphs(nil, "AVTo fgjy|(){}@% 0123.,'\u00c5\u00e9\u00d1", size)
			drawn := 0
			for _, glyph := range glyphs {
				segments := source.AppendOutline(nil, glyph.ID, size)
				if glyph.Mask.Empty() {
					if len(segments) != 0 {
						t.Errorf("size %v: glyph %d has an outline and no mask", size, glyph.ID)
					}
					continue
				}
				drawn++
				if len(segments) == 0 {
					t.Errorf("size %v: glyph %d has a mask and no outline", size, glyph.ID)
				}
				for _, segment := range segments {
					for _, point := range segment.Args[:pointCount(segment.Op)] {
						inX := float64(point[0]) + float64(glyph.Pen.X)/64
						inY := float64(point[1]) + float64(glyph.Pen.Y)/64
						// The box is cut to 1/64 px toward zero, so a point
						// may lie that far before the mask.
						const sliver = 1.0 / 64
						if inX < -sliver || inY < -sliver || inX > float64(glyph.Mask.Dx()) || inY > float64(glyph.Mask.Dy()) {
							t.Fatalf("size %v: glyph %d: point (%v, %v) is outside its mask %v", size, glyph.ID, inX, inY, glyph.Mask)
						}
					}
				}
			}
			if drawn < 20 {
				t.Errorf("size %v: only %d glyphs have a mask", size, drawn)
			}
		}
	}
}

func pointCount(op text.OutlineOp) int {
	switch op {
	case text.OutlineQuad:
		return 2
	case text.OutlineCube:
		return 3
	}
	return 1
}

func TestSubpixelBinsFollowLineHeight(t *testing.T) {
	source := newSource(t, goregular.TTF)
	cases := []struct {
		name            string
		size            float64
		lowest, highest float64
		bins            int
	}{
		{"below 20 px", 13, 0, 20, 8},
		{"below 40 px", 26, 20, 40, 4},
		{"below 80 px", 50, 40, 80, 2},
		{"80 px and more", 90, 80, math.Inf(1), 1},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			metrics := source.Metrics(testCase.size)
			height := metrics.Ascent + metrics.Descent
			if height < testCase.lowest || height >= testCase.highest {
				t.Fatalf("line height %v is not in [%v, %v)", height, testCase.lowest, testCase.highest)
			}
			step := fixed.Int26_6(64 / testCase.bins)
			fractions := map[fixed.Int26_6]bool{}
			odd := false
			for _, glyph := range source.AppendGlyphs(nil, "The quick brown fox jumps over the lazy dog. 0123456789 AVAWA iiilll", testCase.size) {
				if glyph.Mask.Empty() {
					continue
				}
				// Mask.Min*64 + Pen is the origin, so Pen carries its fraction.
				fraction := glyph.Pen.X & 63
				if fraction%step != 0 {
					t.Fatalf("pen fraction %d/64 is between the %d bins", fraction, testCase.bins)
				}
				odd = odd || fraction/step%2 == 1
				fractions[fraction] = true
				if y := (fixed.I(glyph.Mask.Min.Y) + glyph.Pen.Y) & 63; y != 0 {
					t.Fatalf("origin y is %d/64 past a whole pixel", y)
				}
			}
			if testCase.bins == 1 {
				if len(fractions) != 1 {
					t.Errorf("fractions %v, want only 0", fractions)
				}
				return
			}
			// An odd multiple rules out every smaller number of bins.
			if !odd {
				t.Errorf("fractions %v use no odd multiple of %d/64", fractions, step)
			}
		})
	}
}

// Hebrew and Arabic letters have no glyph in Go Regular (they are glyph 0), so
// the spaces and digits show where each run ended up.
func TestRightToLeftRunsAreInVisualOrder(t *testing.T) {
	source := newSource(t, goregular.TTF)
	space := glyphID(t, source, " ")
	one, two, three := glyphID(t, source, "1"), glyphID(t, source, "2"), glyphID(t, source, "3")
	a := glyphID(t, source, "a")
	cases := []struct {
		name, content string
		want          []text.GlyphID
	}{
		{
			"chunks around digits",
			"\u05d0\u05d1123\u05d2\u05d3\u05d4\u05d5",
			[]text.GlyphID{0, 0, 0, 0, one, two, three, 0, 0},
		},
		// As text/v2 does: a chunk is shaped on its own, so a space at its
		// edge takes the left-to-right direction of the line and stays on
		// that side of the chunk.
		{
			"spaces at the edges of chunks",
			"\u05d0\u05d1 123 \u05d2\u05d3\u05d4\u05d5",
			[]text.GlyphID{space, 0, 0, 0, 0, one, two, three, 0, 0, space},
		},
		{
			"right to left after left to right",
			"a \u05d0\u05d1",
			[]text.GlyphID{a, space, 0, 0},
		},
		{
			"two scripts in one chunk",
			"\u05d0\u05d1 \u0627\u0628\u062c",
			[]text.GlyphID{0, 0, 0, space, 0, 0},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			glyphs := source.AppendGlyphs(nil, testCase.content, 16)
			if got := glyphIDs(glyphs); !slices.Equal(got, testCase.want) {
				t.Errorf("glyphs of %q = %v, want %v", testCase.content, got, testCase.want)
			}
		})
	}
}

func TestOutlineIsInPixelsFromTheOriginWithYDown(t *testing.T) {
	source := newSource(t, goregular.TTF)
	id := glyphID(t, source, "H")
	small, large := source.AppendOutline(nil, id, 16), source.AppendOutline(nil, id, 32)
	if len(small) == 0 || len(small) != len(large) {
		t.Fatalf("outlines have %d and %d segments, want the same number above 0", len(small), len(large))
	}
	if small[0].Op != text.OutlineMove {
		t.Errorf("the first segment is %v, want a move", small[0].Op)
	}
	var highest, lowest float32
	for i, segment := range small {
		for j, point := range segment.Args[:pointCount(segment.Op)] {
			highest, lowest = min(highest, point[1]), max(lowest, point[1])
			if got, want := large[i].Args[j][1], 2*point[1]; math.Abs(float64(got-want)) > 1e-4 {
				t.Fatalf("segment %d at twice the size has y %v, want %v", i, got, want)
			}
		}
		for _, unused := range segment.Args[pointCount(segment.Op):] {
			if unused != [2]float32{} {
				t.Errorf("segment %d has a point its operation does not use: %v", i, unused)
			}
		}
	}
	// A capital stands on the baseline (y 0) and rises, so up is negative.
	if highest > -10 || lowest > 0.5 {
		t.Errorf("H spans y %v to %v, want about -11.5 to 0", highest, lowest)
	}
}

func TestAppendOutlineAppendsNothingForNoGlyph(t *testing.T) {
	source := newSource(t, goregular.TTF)
	id := glyphID(t, source, "H")
	kept := text.OutlineSegment{Op: text.OutlineLine}
	if got := source.AppendOutline([]text.OutlineSegment{kept}, id, 16); len(got) < 2 || got[0] != kept {
		t.Fatalf("AppendOutline = %d segments, want the one that was there and more", len(got))
	}
	cases := []struct {
		name string
		id   text.GlyphID
		size float64
	}{
		{"space", glyphID(t, source, " "), 16},
		{"past the last glyph", 0xffff, 16},
		// go-text numbers glyphs in 16 bits, so a larger number must not wrap.
		{"past 16 bits", 1<<16 + id, 16},
		{"size zero", id, 0},
		{"size not a number", id, math.NaN()},
		{"size too large", id, 1 << 17},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := source.AppendOutline([]text.OutlineSegment{kept}, testCase.id, testCase.size)
			if !slices.Equal(got, []text.OutlineSegment{kept}) {
				t.Errorf("AppendOutline = %d segments, want only the one that was there", len(got))
			}
		})
	}
}

// FuzzGlyphs shapes any text with any font file that parses. Both are
// untrusted: nothing may panic, and what comes back is bounded and finite.
func FuzzGlyphs(f *testing.F) {
	f.Add(goregular.TTF, "Hello, World! AVTo fi", 16.0)
	f.Add(goregular.TTF, "\u05d0\u05d1 123 \u05d2. \u0627\u0628\n\u0301x\r\n\xff", 90.0)
	f.Add(gomono.TTF, "func main() {}\t\u00c5\u00e9", 13.333)
	f.Add(goregular.TTF, "W", 65536.0)
	f.Add(goregular.TTF[:len(goregular.TTF)/2], "a", 12.0)
	// Composites 20 levels deep, 3 components each: go-text would expand it 3^20 times.
	f.Add(text.HostileFont(20, 3, text.LeafMissing), "A", 16.0)
	f.Fuzz(func(t *testing.T, data []byte, content string, size float64) {
		source, err := text.NewFontSource(data)
		if err != nil {
			return
		}
		if len(content) > 1<<10 {
			content = content[:1<<10]
		}
		source.Measure(content, size)
		glyphs := source.AppendGlyphs(nil, content, size)
		ids := []text.GlyphID{0, 0xffff, math.MaxUint32}
		for _, glyph := range glyphs {
			const longestSide = 1<<24 + 1
			if glyph.Mask.Min.X > glyph.Mask.Max.X || glyph.Mask.Min.Y > glyph.Mask.Max.Y ||
				glyph.Mask.Dx() > longestSide || glyph.Mask.Dy() > longestSide {
				t.Fatalf("mask %v is inverted or too large", glyph.Mask)
			}
			if len(ids) < 64 && !slices.Contains(ids, glyph.ID) {
				ids = append(ids, glyph.ID)
			}
		}
		for _, id := range ids {
			segments := source.AppendOutline(nil, id, size)
			if len(segments) > 1<<16 {
				t.Fatalf("glyph %d has %d segments", id, len(segments))
			}
			for _, segment := range segments {
				if segment.Op > text.OutlineCube {
					t.Fatalf("glyph %d has the operation %d", id, segment.Op)
				}
				for _, point := range segment.Args {
					for _, value := range point {
						if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
							t.Fatalf("glyph %d has the coordinate %v", id, value)
						}
					}
				}
			}
		}
	})
}
