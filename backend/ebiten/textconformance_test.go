package ebitenrender_test

import (
	_ "embed"
	"math"
	"strings"
	"testing"

	ebitentext "github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/math/fixed"

	"github.com/gascoigne-ai/uitoolkit/internal/text"
)

// The conformance test lives here and not in internal/text because it needs
// Ebitengine's text/v2, and the root module must not depend on Ebitengine.
// It runs inside the run-loop TestMain of this package, so it needs a display
// (xvfb in CI).

// liberationSans is vendored (SIL OFL 1.1, testdata/LiberationSans-LICENSE.txt)
// because the Go fonts have no kerning pairs.
//
//go:embed testdata/LiberationSans-Regular.ttf
var liberationSans []byte

var testFonts = []struct {
	name string
	data []byte
}{
	{"goregular", goregular.TTF},
	{"gobold", gobold.TTF},
	{"gomono", gomono.TTF},
	{"liberationsans", liberationSans},
}

var testSizes = []float64{9, 12, 13.333, 16, 24.5, 48}

// corpus holds the inputs the conformance test measures. The cut cases land
// on every rule of the line chunker: sentence terminators, a lowercase
// continuation, bidi level changes and the 4 KiB fallback.
func corpus() []string {
	return []string{
		"", " ", "a", "Hello, world", "AV", "To", "Te Wa", "fi ffl", "   leading and trailing   ",
		"tab\there", "line one\nline two is longer", "a\r\nbb\rccc\vd\fe\u0085ff g hhh", "\n\n", "x\n",
		"Hi. Then? Very!", ". T", "? V", "Dr. smith went", "Wait... Over", "What?! Yes",
		strings.Repeat("word ", 1200),
		strings.Repeat("x", 5000),
		// " A", " T" and " Y" kern in LiberationSans, so a fallback cut after the
		// space (which drops that pair) changes the width.
		strings.Repeat("x", 4100) + " AT Y A",
		strings.Repeat("A ", 3000),
		strings.Repeat("Hi. Then? Very! A. T ", 300),
		"é café é", "Привет, мир. То AV",
		"日本語のテキスト。次の文", "abc שלום. עולם def",
		"مرحبا بالعالم! hello? العربية",
		"Aא. Bב? C", "\U0001F600 smile \U0001F44D", "\U0001F468‍\U0001F469‍\U0001F467 family",
		"\xff", "a\xffb. C", "\xe2\x82", "‍. T", "Hi.́ There",
	}
}

func TestMeasureAndMetricsMatchEbitenText(t *testing.T) {
	for _, font := range testFonts {
		t.Run(font.name, func(t *testing.T) {
			ours, err := text.NewFontSource(font.data)
			if err != nil {
				t.Fatalf("NewFontSource: %v", err)
			}
			theirs, err := ebitentext.NewGoTextFaceSource(strings.NewReader(string(font.data)))
			if err != nil {
				t.Fatalf("ebiten source: %v", err)
			}
			if font.name == "liberationsans" {
				// Guard: without kerning the whole test would pass on a
				// shaper that ignores it.
				pair, a, v := ours.Measure("AV", 48), ours.Measure("A", 48), ours.Measure("V", 48)
				ebitenFace := &ebitentext.GoTextFace{Source: theirs, Size: 48}
				ep, _ := ebitentext.Measure("AV", ebitenFace, 0)
				ea, _ := ebitentext.Measure("A", ebitenFace, 0)
				ev, _ := ebitentext.Measure("V", ebitenFace, 0)
				if !(ep < ea+ev) {
					t.Fatalf("ebiten has no kerning: AV=%v, A+V=%v", ep, ea+ev)
				}
				if !(pair < a+v) {
					t.Fatalf("no kerning: Measure(AV)=%v, Measure(A)+Measure(V)=%v", pair, a+v)
				}
			}
			for _, size := range testSizes {
				face := &ebitentext.GoTextFace{Source: theirs, Size: size}
				m := face.Metrics()
				got := ours.Metrics(size)
				if math.Abs(got.Ascent-m.HAscent) > 0.01 || math.Abs(got.Descent-m.HDescent) > 0.01 {
					t.Errorf("size %v: Metrics = %+v, ebiten ascent %v descent %v", size, got, m.HAscent, m.HDescent)
				}
				for _, content := range corpus() {
					want, _ := ebitentext.Measure(content, face, 0)
					have := ours.Measure(content, size)
					if math.Abs(have-want) > 0.01 {
						t.Errorf("size %v: Measure(%.40q) = %v, ebiten %v", size, content, have, want)
					}
				}
			}
		})
	}
}

// glyphSizes hit every number of subpixel bins: the line heights of Liberation
// Sans at them are about 13, 18, 29, 46 and 84 px.
var glyphSizes = []struct {
	size float64
	bins int
}{
	{12, 8}, {16.5, 8}, {26, 4}, {41, 2}, {75, 1},
}

// glyphCorpus adds to corpus what only the placement of glyphs shows.
func glyphCorpus() []string {
	return append(corpus(),
		// A mark with nothing before it is offset to the left of the line, where
		// the cut to a subpixel bin goes toward zero, not down.
		"\u0301abc\n\u0308\u0301x",
		"\u05d0\u05d1 123 \u05d2\u05d3\u05d4\u05d5",
		"\u05d0\u05d1 abc 123. \u05d2! 45 \u05d3 def.",
		"\u05d0\u05d1 \u0627\u0628\u062c \u05d2",
		"\u0645\u0631\u062d\u0628\u0627 12.5! \u05e9 x",
	)
}

// TestGlyphsMatchEbitenText holds internal/text to where text/v2 puts every glyph
// of a string drawn at the origin: the same glyphs in the same order, each mask
// on the pixels of its glyph image, with the origin cut to the same subpixel.
func TestGlyphsMatchEbitenText(t *testing.T) {
	for _, font := range testFonts {
		t.Run(font.name, func(t *testing.T) {
			ours, err := text.NewFontSource(font.data)
			if err != nil {
				t.Fatalf("NewFontSource: %v", err)
			}
			theirs, err := ebitentext.NewGoTextFaceSource(strings.NewReader(string(font.data)))
			if err != nil {
				t.Fatalf("ebiten source: %v", err)
			}
			for _, sized := range glyphSizes {
				face := &ebitentext.GoTextFace{Source: theirs, Size: sized.size}
				if font.name == "liberationsans" {
					metrics := face.Metrics()
					if got := binsFor(metrics.HAscent + metrics.HDescent); got != sized.bins {
						t.Fatalf("size %v has %d bins, want %d: the sizes no longer cover them", sized.size, got, sized.bins)
					}
				}
				for _, content := range glyphCorpus() {
					compareGlyphs(t, ours.AppendGlyphs(nil, content, sized.size), face, content)
					if t.Failed() {
						return
					}
				}
			}
		})
	}
}

// binsFor is the number of subpixel positions text/v2 uses for a line height,
// as the doc of internal/text says it.
func binsFor(lineHeight float64) int {
	switch {
	case lineHeight < 20:
		return 8
	case lineHeight < 40:
		return 4
	case lineHeight < 80:
		return 2
	}
	return 1
}

func compareGlyphs(t *testing.T, got []text.Glyph, face *ebitentext.GoTextFace, content string) {
	t.Helper()
	want := ebitentext.AppendLazyGlyphs(nil, content, face, nil)
	if len(got) != len(want) {
		t.Errorf("size %v: %.40q has %d glyphs, ebiten %d", face.Size, content, len(got), len(want))
		return
	}
	metrics := face.Metrics()
	step := fixed.Int26_6(64 / binsFor(metrics.HAscent+metrics.HDescent))
	for i, glyph := range got {
		reference := want[i]
		if uint32(glyph.ID) != reference.GID || glyph.Mask != reference.ImageBounds {
			t.Errorf("size %v: %.40q glyph %d is %d at %v, ebiten %d at %v",
				face.Size, content, i, glyph.ID, glyph.Mask, reference.GID, reference.ImageBounds)
			return
		}
		if glyph.Mask.Empty() {
			continue
		}
		// Two bins can give one Mask, so the origin is compared as well. Both
		// of ebiten's parts are multiples of 1/64, so the sum is exact.
		originX := fixed.Int26_6((reference.OriginX + reference.OriginOffsetX) * 64)
		originY := fixed.Int26_6((reference.OriginY + reference.OriginOffsetY) * 64)
		snapped := fixed.Point26_6{X: originX / step * step, Y: originY &^ 63}
		origin := fixed.P(glyph.Mask.Min.X, glyph.Mask.Min.Y).Add(glyph.Pen)
		if origin != snapped {
			t.Errorf("size %v: %.40q glyph %d has its origin at %v, ebiten at %v", face.Size, content, i, origin, snapped)
			return
		}
	}
}
