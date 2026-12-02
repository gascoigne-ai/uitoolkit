package text

import (
	"slices"
	"unicode"
	"unicode/utf8"

	"github.com/go-text/typesetting/bidi"
)

// fallbackBytes is how long a chunk may grow without a sentence end before
// the next space or tab cuts it.
const fallbackBytes = 4 * 1024

// chunkCut is where one chunk of a line ends and its bidi level, odd for right
// to left, which orders the chunks on screen.
type chunkCut struct {
	end   int
	level bidi.Level
}

// firstRTLRune is the first code point that can be strong right-to-left or
// an explicit bidi control (Hebrew starts at U+0590). A line of smaller runes
// is one level-0 run and skips the bidi pass.
const firstRTLRune = 0x0590

// appendCuts appends to cuts one chunkCut for every chunk of line, in the order
// of the text: its end offset and the level of the bidi run it is in. The last
// end is len(line). The rule is the one Ebitengine's text/v2 shapes by,
// which this package matches on purpose:
//   - a run whose bidi level is odd (right to left under our left-to-right
//     base) is one chunk, since cutting it would let its edges re-resolve;
//   - elsewhere a chunk ends after a sentence terminator cluster and the
//     marks that follow it, if a terminator of the "STerm" kind, or if only
//     "." kinds follow with white space and then no lower-case letter;
//   - after fallbackBytes without such an end, a chunk ends after the next
//     space or tab and the marks that follow it.
//
// line holds no line break.
func appendCuts(cuts []chunkCut, line string, paragraph *bidi.Paragraph) []chunkCut {
	if line == "" {
		return cuts
	}
	if !mayBeBidi(line) {
		return appendRunCuts(cuts, line, 0, 0)
	}
	runs := paragraph.SegmentString(line, bidi.LeftToRight)
	if runs.NumRuns() == 0 {
		return append(cuts, chunkCut{end: len(line)})
	}
	var byteIndex, runeIndex int
	advanceTo := func(runeEnd int) int {
		for runeIndex < runeEnd {
			_, width := utf8.DecodeRuneInString(line[byteIndex:])
			byteIndex += width
			runeIndex++
		}
		return byteIndex
	}
	for i := range runs.NumRuns() {
		run := runs.Run(i)
		start := advanceTo(run.Start)
		end := advanceTo(run.End)
		if rightToLeft(run.Level) {
			cuts = append(cuts, chunkCut{end: end, level: run.Level})
			continue
		}
		cuts = appendRunCuts(cuts, line[start:end], start, run.Level)
	}
	return cuts
}

func mayBeBidi(line string) bool {
	for _, char := range line {
		if char >= firstRTLRune {
			return true
		}
	}
	return false
}

// appendRunCuts cuts one run of a single even level, which every cut carries;
// offset puts the cuts in the coordinates of the whole line.
func appendRunCuts(cuts []chunkCut, run string, offset int, level bidi.Level) []chunkCut {
	chunkStart := 0
	for index := 0; index < len(run); {
		char, width := utf8.DecodeRuneInString(run[index:])
		if (char == ' ' || char == '\t') && index-chunkStart >= fallbackBytes {
			index = skipMarks(run, index+width)
			cuts = append(cuts, chunkCut{end: offset + index, level: level})
			chunkStart = index
			continue
		}
		if !isTerminator(char) {
			index += width
			continue
		}
		clusterEnd, hasSentenceEnd := terminatorCluster(run, index)
		if hasSentenceEnd || endsSentenceAfterSpace(run, clusterEnd) {
			clusterEnd = skipMarks(run, clusterEnd)
			cuts = append(cuts, chunkCut{end: offset + clusterEnd, level: level})
			chunkStart = clusterEnd
		}
		index = clusterEnd
	}
	return append(cuts, chunkCut{end: offset + len(run), level: level})
}

// terminatorCluster is the end of the run of terminators that starts at
// start, and whether one of them ends a sentence by itself ("!", "?", not ".").
func terminatorCluster(run string, start int) (end int, hasSentenceEnd bool) {
	end = start
	for end < len(run) {
		char, width := utf8.DecodeRuneInString(run[end:])
		if !isTerminator(char) {
			break
		}
		hasSentenceEnd = hasSentenceEnd || !isFullStop(char)
		end += width
	}
	return end, hasSentenceEnd
}

// endsSentenceAfterSpace is true when white space follows a cluster of full
// stops and the next visible character is not lower case ("Hi. There" cuts,
// "etc. and so" does not).
func endsSentenceAfterSpace(run string, clusterEnd int) bool {
	index := clusterEnd
	for index < len(run) {
		char, width := utf8.DecodeRuneInString(run[index:])
		if !unicode.IsSpace(char) {
			break
		}
		index += width
	}
	if index == clusterEnd {
		return false
	}
	if index == len(run) {
		return true
	}
	next, _ := utf8.DecodeRuneInString(run[index:])
	return !unicode.IsLower(next)
}

// skipMarks moves past combining marks and format characters that follow
// position, so a cut does not strand them from their base.
func skipMarks(run string, position int) int {
	for position < len(run) {
		char, width := utf8.DecodeRuneInString(run[position:])
		if char < utf8.RuneSelf || !(unicode.IsMark(char) || unicode.Is(unicode.Cf, char)) {
			return position
		}
		position += width
	}
	return position
}

// isFullStop is the sentence terminators that do not end a sentence alone
// (Unicode Sentence_Break ATerm).
func isFullStop(char rune) bool {
	return char == '.' || slices.Contains(fullStopLookalikes, char)
}

// fullStopLookalikes are one dot leader, small full stop and fullwidth full
// stop: ATerm characters other than '.'.
var fullStopLookalikes = []rune{'\u2024', '\uFE52', '\uFF0E'}

// rightToLeft is true for the odd bidi levels, which run right to left.
func rightToLeft(level bidi.Level) bool {
	return level%2 == 1
}

// isTerminator is every sentence terminator: ATerm and STerm. Sentence_Break
// STerm is the Sentence_Terminal property without the ATerm characters, plus
// the two characters Unicode 16 added that Go's tables may not have yet (a
// check against Ebitengine's generated table found only these two missing).
func isTerminator(char rune) bool {
	return unicode.Is(unicode.Sentence_Terminal, char) || char == 0x2E60 || char == 0x2E61
}
