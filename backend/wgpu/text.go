// Text: the glyphs internal/text shapes, each drawn as its mask in the atlas, or
// as a path when it has none.

package wgpurender

import (
	"image/color"
	"slices"
	"strings"

	"github.com/gascoigne-ai/uitoolkit/internal/text"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// The bounds of the shaped lines that are kept.
const (
	maxCachedLines  = 1024
	maxCachedGlyphs = 64 << 10
	// maxCachedLineLength is the longest text, in bytes, that is kept.
	maxCachedLineLength = 4 << 10
	// maxTextSize is the largest size internal/text draws at.
	maxTextSize = 1 << 16
)

// lineKey is all that the glyphs of a text are shaped from.
type lineKey struct {
	source *text.FontSource
	size   float64
	text   string
}

// lineCache keeps the glyphs of texts drawn: shaping is the slow part of a
// text, and a program draws most of its labels again every frame, each twice
// (core.Ctx.Text). It is looked up once for each DrawText, so it is a map, and
// it is dropped whole when it is full. Shaping each call was rejected (the
// reference keeps what it shaped too), and so was an order of use: more code,
// and no thrash was measured. Revisit when a steady state drops it more than
// once a second.
type lineCache struct {
	lines map[lineKey][]text.Glyph
	// glyphs counts those of all lines.
	glyphs int
}

// shaped is the glyphs of content, which the caller does not change.
func (cache *lineCache) shaped(source *text.FontSource, size float64, content string) []text.Glyph {
	key := lineKey{source, size, content}
	if kept, ok := cache.lines[key]; ok {
		return kept
	}
	glyphs := source.AppendGlyphs(nil, content, size)
	if len(content) > maxCachedLineLength || len(glyphs) > maxCachedGlyphs {
		return glyphs
	}
	if len(cache.lines) >= maxCachedLines || cache.glyphs+len(glyphs) > maxCachedGlyphs {
		cache.drop()
	}
	if cache.lines == nil {
		cache.lines = map[lineKey][]text.Glyph{}
	}
	// The text may be a part of a far longer one, which a key would keep.
	key.text = strings.Clone(content)
	glyphs = slices.Clip(glyphs)
	cache.lines[key] = glyphs
	cache.glyphs += len(glyphs)
	return glyphs
}

func (cache *lineCache) drop() {
	clear(cache.lines)
	cache.glyphs = 0
}

// DrawText implements render.Canvas, as the reference does: every line of a
// text starts at left on one baseline, the font's ascent below top, each
// glyph's mask lies where text/v2 puts it, and the color is laid once through each. A color, bitmap or
// SVG glyph is drawn as its plain outline in the color of the call, and there
// is no fallback font. A size that is not a number above 0 and at most 65536
// draws nothing.
//
// A glyph is cut to the clip by the box of its mask before its outline is
// looked at. A glyph whose outline does not fit that box (a font with bitmap
// strikes may give such a box) is drawn whole as a path when the box reaches
// into the clip, and not at all when it does not.
func (c *canvas) DrawText(face render.Face, content string, left, top float64, clr color.RGBA) {
	c.use()
	source, ok := face.Source.(*text.FontSource)
	if !ok {
		panic("wgpurender: font source from another renderer")
	}
	// A size that is not a number would make keys that never match themselves.
	if clr == (color.RGBA{}) || c.device.lost || !(face.Size > 0 && face.Size <= maxTextSize) {
		return
	}
	for _, glyph := range c.device.lines.shaped(source, face.Size, content) {
		c.drawGlyph(source, face.Size, glyph, left, top, clr)
	}
}

// drawGlyph draws one glyph of a text whose line box has its top left at left,
// top.
func (c *canvas) drawGlyph(source *text.FontSource, size float64, glyph text.Glyph, left, top float64, clr color.RGBA) {
	if glyph.Mask.Empty() || c.device.lost {
		return
	}
	sides := glyph.Mask.Size()
	// Where the reference draws the glyph's image, which is where DrawMask
	// would draw the mask.
	box := pictureBox(left+float64(glyph.Mask.Min.X), top+float64(glyph.Mask.Min.Y), float64(sides.X), float64(sides.Y))
	planned := pictured(shapeGlyph, box, [4]float32{}, clr)
	// Before the glyph is looked up: a long line is mostly outside the clip.
	if _, shown := quadOf(boundsOf(planned), c.clip, c.target.size); !shown {
		return
	}
	slot, ok := c.device.slotOf(glyphKey{source: source, size: size, id: glyph.ID, pen: glyph.Pen}, sides)
	if !ok {
		return
	}
	switch slot.kind {
	case slotAtlas:
		planned.params = [4]float32{float32(slot.at.Min.X), float32(slot.at.Min.Y), float32(slot.at.Dx()), float32(slot.at.Dy())}
		c.recordFrom(planned, true, &slot.page.source)
	case slotPath:
		c.drawGlyphPath(source, size, glyph, left, top, clr)
	}
}

// drawGlyphPath fills the outline of a glyph as a path, which covers a pixel by
// its area and places the outline to a 64th of a pixel, unlike the reference.
// The mask of a path is cut to the clip, whatever the size of the glyph.
func (c *canvas) drawGlyphPath(source *text.FontSource, size float64, glyph text.Glyph, left, top float64, clr color.RGBA) {
	outline := source.AppendOutline(c.device.outline[:0], glyph.ID, size)
	c.device.outline = outline[:0]
	originX := left + float64(glyph.Mask.Min.X) + float64(glyph.Pen.X)/64
	originY := top + float64(glyph.Mask.Min.Y) + float64(glyph.Pen.Y)/64
	c.drawPath(outlinePath(outline, originX, originY), nil, clr)
}

// outlinePath is an outline moved to originX, originY. A path has no quadratic
// curve, so each is raised to the cubic that is the same curve.
func outlinePath(outline []text.OutlineSegment, originX, originY float64) *render.Path {
	path := &render.Path{}
	var pen [2]float64
	for _, segment := range outline {
		var at [3][2]float64
		for i, one := range segment.Args {
			at[i] = [2]float64{originX + float64(one[0]), originY + float64(one[1])}
		}
		x := func(i int) float32 { return float32(at[i][0]) }
		y := func(i int) float32 { return float32(at[i][1]) }
		switch segment.Op {
		case text.OutlineMove:
			path.MoveTo(x(0), y(0))
			pen = at[0]
		case text.OutlineLine:
			path.LineTo(x(0), y(0))
			pen = at[0]
		case text.OutlineQuad:
			control, end := at[0], at[1]
			towards := func(from [2]float64) (float32, float32) {
				return float32(from[0] + (control[0]-from[0])*2/3), float32(from[1] + (control[1]-from[1])*2/3)
			}
			x1, y1 := towards(pen)
			x2, y2 := towards(end)
			path.CubicTo(x1, y1, x2, y2, x(1), y(1))
			pen = end
		case text.OutlineCube:
			path.CubicTo(x(0), y(0), x(1), y(1), x(2), y(2))
			pen = at[2]
		}
	}
	return path
}
