package text

import (
	"math"
	"slices"

	"github.com/go-text/typesetting/bidi"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
)

// levelledRun is one run of a chunk, to be shaped, with its bidi level.
type levelledRun struct {
	input shaping.Input
	level bidi.Level
}

// visualRuns splits a chunk into its runs of one script and direction, in the
// order they show. The result is good until the next call. Callers hold
// f.mutex.
func (f *FontSource) visualRuns(chunk string, size fixed.Int26_6) []levelledRun {
	f.runs = f.runs[:0]
	for _, input := range f.split(chunk, size) {
		f.runs = append(f.runs, levelledRun{input: input})
	}
	if len(f.runs) < 2 {
		return f.runs
	}
	// The levels are those of the chunk on its own, as text/v2 finds them.
	levels := f.paragraph.Segment(f.runes, bidi.LeftToRight)
	if levels.NumRuns() == 0 {
		return f.runs
	}
	index := 0
	for i := range f.runs {
		index = levelRunAt(levels, index, f.runs[i].input.RunStart)
		f.runs[i].level = levels.Run(index).Level
	}
	reorderVisually(f.runs, func(run levelledRun) bidi.Level { return run.level })
	return f.runs
}

// reorderVisually puts items, which are in the order of the text, into the
// order they show from left to right (rule L2 of Unicode's bidi algorithm):
// from the highest level down to the lowest odd one, every stretch of items at
// that level or above is reversed.
func reorderVisually[T any](items []T, levelOf func(T) bidi.Level) {
	var highest bidi.Level
	lowestOdd := bidi.Level(math.MaxInt8)
	for _, item := range items {
		level := levelOf(item)
		highest = max(highest, level)
		if rightToLeft(level) {
			lowestOdd = min(lowestOdd, level)
		}
	}
	for level := highest; level >= lowestOdd; level-- {
		reverseRunsAtOrAbove(items, level, levelOf)
	}
}

// reverseRunsAtOrAbove reverses every stretch of consecutive items whose level
// is level or higher.
func reverseRunsAtOrAbove[T any](items []T, level bidi.Level, levelOf func(T) bidi.Level) {
	start := 0
	for i := 0; i <= len(items); i++ {
		if i < len(items) && levelOf(items[i]) >= level {
			continue
		}
		slices.Reverse(items[start:i])
		start = i + 1
	}
}

// levelRunAt is the index of the bidi run that holds position, searching from
// index, the run of the previous position: positions only grow.
func levelRunAt(levels bidi.Runs, index, position int) int {
	for index+1 < levels.NumRuns() && levels.Run(index).End <= position {
		index++
	}
	return index
}
