package text

import (
	"slices"
	"strings"
	"testing"

	"github.com/go-text/typesetting/bidi"
)

func TestAppendCutsFollowTheChunkRule(t *testing.T) {
	cases := []struct {
		name string
		line string
		want []int
	}{
		{"empty", "", nil},
		{"no terminator", "abc def", []int{7}},
		{"sentence terminator cuts", "Hi! There", []int{3, 9}},
		{"full stop then capital cuts", "Hi. There", []int{3, 9}},
		{"full stop then lower case does not", "etc. and", []int{8}},
		{"mark after a full stop hides the space", "Hi.\u0301 There", []int{11}},
		{"full stop without space does not", "a.b", []int{3}},
		{"cluster stays whole", "What?! Yes", []int{6, 10}},
		{"marks stay with the terminator", "Hi!\u0301 There", []int{5, 11}},
		// Newer than Go's tables: Sentence_Break STerm since Unicode 16.
		{"terminators newer than the unicode tables", "a⹠b", []int{4, 5}},
		{"right to left run is one chunk", "a ש. ע b", []int{2, 8, 10}},
		{"fallback cuts after a space past 4 KiB", strings.Repeat("x", 4100) + " y z", []int{4101, 4104}},
		{"fallback needs the bytes first", strings.Repeat("x", 4000) + " y", []int{4002}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var paragraph bidi.Paragraph
			var got []int
			for _, cut := range appendCuts(nil, testCase.line, &paragraph) {
				got = append(got, cut.end)
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("appendCuts(%.30q) = %v, want %v", testCase.line, got, testCase.want)
			}
		})
	}
}

func TestAppendCutsKeepTheBidiLevelOfEachChunk(t *testing.T) {
	cases := []struct {
		name string
		line string
		want []bidi.Level
	}{
		{"left to right", "Hi! There", []bidi.Level{0, 0}},
		{"right to left inside", "ab \u05d0\u05d1 cd", []bidi.Level{0, 1, 0}},
		// Digits between right to left letters are level 2, not 0: both are
		// even, and only the number orders them inside the surrounding run.
		{"digits between right to left runs", "\u05d0\u05d1 123 \u05d2", []bidi.Level{1, 2, 1}},
		// The "!" between two numbers takes the direction of the letters.
		{"two numbers among right to left letters", "\u05d0 1! 2 \u05d1", []bidi.Level{1, 2, 1, 2, 1}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var paragraph bidi.Paragraph
			var got []bidi.Level
			for _, cut := range appendCuts(nil, testCase.line, &paragraph) {
				got = append(got, cut.level)
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("levels of %q = %v, want %v", testCase.line, got, testCase.want)
			}
		})
	}
}
