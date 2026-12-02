package text

import (
	"bytes"
	"encoding/binary"
	"slices"
)

// hostileLeaf is what the deepest glyph of a hostileFont is.
type hostileLeaf int

const (
	// leafTriangle is a simple glyph of one contour and 4 segments.
	leafTriangle hostileLeaf = iota
	// leafMissing is a composite whose one component is a glyph number past
	// the last glyph.
	leafMissing
	// leafEmpty is a glyph with a zero-length loca entry.
	leafEmpty
)

// hostileFont builds a font file whose glyph depth is a composite of fanout
// copies of glyph depth-1, down to glyph 0, the leaf. It is the shape that
// makes go-text expand a glyph fanout^depth times: the font is built here
// because no font file of a real tool does it.
func hostileFont(depth, fanout int, leaf hostileLeaf) []byte {
	glyphCount := depth + 1
	glyphs := make([][]byte, glyphCount)
	switch leaf {
	case leafTriangle:
		glyphs[0] = triangleGlyph()
	case leafMissing:
		glyphs[0] = compositeGlyph(1, glyphCount)
	case leafEmpty:
	}
	for glyph := 1; glyph < glyphCount; glyph++ {
		glyphs[glyph] = compositeGlyph(fanout, glyph-1)
	}
	return sfnt(map[string][]byte{
		"cmap": cmapTable(rune('A'), glyphCount-1),
		"glyf": bytes.Join(glyphs, nil),
		"head": headTable(),
		"hhea": hheaTable(),
		"hmtx": hmtxTable(glyphCount),
		"loca": locaTable(glyphs),
		"maxp": append(be32(0x00005000), be16(glyphCount)...),
	})
}

func be16(values ...int) []byte {
	var out []byte
	for _, value := range values {
		out = binary.BigEndian.AppendUint16(out, uint16(value))
	}
	return out
}

func be32(value uint32) []byte { return binary.BigEndian.AppendUint32(nil, value) }

func glyphHeader(contours int) []byte { return be16(contours, 0, 0, 100, 100) }

func triangleGlyph() []byte {
	glyph := glyphHeader(1)
	glyph = append(glyph, be16(2, 0)...) // last point of the contour, no instructions
	glyph = append(glyph, 0x01, 0x01, 0x01)
	glyph = append(glyph, be16(0, 100, -50)...) // x deltas
	glyph = append(glyph, be16(0, 0, 100)...)   // y deltas
	return pad4(glyph)
}

// compositeGlyph is count components, each of glyph target, moved by 0, 0.
func compositeGlyph(count, target int) []byte {
	const (
		argsAreWords = 0x0001
		argsAreXY    = 0x0002
		moreParts    = 0x0020
	)
	glyph := glyphHeader(-1)
	for part := range count {
		flags := argsAreWords | argsAreXY
		if part < count-1 {
			flags |= moreParts
		}
		glyph = append(glyph, be16(flags, target, 0, 0)...)
	}
	return pad4(glyph)
}

func pad4(data []byte) []byte {
	for len(data)%4 != 0 {
		data = append(data, 0)
	}
	return data
}

func headTable() []byte {
	head := be32(0x00010000)                 // version
	head = append(head, be32(0)...)          // revision
	head = append(head, be32(0)...)          // checksum adjustment
	head = append(head, be32(0x5F0F3CF5)...) // magic
	head = append(head, be16(0, 1000)...)    // flags, units per em
	head = append(head, make([]byte, 16)...) // created, modified
	head = append(head, be16(0, 0, 100, 100)...)
	head = append(head, be16(0, 8, 2)...) // mac style, smallest size, direction
	head = append(head, be16(1, 0)...)    // long loca, glyph data format
	return head
}

func hheaTable() []byte {
	hhea := be32(0x00010000)
	hhea = append(hhea, be16(800, -200, 0, 1000, 0, 0, 100)...)
	hhea = append(hhea, be16(1, 0, 0)...)
	hhea = append(hhea, make([]byte, 8)...)
	return append(hhea, be16(0, 1)...) // data format, one long metric
}

func hmtxTable(glyphCount int) []byte {
	hmtx := be16(500, 0) // the one long metric
	return append(hmtx, make([]byte, 2*(glyphCount-1))...)
}

func locaTable(glyphs [][]byte) []byte {
	var loca []byte
	offset := 0
	for _, glyph := range glyphs {
		loca = append(loca, be32(uint32(offset))...)
		offset += len(glyph)
	}
	return append(loca, be32(uint32(offset))...)
}

// cmapTable maps one character to one glyph: a (3, 1) table of format 4.
func cmapTable(char rune, glyph int) []byte {
	const segments = 2
	subtable := be16(4, 0, 0, segments*2, 4, 1, 0)
	subtable = append(subtable, be16(int(char), 0xFFFF)...) // end codes
	subtable = append(subtable, be16(0)...)                 // reserved
	subtable = append(subtable, be16(int(char), 0xFFFF)...) // start codes
	subtable = append(subtable, be16(glyph-int(char), 1)...)
	subtable = append(subtable, be16(0, 0)...) // range offsets
	binary.BigEndian.PutUint16(subtable[2:], uint16(len(subtable)))
	cmap := be16(0, 1, 3, 1)
	cmap = append(cmap, be32(12)...)
	return append(cmap, subtable...)
}

// sfnt puts tables, sorted by tag, into a TrueType file.
func sfnt(tables map[string][]byte) []byte {
	tags := make([]string, 0, len(tables))
	for tag := range tables {
		tags = append(tags, tag)
	}
	slices.Sort(tags)
	out := be32(0x00010000)
	out = append(out, be16(len(tags), 0, 0, 0)...)
	offset := 12 + 16*len(tags)
	var body []byte
	for _, tag := range tags {
		table := pad4(slices.Clone(tables[tag]))
		var sum uint32
		for i := 0; i < len(table); i += 4 {
			sum += binary.BigEndian.Uint32(table[i:])
		}
		out = append(out, tag...)
		out = append(out, be32(sum)...)
		out = append(out, be32(uint32(offset+len(body)))...)
		out = append(out, be32(uint32(len(tables[tag])))...)
		body = append(body, table...)
	}
	return append(out, body...)
}
