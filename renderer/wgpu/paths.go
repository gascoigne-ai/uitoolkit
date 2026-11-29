// Filled and stroked paths: the mask of a path's coverage (internal/pathmask),
// kept as a texture and drawn times the color of the call.

package wgpurender

import (
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"math"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/pathmask"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// The bounds of the path cache. A program draws the same few dozen icons every
// frame, so the cache is a map that is dropped whole when it is full: an order
// of use would cost code, and no thrash was measured. Revisit when a program in
// a steady state drops it more than once a minute, or finds under nine masks in
// ten.
const (
	maxMasks      = 256
	maxMaskTexels = 8 << 20
	// A mask past either of these is made for the one call and not kept, nor is
	// one whose key is past maxKeyBytes: a few would fill the cache.
	maxCachedSide   = 2048
	maxCachedTexels = 1 << 20
	maxKeyBytes     = 64 << 10
	// originLimit bounds the whole pixel a path is moved to the origin by, so
	// that any coordinate fits an int.
	originLimit = 1 << 20
)

var errDeviceLost = errors.New("the GPU device is lost")

// pathMask is the coverage of one path in a texture of one byte a texel.
type pathMask struct {
	source source
	// gone is what releasing the mask lets go.
	gone release
	// window is the pixels the texture covers, from the origin of the path.
	window image.Rectangle
}

// pathCache keeps masks by what they are made of, so that a path drawn again,
// in any color and moved by whole pixels, is not rasterised again.
type pathCache struct {
	masks  map[string]*pathMask
	texels int
	// key and local are the scratch of a call, so that a hit allocates nothing.
	key        []byte
	local      []render.Segment
	rasterizer pathmask.Rasterizer
}

// keep adds a mask, and returns what dropping the cache lets go when the mask
// did not fit in it.
func (cache *pathCache) keep(key []byte, made *pathMask) []release {
	var dropped []release
	texels := made.window.Dx() * made.window.Dy()
	if len(cache.masks) >= maxMasks || cache.texels+texels > maxMaskTexels {
		dropped = cache.drop()
	}
	if cache.masks == nil {
		cache.masks = map[string]*pathMask{}
	}
	cache.masks[string(key)] = made
	cache.texels += texels
	return dropped
}

// drop empties the cache and returns what its masks hold.
func (cache *pathCache) drop() []release {
	var dropped []release
	for _, kept := range cache.masks {
		dropped = append(dropped, kept.gone)
	}
	clear(cache.masks)
	cache.texels = 0
	return dropped
}

// pathPlan is a path moved next to the origin.
type pathPlan struct {
	// local is the finite contours of the path, less origin.
	local  []render.Segment
	origin image.Point
	// window holds every pixel the call may cover, from origin: the bounds of
	// the control points, grown by how far a stroke reaches, cut to the clip.
	window image.Rectangle
}

// coordinates is how many of a segment's Coords its verb uses.
func coordinates(verb render.Verb) int {
	switch verb {
	case render.VerbCubic:
		return 6
	case render.VerbClose:
		return 0
	}
	return 2
}

// reach is how far a stroke may cover from the line it follows: half the width,
// longer at a square cap and at a miter.
func reach(stroke *render.Stroke) float64 {
	if stroke == nil {
		return 0
	}
	times := 1.0
	if stroke.Cap == render.LineCapSquare {
		times = math.Sqrt2
	}
	// A limit that is not a number is no longer than any.
	if limit := float64(stroke.MiterLimit); stroke.Join == render.LineJoinMiter && limit > times {
		times = limit
	}
	return float64(stroke.Width) / 2 * times
}

// planPath moves the finite contours of segments, into scratch, by the whole
// pixel at the top left of their bounds. It reports false when the call can
// cover no pixel of clip.
func planPath(scratch, segments []render.Segment, stroke *render.Stroke, clip image.Rectangle) (pathPlan, bool) {
	plan := pathPlan{local: pathmask.AppendFinite(scratch, segments)}
	low, high := [2]float64{math.Inf(1), math.Inf(1)}, [2]float64{math.Inf(-1), math.Inf(-1)}
	for _, segment := range plan.local {
		for i := range coordinates(segment.Verb) {
			value := float64(segment.Coords[i])
			low[i%2], high[i%2] = min(low[i%2], value), max(high[i%2], value)
		}
	}
	far := reach(stroke)
	pixels := pathmask.PixelsOf(low[0]-far, low[1]-far, high[0]+far, high[1]+far, clip)
	if pixels.Empty() {
		return plan, false
	}
	var origin [2]float32
	for axis := range origin {
		origin[axis] = float32(math.Floor(min(max(low[axis], -originLimit), originLimit)))
	}
	for i := range plan.local {
		for j := range coordinates(plan.local[i].Verb) {
			plan.local[i].Coords[j] -= origin[j%2]
		}
	}
	plan.origin = image.Pt(int(origin[0]), int(origin[1]))
	plan.window = pixels.Sub(plan.origin)
	return plan, true
}

// appendKey appends all that a mask is made of: the moved segments, which hold
// the fraction of a pixel the path lies at, the stroke, and the window. The
// color is no part of it. Verbs say how many numbers follow them, and the byte
// after the last is no verb.
func appendKey(key []byte, plan pathPlan, stroke *render.Stroke) []byte {
	number := func(value float32) { key = binary.LittleEndian.AppendUint32(key, math.Float32bits(value)) }
	for _, segment := range plan.local {
		key = append(key, byte(segment.Verb))
		for _, value := range segment.Coords[:coordinates(segment.Verb)] {
			number(value)
		}
	}
	const endOfFill, endOfStroke = 0xfe, 0xff
	if stroke == nil {
		key = append(key, endOfFill)
	} else {
		key = append(key, endOfStroke, byte(stroke.Cap), byte(stroke.Join))
		number(stroke.Width)
		number(stroke.MiterLimit)
	}
	for _, edge := range [4]int{plan.window.Min.X, plan.window.Min.Y, plan.window.Max.X, plan.window.Max.Y} {
		key = binary.LittleEndian.AppendUint32(key, uint32(int32(edge)))
	}
	return key
}

// maskOf is the mask of a planned path, kept or made now. It is nil when the
// path covers nothing.
func (device *Device) maskOf(plan pathPlan, stroke *render.Stroke) *pathMask {
	cache := &device.paths
	cache.key = appendKey(cache.key[:0], plan, stroke)
	if kept, ok := cache.masks[string(cache.key)]; ok {
		return kept
	}
	var outline pathmask.Outline
	if stroke == nil {
		outline = pathmask.Fill(plan.local)
	} else {
		outline = pathmask.Stroke(plan.local, *stroke)
	}
	pixels := outline.Pixels(plan.window)
	if pixels.Empty() {
		return nil
	}
	coverage := cache.rasterizer.Mask(outline, pixels)
	gone, ok := device.newSampled(pixels.Size(), webgpu.TextureFormatR8Unorm)
	if !ok {
		return nil
	}
	device.port.writeTexture(gone.texture, coverage.Pix, coverage.Stride, pixels.Dx(), pixels.Dy())
	made := &pathMask{source: source{bind: gone.bind}, gone: gone, window: pixels}
	if pixels.Dx() > maxCachedSide || pixels.Dy() > maxCachedSide ||
		pixels.Dx()*pixels.Dy() > maxCachedTexels || len(cache.key) > maxKeyBytes {
		// Released after the submit that draws it.
		device.deferred = append(device.deferred, gone)
		return made
	}
	device.deferred = append(device.deferred, cache.keep(cache.key, made)...)
	return made
}

// drawPath fills the path, or strokes it when stroke is set.
func (c *canvas) drawPath(path *render.Path, stroke *render.Stroke, clr color.RGBA) {
	if clr == (color.RGBA{}) || c.device.lost || stroke != nil && !(stroke.Width > 0) {
		return
	}
	plan, covers := planPath(c.device.paths.local[:0], path.Segments(), stroke, c.clip)
	c.device.paths.local = plan.local[:0]
	if !covers {
		return
	}
	mask := c.device.maskOf(plan, stroke)
	if mask == nil {
		return
	}
	pixels := mask.window.Add(plan.origin)
	box := [4]float32{float32(pixels.Min.X), float32(pixels.Min.Y), float32(pixels.Max.X), float32(pixels.Max.Y)}
	c.recordFrom(pictured(shapePathMask, box, [4]float32{}, clr), true, &mask.source)
}
