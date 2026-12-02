package text

import (
	"image"
	"log/slog"
	"math"
	"slices"

	"github.com/go-text/typesetting/bidi"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
)

// A font file says how large its glyphs are and how long their outlines are,
// and it is untrusted.
const (
	// maxGlyphCorner is how far from the origin, in pixels, a corner of a
	// glyph's box may be. It keeps a side within 2^24 px, which 26.6
	// arithmetic holds.
	maxGlyphCorner = 1 << 23
	// maxOutlineSegments is the longest outline AppendOutline gives.
	maxOutlineSegments = 1 << 16
)

// GlyphID is the number of a glyph in its font. 0 is the glyph drawn for a
// character the font does not have.
type GlyphID uint32

// Glyph is one shaped glyph of a drawn string and where its coverage mask lies.
// A renderer rasterizes the outline of ID into a mask of Mask's size, with the
// outline's origin at Pen, and draws it at Mask.Min from the top left of the
// text.
type Glyph struct {
	ID GlyphID
	// Mask is the pixels the mask covers, in whole pixels from the top left of
	// the text's line box. It holds a column and a row more than the glyph's
	// box needs, for the part of a pixel Pen moves the outline by. It is empty
	// for a glyph whose box in the font is empty, such as a space, or too
	// large to hold. A mask that is not empty may still have no outline.
	Mask image.Rectangle
	// Pen is the origin of the outline from the top left of the mask. Mask.Min
	// plus Pen is the glyph's origin: its x is cut to a subpixel bin and its
	// y to a whole pixel. It is zero when Mask is empty.
	Pen fixed.Point26_6
}

// OutlineOp is what an OutlineSegment does.
type OutlineOp uint8

// The outline operations. A contour starts with OutlineMove and is closed by
// whoever fills it.
const (
	// OutlineMove starts a contour at Args[0].
	OutlineMove OutlineOp = iota
	// OutlineLine is a straight line to Args[0].
	OutlineLine
	// OutlineQuad is a quadratic curve with the control point Args[0] to
	// Args[1].
	OutlineQuad
	// OutlineCube is a cubic curve with the control points Args[0] and
	// Args[1] to Args[2].
	OutlineCube
)

// OutlineSegment is one step of a glyph's outline: x and y pairs in pixels from
// the glyph's origin, y down. The points its operation does not use are zero.
// It is not a render.Segment, whose curves are all cubic: a quadratic curve
// stays one here, because raising it to a cubic changes how it is flattened and
// so the coverage of the pixels along it.
type OutlineSegment struct {
	Op   OutlineOp
	Args [3][2]float32
}

// outlineOps is each operation of go-text as ours, with the points it uses.
var outlineOps = [...]struct {
	op     OutlineOp
	points int
}{
	opentype.SegmentOpMoveTo: {OutlineMove, 1},
	opentype.SegmentOpLineTo: {OutlineLine, 1},
	opentype.SegmentOpQuadTo: {OutlineQuad, 2},
	opentype.SegmentOpCubeTo: {OutlineCube, 3},
}

// textLayout is what every glyph of one string at one size is placed with.
type textLayout struct {
	// size is the size cut to 1/64 px, which text is shaped at.
	size fixed.Int26_6
	// scale turns font units into pixels.
	scale float32
	// step is the width of a subpixel bin.
	step fixed.Int26_6
	// baseline is the y of every line's baseline from the top of the line box.
	baseline fixed.Int26_6
}

func (f *FontSource) layout(size float64) textLayout {
	// The bins and the baseline follow the size as asked for, the shaping and
	// the glyph boxes the size cut to 1/64 px.
	metrics := f.Metrics(size)
	fixedSize := fixed.Int26_6(size * 64)
	return textLayout{
		size:     fixedSize,
		scale:    f.scale(fixedSize),
		step:     64 / subpixelBins(metrics.Ascent+metrics.Descent),
		baseline: fixed.Int26_6(metrics.Ascent * 64),
	}
}

// scale turns font units into pixels at a size in 26.6.
func (f *FontSource) scale(size fixed.Int26_6) float32 {
	return float32(float64(size) / 64 / f.upem)
}

// subpixelBins is how many places across a pixel a glyph's origin is cut to:
// fewer for taller lines, where a part of a pixel shows less.
func subpixelBins(lineHeight float64) fixed.Int26_6 {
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

// AppendGlyphs appends to dst the glyphs of text drawn at size, line by line
// and in each line from left to right as they show, which is not the order of
// the text where it runs from right to left. As in text/v2, a line is shaped in
// chunks, each on its own, so a space at the edge of a right-to-left chunk may
// show on the other side of it than Unicode's bidi rules say.
//
// Every line starts at x 0 on the same baseline, the font's ascent below the
// top, which is how a text/v2 draw with no line spacing puts them. Glyphs are
// placed as Ebitengine's text/v2 places them, to the same subpixel: there are
// 8, 4, 2 or 1 places across a pixel as the line height (ascent plus descent)
// is below 20, below 40, below 80 or 80 px and more. There is no fallback
// font, and a tab is shaped as the font has it.
//
// A glyph's box is the font's own for that glyph. text/v2 differs for color
// glyphs, which it draws in color: this package gives the box and the outline
// of the plain glyph. It may also differ for a font with bitmap strikes, where
// the box is that of a strike, not always the one text/v2 picks, and so may not
// hold the outline.
//
// A size that is not a positive finite number appends nothing, and so does a
// font that makes the shaper panic.
func (f *FontSource) AppendGlyphs(dst []Glyph, text string, size float64) (glyphs []Glyph) {
	if !validSize(size) {
		return dst
	}
	layout := f.layout(size)
	f.mutex.Lock()
	defer f.mutex.Unlock()
	defer func() {
		if recovered := recover(); recovered != nil {
			slog.Debug("text: no glyphs, the font made the shaper panic", "reason", recovered)
			glyphs = dst
		}
	}()
	glyphs = dst
	for text != "" {
		line, rest := splitLine(text)
		glyphs = f.appendLine(glyphs, line, layout)
		text = rest
	}
	return glyphs
}

// span is one chunk of a line, in bytes, with its bidi level.
type span struct {
	start, end int
	level      bidi.Level
}

// appendLine appends the glyphs of one line. The pen runs through the chunks in
// the order they show. Callers hold f.mutex.
func (f *FontSource) appendLine(dst []Glyph, line string, layout textLayout) []Glyph {
	f.cuts = appendCuts(f.cuts[:0], line, &f.paragraph)
	f.spans = f.spans[:0]
	start := 0
	for _, cut := range f.cuts {
		if cut.end > start {
			f.spans = append(f.spans, span{start: start, end: cut.end, level: cut.level})
		}
		start = cut.end
	}
	reorderVisually(f.spans, func(chunk span) bidi.Level { return chunk.level })
	pen := fixed.Point26_6{Y: layout.baseline}
	for _, chunk := range f.spans {
		for _, run := range f.visualRuns(line[chunk.start:chunk.end], layout.size) {
			for _, shaped := range f.shaper.ShapeNoExtents(run.input).Glyphs {
				// The shaper's y grows up.
				origin := pen.Add(fixed.Point26_6{X: shaped.XOffset, Y: -shaped.YOffset})
				dst = append(dst, f.place(GlyphID(shaped.GlyphID), origin, layout))
				pen.X += shaped.Advance
			}
		}
	}
	return dst
}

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
		for index+1 < levels.NumRuns() && levels.Run(index).End <= f.runs[i].input.RunStart {
			index++
		}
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
		if level%2 == 1 {
			lowestOdd = min(lowestOdd, level)
		}
	}
	for level := highest; level >= lowestOdd; level-- {
		start := 0
		for i := 0; i <= len(items); i++ {
			if i < len(items) && levelOf(items[i]) >= level {
				continue
			}
			slices.Reverse(items[start:i])
			start = i + 1
		}
	}
}

// place is the glyph with its origin at origin, from the top left of the line
// box. The origin's x is cut to a subpixel bin toward zero, not downward, and
// its y to a whole pixel downward. Callers hold f.mutex: asking for extents
// fills the face's cache.
func (f *FontSource) place(id GlyphID, origin fixed.Point26_6, layout textLayout) Glyph {
	extents, ok := f.face.GlyphExtents(font.GID(id))
	if !ok {
		return Glyph{ID: id}
	}
	box, ok := glyphBox(extents, layout.scale)
	if !ok {
		return Glyph{ID: id}
	}
	origin.X = origin.X / layout.step * layout.step
	origin.Y &^= 63
	corner := origin.Add(box.Min)
	subpixel := fixed.Point26_6{X: corner.X & 63, Y: corner.Y & 63}
	left, top := corner.X.Floor(), corner.Y.Floor()
	side := box.Max.Sub(box.Min)
	return Glyph{
		ID:   id,
		Mask: image.Rect(left, top, left+side.X.Ceil()+1, top+side.Y.Ceil()+1),
		Pen:  subpixel.Sub(box.Min),
	}
}

// glyphBox is the box of a glyph in pixels from its origin, y down, cut to
// 1/64 px toward zero. It reports false for an empty box and for one with a
// corner past maxGlyphCorner.
func glyphBox(extents font.GlyphExtents, scale float32) (fixed.Rectangle26_6, bool) {
	// The font's y grows up, and its height is negative: YBearing is the top.
	rightUnits := extents.XBearing + extents.Width
	bottomUnits := extents.YBearing + extents.Height
	left, top := extents.XBearing*scale, -extents.YBearing*scale
	right, bottom := rightUnits*scale, -bottomUnits*scale
	for _, corner := range [...]float32{left, top, right, bottom} {
		// False for a corner that is not a number, too.
		if !(math.Abs(float64(corner)) <= maxGlyphCorner) {
			return fixed.Rectangle26_6{}, false
		}
	}
	box := fixed.Rectangle26_6{
		Min: fixed.Point26_6{X: fixed.Int26_6(left * 64), Y: fixed.Int26_6(top * 64)},
		Max: fixed.Point26_6{X: fixed.Int26_6(right * 64), Y: fixed.Int26_6(bottom * 64)},
	}
	if box.Empty() {
		return fixed.Rectangle26_6{}, false
	}
	return box, true
}

// AppendOutline appends to dst the outline of glyph id at size. For a Glyph
// that AppendGlyphs gave for the same size, moving it by Pen puts it in the
// mask. The outline is the plain one, also for a color, SVG or bitmap glyph.
//
// Nothing is appended for a glyph without an outline, for a number the font has
// no glyph for, for a size that is not a positive finite number, for an outline
// of more than 65536 segments or with a point that is not finite, for a
// composite glyph that would take go-text more than a work budget to expand
// (see maxOutlineWork), and for a font that makes the parser panic.
func (f *FontSource) AppendOutline(dst []OutlineSegment, id GlyphID, size float64) (outline []OutlineSegment) {
	// go-text numbers glyphs in 16 bits: a larger number would wrap.
	if !validSize(size) || id > math.MaxUint16 {
		return dst
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	defer func() {
		if recovered := recover(); recovered != nil {
			slog.Debug("text: no outline, the font made the parser panic", "glyph", id, "reason", recovered)
			outline = dst
		}
	}()
	if _, over := f.overBudget[font.GID(id)]; over {
		return dst
	}
	data, ok := f.face.GlyphDataOutline(font.GID(id))
	if !ok {
		return dst
	}
	return appendScaled(dst, data.Segments, f.scale(fixed.Int26_6(size*64)))
}

// appendScaled appends segments, which are in font units with y up, in pixels
// with y down. It appends nothing if there are more than maxOutlineSegments or
// a point is not finite.
func appendScaled(dst []OutlineSegment, segments []font.Segment, scale float32) []OutlineSegment {
	if len(segments) > maxOutlineSegments {
		return dst
	}
	result := slices.Grow(dst, len(segments))
	for _, segment := range segments {
		kind := outlineOps[segment.Op]
		scaled := OutlineSegment{Op: kind.op}
		for i, point := range segment.Args[:kind.points] {
			x, y := point.X*scale, point.Y*-scale
			if !finite(x) || !finite(y) {
				return dst
			}
			scaled.Args[i] = [2]float32{x, y}
		}
		result = append(result, scaled)
	}
	return result
}

func finite(value float32) bool {
	return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0)
}
