package text

import (
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/font/opentype/tables"
)

// go-text expands the components of a composite glyph without a bound that
// counts work: it stops only at a depth and at a loop on the current path, so
// glyphs of F components each, nested 20 deep, cost F^20 calls before
// AppendOutline sees a single segment, and the cap on segments comes too late.
// The font file is untrusted, so the work is estimated from the glyf table
// first and a glyph over the budget has no outline.
const (
	// maxCompositeLevels is the levels go-text expands: its
	// maxCompositeNesting (20) plus the top one.
	// TestCompositeNestingStopsAtTwentyLevels pins the 20 against the library.
	maxCompositeLevels = 21
	// maxOutlineWork is the most work one outline may cost. A unit is a glyph
	// visited (each component reference, missing glyph and empty glyph is a
	// visit) or a point. An outline under maxOutlineSegments has at most about
	// 2*65536 points, and real composites visit fewer than 100 glyphs, so
	// nothing a font draws is over it.
	maxOutlineWork = 1 << 18
)

// loadGlyf is the glyf table of a font as go-text's font.NewFont reads it,
// with the same calls, so the estimate and the expansion see one table. It is
// nil when the font has no usable glyf and loca.
func loadGlyf(loader *opentype.Loader) tables.Glyf {
	head, _, err := font.LoadHeadTable(loader, nil)
	if err != nil {
		return nil
	}
	rawMaxp, err := loader.RawTable(opentype.MustNewTag("maxp"))
	if err != nil {
		return nil
	}
	maxp, _, err := tables.ParseMaxp(rawMaxp)
	if err != nil {
		return nil
	}
	rawGlyf, _ := loader.RawTable(opentype.MustNewTag("glyf"))
	rawLoca, _ := loader.RawTable(opentype.MustNewTag("loca"))
	loca, err := tables.ParseLoca(rawLoca, int(maxp.NumGlyphs), head.IndexToLocFormat == 1)
	if err != nil {
		return nil // ParseGlyf panics on an empty loca
	}
	glyf, _ := tables.ParseGlyf(rawGlyf, loca)
	return glyf
}

// outlineWork is the glyphs of glyf whose expansion costs more than
// maxOutlineWork, or nil when there are none.
func outlineWork(glyf tables.Glyf) map[font.GID]struct{} {
	var over map[font.GID]struct{}
	for glyph, cost := range outlineCosts(glyf) {
		if cost <= maxOutlineWork {
			continue
		}
		if over == nil {
			over = make(map[font.GID]struct{})
		}
		over[font.GID(glyph)] = struct{}{}
	}
	return over
}

// outlineCosts is for each glyph of glyf the work go-text does to expand it,
// at most maxOutlineWork+1, as an upper bound: it does not stop at a loop on
// the path as go-text does, so a glyph that refers to itself costs more than
// go-text spends. It goes level by level from the deepest up, so it takes
// maxCompositeLevels passes over the table whatever the glyphs refer to.
func outlineCosts(glyf tables.Glyf) []uint32 {
	if len(glyf) == 0 {
		return nil
	}
	// Past the last level go-text visits a glyph and adds no points.
	below := make([]uint32, len(glyf))
	for glyph := range below {
		below[glyph] = 1
	}
	level := make([]uint32, len(glyf))
	for range maxCompositeLevels {
		for glyph := range glyf {
			level[glyph] = glyphWork(glyf[glyph], below)
		}
		below, level = level, below
	}
	return below
}

// glyphWork is the cost of one glyph, given the costs of the glyphs one level
// down. A component that is no glyph of the font costs one visit.
func glyphWork(glyph tables.Glyph, below []uint32) uint32 {
	switch data := glyph.Data.(type) {
	case tables.SimpleGlyph:
		return addWork(1, uint32(len(data.Points)))
	case tables.CompositeGlyph:
		cost := addWork(1, uint32(len(data.Glyphs)))
		for _, component := range data.Glyphs {
			componentCost := uint32(1)
			if int(component.GlyphIndex) < len(below) {
				componentCost = below[component.GlyphIndex]
			}
			cost = addWork(cost, componentCost)
		}
		return cost
	}
	return 1
}

// addWork adds two costs, stopping at maxOutlineWork+1: from there the exact
// number does not matter and the sum cannot wrap.
func addWork(left, right uint32) uint32 {
	return min(left+right, maxOutlineWork+1)
}
