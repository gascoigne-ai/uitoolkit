// The glyph atlas: the masks of glyphs (internal/glyphmask), kept in pages of
// one byte a texel that instances of shapeGlyph sample.

package wgpurender

import (
	"image"
	"log/slog"
	"maps"
	"slices"

	"golang.org/x/image/math/fixed"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/internal/text"
)

// The bounds of the atlas.
const (
	// pageSide is both sides of a page, in texels: 1 MiB each.
	pageSide     = 1024
	maxKeptPages = 4
	// maxOverflowTexels bounds the pages made past the kept ones in one epoch.
	// A glyph past it is not drawn.
	maxOverflowTexels = 16 << 20
	// shelfStep is what the height of a shelf is a multiple of, so that glyphs
	// of nearly one height share a shelf.
	shelfStep = 4
	// maxUnplacedSlots bounds the slots that lie on no page: eviction, which
	// drops the slots of a page, never reaches them.
	maxUnplacedSlots = 4096
)

// glyphKey is what a mask is made of. Neither the color nor where the text is
// drawn is part of it. There is no scale: a canvas is given device pixels, so
// the size has it already.
type glyphKey struct {
	source *text.FontSource
	size   float64
	id     text.GlyphID
	// pen is where the outline lies in the mask. It holds the subpixel bin; the
	// size of the mask and the rest of the pen follow from the other fields.
	pen fixed.Point26_6
}

// slotKind is how a glyph is drawn.
type slotKind uint8

const (
	// slotAtlas is a mask on a page.
	slotAtlas slotKind = iota
	// slotNoInk is a glyph with a box and no outline, which draws nothing.
	slotNoInk
	// slotPath is a glyph drawn as a path: its mask would be past
	// glyphmask.MaxSide, or its outline does not fit it.
	slotPath
)

// glyphSlot is what is known of a glyph. page and at, the texels of its mask,
// are set for slotAtlas alone.
type glyphSlot struct {
	kind slotKind
	page *atlasPage
	at   image.Rectangle
}

// pageKind is whether a page stays when its epoch ends.
type pageKind uint8

const (
	pageKept pageKind = iota
	// pageOverflow is a page made because every kept one was in use. It is
	// released when its epoch ends.
	pageOverflow
)

// shelf is a row of a page that masks no taller than it are laid on from the
// left; used is how much of its width is taken.
type shelf struct{ top, height, used int }

// atlasPage is a texture of masks.
type atlasPage struct {
	gone   release
	source source
	// shelves lie under one another from the top, none over another.
	shelves []shelf
	// lastUsed is the epoch in which a glyph of the page was last drawn. A page
	// of the current epoch is never reset or released.
	lastUsed uint64
	// emptied is the epoch in which the page was made or last emptied.
	emptied uint64
	kind    pageKind
}

// empty gives back all the room of a page. The caller has seen that no
// recorded pass names it.
func (atlas *glyphAtlas) empty(page *atlasPage) {
	atlas.forget(func(held *atlasPage) bool { return held == page })
	page.shelves = page.shelves[:0]
	page.emptied = atlas.epoch
}

// place takes room for a mask of size on the first shelf of its height that has
// room, or on a new shelf under the last one.
func (page *atlasPage) place(size image.Point) (image.Rectangle, bool) {
	height := (size.Y + shelfStep - 1) / shelfStep * shelfStep
	if size.X > pageSide || height > pageSide {
		return image.Rectangle{}, false
	}
	bottom := 0
	for i := range page.shelves {
		row := &page.shelves[i]
		bottom = row.top + row.height
		if row.height == height && row.used+size.X <= pageSide {
			at := image.Rectangle{Max: size}.Add(image.Pt(row.used, row.top))
			row.used += size.X
			return at, true
		}
	}
	if bottom+height > pageSide {
		return image.Rectangle{}, false
	}
	page.shelves = append(page.shelves, shelf{top: bottom, height: height, used: size.X})
	return image.Rectangle{Max: size}.Add(image.Pt(0, bottom)), true
}

// glyphAtlas is the masks of the glyphs drawn, owned by the Device. Nothing of
// it outlives the process.
//
// A mask is found by a lookup for each glyph of each DrawText, thousands a
// frame, so the slots are a map, which is their only index. Room is given back
// a whole page at a time, to the page whose last use is the oldest: a shelf
// packer cannot use one free hole again, which an order of use over single
// glyphs would need; that, with a skyline or a guillotine packer, was rejected
// as more code for no measured gain. Revisit when a steady state evicts a page
// more than once a minute: then cut a page into plots of 256 texels and evict
// those.
//
// The pages are a slice, searched on a miss: there are at most maxKeptPages,
// and the overflow ones of one epoch. Growing one texture by copying was
// rejected, for it needs a copy in the middle of a frame, and so was emptying
// the whole atlas when full, which a frame that needs more than it holds would
// do over and over. Revisit when a steady state makes any overflow page. The
// shelves of a page are a slice too, first fit by height; a skyline packer is
// worth a look when a page is under 60% used as it is evicted.
//
// A write to a texture takes place before the next submit, so an epoch pins what
// it drew with: a page used in it is not written over where a glyph lies. An
// epoch ends with a submit that leaves no pass recorded and none in an encoder
// of a host that may not be submitted: after End, the next Begin ends it.
type glyphAtlas struct {
	slots map[glyphKey]glyphSlot
	pages []*atlasPage
	epoch uint64
	// unplaced counts the slots that lie on no page, to bound them.
	unplaced int
	// dropped counts the glyphs that found no room and were not drawn.
	dropped int
}

// keep holds what is known of a glyph.
func (atlas *glyphAtlas) keep(key glyphKey, slot glyphSlot) {
	if atlas.slots == nil {
		atlas.slots = map[glyphKey]glyphSlot{}
	}
	if slot.kind != slotAtlas {
		if atlas.unplaced >= maxUnplacedSlots {
			maps.DeleteFunc(atlas.slots, func(_ glyphKey, held glyphSlot) bool { return held.kind != slotAtlas })
			atlas.unplaced = 0
		}
		atlas.unplaced++
	}
	atlas.slots[key] = slot
}

// pagesOf counts the pages of a kind.
func (atlas *glyphAtlas) pagesOf(kind pageKind) int {
	count := 0
	for _, page := range atlas.pages {
		if page.kind == kind {
			count++
		}
	}
	return count
}

// forget drops the slots of the pages that gone reports.
func (atlas *glyphAtlas) forget(gone func(*atlasPage) bool) {
	maps.DeleteFunc(atlas.slots, func(_ glyphKey, held glyphSlot) bool { return held.page != nil && gone(held.page) })
}

// endEpoch is called when no recorded pass is left that names a page. It
// returns what the overflow pages hold, to be released.
//
// An epoch that needed overflow also empties one kept page, the one emptied the
// longest ago. When each frame draws a glyph of every page, no page is ever
// idle to be evicted, and a glyph that found no room would go to an overflow
// page, to be made anew, in every frame from then on. With one page empty the
// next epoch packs what it draws there: after a few such epochs the glyphs of a
// frame that fit in the kept pages are all in them.
func (atlas *glyphAtlas) endEpoch() []release {
	atlas.epoch++
	if atlas.pagesOf(pageOverflow) == 0 {
		return nil
	}
	var stalest *atlasPage
	for _, page := range atlas.pages {
		if page.kind == pageKept && (stalest == nil || page.emptied < stalest.emptied) {
			stalest = page
		}
	}
	atlas.empty(stalest)
	var gone []release
	atlas.forget(func(page *atlasPage) bool { return page.kind == pageOverflow })
	atlas.pages = slices.DeleteFunc(atlas.pages, func(page *atlasPage) bool {
		if page.kind != pageOverflow {
			return false
		}
		gone = append(gone, page.gone)
		return true
	})
	return gone
}

// idlest is the kept page whose last use is the oldest, of those the current
// epoch has not used; nil when it has used them all.
func (atlas *glyphAtlas) idlest() *atlasPage {
	var found *atlasPage
	for _, page := range atlas.pages {
		if page.kind == pageKept && page.lastUsed < atlas.epoch && (found == nil || page.lastUsed < found.lastUsed) {
			found = page
		}
	}
	return found
}

// drop empties the atlas and returns what its pages hold.
func (atlas *glyphAtlas) drop() []release {
	var dropped []release
	for _, page := range atlas.pages {
		dropped = append(dropped, page.gone)
	}
	atlas.pages, atlas.unplaced = nil, 0
	clear(atlas.slots)
	return dropped
}

// newPage makes an empty page. It reports false on a lost device.
func (device *Device) newPage(kind pageKind) (*atlasPage, bool) {
	gone, ok := device.newSampled(image.Pt(pageSide, pageSide), webgpu.TextureFormatR8Unorm)
	if !ok {
		return nil, false
	}
	page := &atlasPage{gone: gone, source: source{bind: gone.bind}, kind: kind, emptied: device.atlas.epoch}
	device.atlas.pages = append(device.atlas.pages, page)
	return page, true
}

// placeGlyph takes room for a mask of size, at most glyphmask.MaxSide a side:
// on a page that has it, else on a page that roomier gives. It reports false
// when there is no room to be had.
func (device *Device) placeGlyph(size image.Point) (*atlasPage, image.Rectangle, bool) {
	atlas := &device.atlas
	for _, page := range atlas.pages {
		if at, ok := page.place(size); ok {
			page.lastUsed = atlas.epoch
			return page, at, true
		}
	}
	page, ok := device.roomier()
	if !ok {
		return nil, image.Rectangle{}, false
	}
	page.lastUsed = atlas.epoch
	at, ok := page.place(size)
	return page, at, ok
}

// roomier is an empty page: a new kept one while there may be more, else the
// kept page idle the longest, emptied, and when this epoch has drawn with every
// one, an overflow page. It reports false on a lost device and when the epoch
// has all the overflow it may have.
func (device *Device) roomier() (*atlasPage, bool) {
	atlas := &device.atlas
	if atlas.pagesOf(pageKept) < maxKeptPages {
		return device.newPage(pageKept)
	}
	if page := atlas.idlest(); page != nil {
		atlas.empty(page)
		return page, true
	}
	if (atlas.pagesOf(pageOverflow)+1)*pageSide*pageSide > maxOverflowTexels {
		atlas.dropped++
		slog.Debug("wgpurender: a glyph is not drawn: the atlas and its overflow are full of glyphs drawn since the last submit")
		return nil, false
	}
	return device.newPage(pageOverflow)
}

// slotOf is what is known of a glyph whose mask is size pixels large, made and
// written to a page when it is not held. It reports false when the glyph cannot
// be drawn now.
func (device *Device) slotOf(key glyphKey, size image.Point) (glyphSlot, bool) {
	atlas := &device.atlas
	if held, ok := atlas.slots[key]; ok {
		if held.kind == slotAtlas {
			held.page.lastUsed = atlas.epoch
		}
		return held, true
	}
	outline := key.source.AppendOutline(device.outline[:0], key.id, key.size)
	device.outline = outline[:0]
	if len(outline) == 0 {
		atlas.keep(key, glyphSlot{kind: slotNoInk})
		return glyphSlot{kind: slotNoInk}, true
	}
	mask, fits := device.masks.Mask(outline, key.pen, size)
	if !fits {
		atlas.keep(key, glyphSlot{kind: slotPath})
		return glyphSlot{kind: slotPath}, true
	}
	page, at, ok := device.placeGlyph(size)
	if !ok {
		return glyphSlot{}, false
	}
	device.port.writeTexture(page.gone.texture, mask.Pix, mask.Stride, at)
	slot := glyphSlot{kind: slotAtlas, page: page, at: at}
	atlas.keep(key, slot)
	return slot, true
}
