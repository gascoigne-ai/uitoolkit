package text_test

import (
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/internal/text"
)

func hostileOutline(t *testing.T, depth, fanout int, leaf text.HostileLeaf) []text.OutlineSegment {
	t.Helper()
	source, err := text.NewFontSource(text.HostileFont(depth, fanout, leaf))
	if err != nil {
		t.Fatalf("NewFontSource: %v; the test needs a font that parses", err)
	}
	return source.AppendOutline(nil, text.GlyphID(depth), 16)
}

// go-text expands a composite glyph once for each component, at every level,
// so the outline of a glyph of depth N and fanout F is F^N copies of the leaf.
func TestCompositeOutlineGrowsExponentiallyWithDepth(t *testing.T) {
	cases := []struct {
		name          string
		depth, fanout int
		want          int
	}{
		{"leaf alone", 0, 2, 4},
		{"one component a level", 20, 1, 4},
		{"two a level over 12 levels", 12, 2, 4 << 12},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := hostileOutline(t, testCase.depth, testCase.fanout, text.LeafTriangle)
			if len(got) != testCase.want {
				t.Errorf("%d segments, want %d", len(got), testCase.want)
			}
		})
	}
}

// A composite of 3 components, 20 levels deep, makes go-text visit 3^20 glyphs
// before the cap on segments could look at the result. The leaves have no
// points, so the outline is empty and only the work shows.
func TestExplodingCompositeOutlineIsAnsweredInBoundedTime(t *testing.T) {
	cases := []struct {
		name string
		leaf text.HostileLeaf
	}{
		{"leaf past the last glyph", text.LeafMissing},
		{"leaf without data", text.LeafEmpty},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			source, err := text.NewFontSource(text.HostileFont(20, 3, testCase.leaf))
			if err != nil {
				t.Fatalf("NewFontSource: %v; the test needs a font that parses", err)
			}
			done := make(chan []text.OutlineSegment, 1)
			go func() { done <- source.AppendOutline(nil, 20, 16) }()
			select {
			case got := <-done:
				if len(got) != 0 {
					t.Errorf("%d segments, want none", len(got))
				}
			case <-time.After(2 * time.Second):
				t.Fatal("no answer in 2s: the glyph is expanded without a bound")
			}
		})
	}
}

// go-text stops expanding below 20 levels of components: a glyph at that depth
// still has its outline, one a level deeper has none.
func TestCompositeNestingStopsAtTwentyLevels(t *testing.T) {
	if got := hostileOutline(t, 20, 1, text.LeafTriangle); len(got) != 4 {
		t.Errorf("leaf at depth 20: %d segments, want 4", len(got))
	}
	if got := hostileOutline(t, 21, 1, text.LeafTriangle); len(got) != 0 {
		t.Errorf("leaf at depth 21: %d segments, want none", len(got))
	}
}
