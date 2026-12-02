package text

import (
	"image"
	"math"

	"github.com/go-text/typesetting/bidi"
	"github.com/go-text/typesetting/font"
	"golang.org/x/image/math/fixed"
)

// maxGlyphCorner is how far from the origin, in pixels, a corner of a glyph's
// box may be. A font file says how large its glyphs are, and it is untrusted.
// It keeps a side within 2^24 px, which 26.6 arithmetic holds.
const maxGlyphCorner = 1 << 23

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
	fixedSize := toFixed(size)
	return textLayout{
		size:     fixedSize,
		scale:    f.scale(fixedSize),
		step:     subpixelUnits / subpixelBins(metrics.Ascent+metrics.Descent),
		baseline: toFixed(metrics.Ascent),
	}
}

// scale turns font units into pixels at a size in 26.6.
func (f *FontSource) scale(size fixed.Int26_6) float32 {
	return float32(fromFixed(size) / f.upem)
}

// subpixelBins is how many places across a pixel a glyph's origin is cut to:
// fewer for taller lines, where a part of a pixel shows less.
func subpixelBins(lineHeight float64) fixed.Int26_6 {
	for _, tier := range subpixelTiers {
		if lineHeight < tier.below {
			return tier.bins
		}
	}
	return 1
}

// subpixelTiers is checked in order: text/v2 cuts a line shorter than below px
// to bins places across a pixel.
var subpixelTiers = [...]struct {
	below float64
	bins  fixed.Int26_6
}{{20, 8}, {40, 4}, {80, 2}}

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
	defer recoverFont("no glyphs, the font made the shaper panic", func() { glyphs = dst })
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
	origin.Y &^= subpixelMask
	corner := origin.Add(box.Min)
	subpixel := fixed.Point26_6{X: corner.X & subpixelMask, Y: corner.Y & subpixelMask}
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
		if !withinGlyphCorner(corner) {
			return fixed.Rectangle26_6{}, false
		}
	}
	box := fixed.Rectangle26_6{
		Min: fixed.Point26_6{X: toFixed(float64(left)), Y: toFixed(float64(top))},
		Max: fixed.Point26_6{X: toFixed(float64(right)), Y: toFixed(float64(bottom))},
	}
	if box.Empty() {
		return fixed.Rectangle26_6{}, false
	}
	return box, true
}

// withinGlyphCorner is false for a corner that is not a number, too: a
// comparison with NaN is false, so the test is written as "inside".
func withinGlyphCorner(corner float32) bool {
	return math.Abs(float64(corner)) <= maxGlyphCorner
}
