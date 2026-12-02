package text

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/font/opentype/tables"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

func simpleOf(points int) tables.Glyph {
	return tables.Glyph{Data: tables.SimpleGlyph{Points: make([]tables.GlyphContourPoint, points)}}
}

func compositeOf(components ...tables.GlyphID) tables.Glyph {
	parts := make([]tables.CompositeGlyphPart, len(components))
	for i, component := range components {
		parts[i].GlyphIndex = component
	}
	return tables.Glyph{Data: tables.CompositeGlyph{Glyphs: parts}}
}

// maxCompositeLevels is go-text's maxCompositeNesting (20) plus the top level;
// TestCompositeNestingStopsAtTwentyLevels pins the 20 on a font.
func TestMaxCompositeLevelsIsWhatGoTextExpands(t *testing.T) {
	if maxCompositeLevels != 21 {
		t.Errorf("maxCompositeLevels = %d, want 21", maxCompositeLevels)
	}
}

func TestOutlineWorkIsAnUpperBound(t *testing.T) {
	chain := make(tables.Glyf, 23)
	for i := range 22 {
		chain[i] = compositeOf(tables.GlyphID(i + 1))
	}
	manyOfSaturated := make([]tables.GlyphID, 70000)
	cases := []struct {
		name string
		glyf tables.Glyf
		want []uint32 // the costs of the first glyphs
	}{
		{"a simple glyph is a visit and its points", tables.Glyf{simpleOf(5)}, []uint32{6}},
		{"a glyph without data is a visit", tables.Glyf{{}}, []uint32{1}},
		{"a missing component counts one", tables.Glyf{compositeOf(5, 5, 5)}, []uint32{7}},
		{"a component is its reference and its glyph", tables.Glyf{compositeOf(1), simpleOf(2)}, []uint32{5, 3}},
		{"a component past level 21 counts one", chain, []uint32{43}},
		{"a reference to itself saturates", tables.Glyf{compositeOf(0, 0)}, []uint32{maxOutlineWork + 1}},
		{"a sum that would wrap saturates", tables.Glyf{compositeOf(0, 0), compositeOf(manyOfSaturated...)}, []uint32{maxOutlineWork + 1, maxOutlineWork + 1}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := outlineCosts(testCase.glyf)
			if len(got) != len(testCase.glyf) {
				t.Fatalf("outlineCosts gave %d costs, want %d", len(got), len(testCase.glyf))
			}
			for glyph, want := range testCase.want {
				if got[glyph] != want {
					t.Errorf("cost of glyph %d = %d, want %d", glyph, got[glyph], want)
				}
			}
		})
	}
}

func TestOutlineWorkNamesOnlyTheGlyphsOverTheBudget(t *testing.T) {
	over := outlineWork(tables.Glyf{compositeOf(0, 0), simpleOf(3)})
	if _, has := over[0]; !has {
		t.Error("glyph 0, a reference to itself, is not over the budget")
	}
	if _, has := over[1]; has {
		t.Error("glyph 1, a triangle, is over the budget")
	}
}

func TestOutlineWorkOfAFontWithoutGlyfIsNil(t *testing.T) {
	if over := outlineWork(nil); over != nil {
		t.Errorf("outlineWork(nil) = %v, want nil", over)
	}
	if over := outlineWork(tables.Glyf{simpleOf(3)}); over != nil {
		t.Errorf("outlineWork of a plain glyph = %v, want nil", over)
	}
}

func TestGoFontsHaveNoGlyphOverTheBudget(t *testing.T) {
	for name, data := range map[string][]byte{"Go Regular": goregular.TTF, "Go Mono": gomono.TTF} {
		source, err := NewFontSource(data)
		if err != nil {
			t.Fatal(err)
		}
		if len(source.overBudget) != 0 {
			t.Errorf("%s: %d glyphs over the budget, want none", name, len(source.overBudget))
		}
	}
}

// FuzzOutlineWork holds the estimate to go-text: for any font file that parses,
// a glyph the estimate lets through gives at most 3 segments for each unit of
// work. go-text is called only for glyphs under the budget, as the real code
// does, because the rest may not return.
func FuzzOutlineWork(f *testing.F) {
	for _, shape := range []struct {
		depth, fanout int
		leaf          hostileLeaf
	}{{0, 1, leafTriangle}, {5, 2, leafTriangle}, {12, 2, leafTriangle}, {20, 1, leafTriangle}, {20, 3, leafMissing}, {6, 4, leafEmpty}} {
		f.Add(hostileFont(shape.depth, shape.fanout, shape.leaf))
	}
	// No real font as a seed: at 150 KB it makes the fuzzer's minimizing crawl.
	f.Fuzz(func(t *testing.T, data []byte) {
		// A glyph the estimate lets through must also come back soon.
		done := make(chan string, 1)
		go func() { done <- checkOutlineWork(data) }()
		select {
		case problem := <-done:
			if problem != "" {
				t.Error(problem)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("go-text did not come back in 5s for a glyph under the budget")
		}
	})
}

// checkOutlineWork is the check of FuzzOutlineWork on one file; it gives the
// problem, or "" when there is none.
func checkOutlineWork(data []byte) string {
	source, err := NewFontSource(data)
	if err != nil {
		return ""
	}
	loader, err := opentype.NewLoader(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	costs := outlineCosts(loadGlyf(loader))
	for glyph := range min(len(costs), 64) {
		if costs[glyph] > maxOutlineWork {
			continue
		}
		segments := segmentsOf(source, font.GID(glyph))
		if limit := 3 * int(costs[glyph]); segments > limit {
			return fmt.Sprintf("glyph %d: go-text gives %d segments, the estimate %d allows %d", glyph, segments, costs[glyph], limit)
		}
	}
	return ""
}

// segmentsOf is the length of go-text's outline of glyph, 0 when it panics.
func segmentsOf(source *FontSource, glyph font.GID) (segments int) {
	defer func() {
		if recover() != nil {
			segments = 0
		}
	}()
	outline, _ := source.face.GlyphDataOutline(glyph)
	return len(outline.Segments)
}

func BenchmarkNewFontSource(b *testing.B) {
	for name, data := range map[string][]byte{"Go Regular": goregular.TTF, "Go Mono": gomono.TTF} {
		b.Run(name, func(b *testing.B) {
			for range b.N {
				if _, err := NewFontSource(data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
