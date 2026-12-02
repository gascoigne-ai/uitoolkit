package wgpurender

import (
	"image/color"
	"unsafe"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// shape is what the fragment shader tests a sample against.
type shape uint8

// The shapes, as numbered in shaders/geometry.wgsl.
const (
	shapeRect shape = iota
	// shapeFrame is the border of a StrokeRect: a rectangle less its inside.
	shapeFrame
	// shapeLine is a segment with a width and butt caps.
	shapeLine
	// shapeRoundFill is a rectangle with some of its corners rounded.
	shapeRoundFill
	// shapeRing is a rounded outline: a shapeRoundFill less the one inside it.
	shapeRing
	// The shapes of programPicture, as numbered in shaders/pictures.wgsl. Each
	// covers the pixels whose centres its box holds.
	// shapeImage is a texture scaled into the box.
	shapeImage
	// shapeMask is the color through the alpha of a texture, a texel a pixel.
	shapeMask
	// shapePathMask is the color times the coverage of a path mask, a texel a
	// pixel.
	shapePathMask
	// shapeGlyph is the color times the coverage in a slot of an atlas page, a
	// texel a pixel; params are the slot's left, top, width and height.
	shapeGlyph
)

// aaRule is how a pixel is covered. The goldens hold Ebitengine's
// anti-aliasing, which differs between its calls, so for square shapes and
// lines the shader repeats where the reference samples each one and how it
// rounds what it finds. Rounded shapes alone take an ideal coverage (aaSDF).
type aaRule uint8

// The rules, as numbered in shaders/geometry.wgsl.
const (
	// aaCentre is one sample at the pixel centre.
	aaCentre aaRule = iota
	// aaVector8 is vector.FillPath: the eight sample points of D3D11's
	// standard pattern, and the color times the covered eighths.
	aaVector8
	// aaTriangles4 is DrawTriangles with AntiAlias: four samples a quarter
	// pixel from the centre, each color stored in 8 bits before the average.
	aaTriangles4
	// aaSDF covers a rounded shape by the signed distance of the pixel centre
	// from its outline: all of a pixel half a pixel inside, none of one half a
	// pixel outside. The reference does not draw it so.
	aaSDF
)

// shapeKind packs a shape, its aaRule, the rounded corners and whether the
// color is a gradient into the one word the shader reads.
type shapeKind uint32

func kindOf(of shape, rule aaRule, corners render.Corners, gradient bool) shapeKind {
	packed := shapeKind(of) | shapeKind(rule)<<8 | shapeKind(corners)<<16
	if gradient {
		packed |= 1 << 24
	}
	return packed
}

func (kind shapeKind) shape() shape            { return shape(kind) }
func (kind shapeKind) aa() aaRule              { return aaRule(kind >> 8) }
func (kind shapeKind) corners() render.Corners { return render.Corners(kind >> 16) }
func (kind shapeKind) gradient() bool          { return kind>>24 != 0 }

// instance is one shape as the vertex buffer holds it, stepped once an
// instance; instanceAttributes names the offsets for the pipeline.
type instance struct {
	// quad is the whole-pixel rectangle that is shaded, in normalised device
	// coordinates: left, top, right, bottom.
	quad [4]float32
	// box is the shape's rectangle in device pixels, which a gradient spans. A
	// line has its first two corners here and the other two in params.
	box [4]float32
	// params are, of the other shapes: the radius of the rounded corners,
	// nothing, the width of the edges of a frame or a ring, and nothing. Of a
	// shapeImage they are the texels a pixel across and down, and its
	// render.Filter.
	params [4]float32
	// top and bottom are premultiplied colors, red in the lowest byte.
	top, bottom uint32
	kind        shapeKind
	_           uint32
}

const instanceSize = int(unsafe.Sizeof(instance{}))

// instanceBytes is instances as the buffer takes them; the platforms of the
// library are little-endian. The slice shares the memory of instances.
func instanceBytes(instances []instance) []byte {
	if len(instances) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(&instances[0])), len(instances)*instanceSize)
}

// packColor keeps the channels as they are: they are premultiplied already.
func packColor(clr color.RGBA) uint32 {
	return uint32(clr.R) | uint32(clr.G)<<8 | uint32(clr.B)<<16 | uint32(clr.A)<<24
}
