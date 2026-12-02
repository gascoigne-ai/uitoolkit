package text

import (
	"math"
	"slices"
	"testing"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/math/fixed"
)

// Extents come from the font file, which is untrusted: the box they give must
// stay inside what 26.6 arithmetic can hold.
func TestGlyphBoxRefusesExtentsItCannotHold(t *testing.T) {
	infinite := float32(math.Inf(1))
	notANumber := float32(math.NaN())
	cases := []struct {
		name    string
		extents font.GlyphExtents
		scale   float32
		want    fixed.Rectangle26_6
		ok      bool
	}{
		{
			// y grows up in the font and down in the box.
			"flipped and cut toward zero",
			font.GlyphExtents{XBearing: -3, YBearing: 99, Width: 53, Height: -119}, 0.01,
			fixed.Rectangle26_6{Min: fixed.Point26_6{X: -1, Y: -63}, Max: fixed.Point26_6{X: 32, Y: 12}},
			true,
		},
		{"no width", font.GlyphExtents{YBearing: 10, Height: -10}, 1, fixed.Rectangle26_6{}, false},
		{"no height", font.GlyphExtents{Width: 10}, 1, fixed.Rectangle26_6{}, false},
		{"negative width", font.GlyphExtents{Width: -10, YBearing: 10, Height: -10}, 1, fixed.Rectangle26_6{}, false},
		{"corner past 2^23 px", font.GlyphExtents{Width: 1<<23 + 8, YBearing: 10, Height: -10}, 1, fixed.Rectangle26_6{}, false},
		{"corner before -2^23 px", font.GlyphExtents{XBearing: -(1<<23 + 8), Width: 10, YBearing: 10, Height: -10}, 1, fixed.Rectangle26_6{}, false},
		{"infinite", font.GlyphExtents{Width: infinite, YBearing: 10, Height: -10}, 1, fixed.Rectangle26_6{}, false},
		{"not a number", font.GlyphExtents{XBearing: notANumber, Width: 10, YBearing: 10, Height: -10}, 1, fixed.Rectangle26_6{}, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got, ok := glyphBox(testCase.extents, testCase.scale)
			if got != testCase.want || ok != testCase.ok {
				t.Errorf("glyphBox = %v, %v; want %v, %v", got, ok, testCase.want, testCase.ok)
			}
		})
	}
}

func TestAppendScaledBoundsAnOutline(t *testing.T) {
	line := func(x, y float32) font.Segment {
		return font.Segment{Op: opentype.SegmentOpLineTo, Args: [3]opentype.SegmentPoint{{X: x, Y: y}}}
	}
	kept := OutlineSegment{Op: OutlineMove}
	cube := font.Segment{Op: opentype.SegmentOpCubeTo, Args: [3]opentype.SegmentPoint{{X: 1, Y: 2}, {X: 3, Y: 4}, {X: 5, Y: 6}}}
	full := slices.Repeat([]font.Segment{line(1, 1)}, maxOutlineSegments)
	cases := []struct {
		name     string
		segments []font.Segment
		want     int
		last     OutlineSegment
	}{
		{"scaled and flipped", []font.Segment{cube}, 2, OutlineSegment{Op: OutlineCube, Args: [3][2]float32{{2, -4}, {6, -8}, {10, -12}}}},
		{"at the cap", full, maxOutlineSegments + 1, OutlineSegment{Op: OutlineLine, Args: [3][2]float32{{2, -2}}}},
		{"past the cap", append(slices.Clone(full), line(1, 1)), 1, kept},
		{"infinite after scaling", []font.Segment{line(1, 1), line(math.MaxFloat32, 1)}, 1, kept},
		{"not a number", []font.Segment{line(1, float32(math.NaN()))}, 1, kept},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := appendScaled([]OutlineSegment{kept}, testCase.segments, 2)
			if len(got) != testCase.want || got[len(got)-1] != testCase.last {
				t.Errorf("appendScaled = %d segments ending %v, want %d ending %v", len(got), got[len(got)-1], testCase.want, testCase.last)
			}
		})
	}
}

// A font file can drive go-text into a panic; the program must not die of it.
// A source without a face stands in for such a font: every call into go-text
// then panics.
func TestAPanicInGoTextAppendsNothing(t *testing.T) {
	broken := &FontSource{upem: 1000, ascent: 900, descent: 200}
	glyphs := broken.AppendGlyphs([]Glyph{{ID: 7}}, "ab", 16)
	if !slices.Equal(glyphs, []Glyph{{ID: 7}}) {
		t.Errorf("AppendGlyphs = %v, want what was there", glyphs)
	}
	outline := broken.AppendOutline([]OutlineSegment{{Op: OutlineLine}}, 1, 16)
	if !slices.Equal(outline, []OutlineSegment{{Op: OutlineLine}}) {
		t.Errorf("AppendOutline = %v, want what was there", outline)
	}
	if !broken.mutex.TryLock() {
		t.Error("the mutex is still held after the panic")
	}
}

// A mark with nothing before it starts left of the line. There text/v2 cuts x
// to a subpixel bin toward zero, which is not downward, while y goes downward.
func TestPlaceCutsXTowardZeroAndYDownward(t *testing.T) {
	source, err := NewFontSource(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	layout := source.layout(13) // 8 bins of 8/64 px
	id, ok := source.face.NominalGlyph('H')
	if !ok {
		t.Fatal("no glyph for H")
	}
	cases := []struct {
		name         string
		origin, want fixed.Point26_6
	}{
		{"right of the line start", fixed.Point26_6{X: 77, Y: 77}, fixed.Point26_6{X: 72, Y: 64}},
		{"left of the line start", fixed.Point26_6{X: -77, Y: -77}, fixed.Point26_6{X: -72, Y: -128}},
		{"less than a bin left of it", fixed.Point26_6{X: -5, Y: -5}, fixed.Point26_6{X: 0, Y: -64}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			glyph := source.place(GlyphID(id), testCase.origin, layout)
			got := fixed.P(glyph.Mask.Min.X, glyph.Mask.Min.Y).Add(glyph.Pen)
			if got != testCase.want {
				t.Errorf("origin %v is cut to %v, want %v", testCase.origin, got, testCase.want)
			}
		})
	}
}
