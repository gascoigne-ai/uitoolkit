package wgpurender

import (
	"errors"
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"
	"unsafe"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// cpuGPU is the gpu port on the CPU: it shades the instances by the coverage
// model of shaders/geometry.wgsl, written a second time in Go. It tells an
// error of the model, which shows here, from one of a GPU.
type cpuGPU struct {
	*fakeGPU
	targets  map[webgpu.TextureView]*cpuTarget
	textures map[webgpu.Texture]*cpuTarget
	contents map[webgpu.Buffer][]byte
}

func (cpu *cpuGPU) newTexture(width, height int, format webgpu.TextureFormat) (webgpu.Texture, webgpu.TextureView, error) {
	texture, view, err := cpu.fakeGPU.newTexture(width, height, format)
	made := &cpuTarget{width: width, height: height, pixels: make([][4]uint8, width*height), channels: 4}
	if format == webgpu.TextureFormatR8Unorm {
		made.channels = 1
	}
	cpu.targets[view], cpu.textures[texture] = made, made
	return texture, view, err
}

// writeTexture keeps a texture of one channel in the first of the four.
func (cpu *cpuGPU) writeTexture(texture webgpu.Texture, data []byte, bytesPerRow int, region image.Rectangle) {
	on := cpu.textures[texture]
	channels := on.channels
	for y := range region.Dy() {
		for x := range region.Dx() {
			at := region.Min.Add(image.Pt(x, y))
			copy(on.pixels[at.Y*on.width+at.X][:channels], data[y*bytesPerRow+x*channels:])
		}
	}
}

func TestTheModelWritesOnlyTheRegionOfAWrite(t *testing.T) {
	cpu := newCPUGPU()
	texture, _, err := cpu.newTexture(4, 3, webgpu.TextureFormatR8Unorm)
	if err != nil {
		t.Fatal(err)
	}
	cpu.writeTexture(texture, []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}, 4, image.Rect(0, 0, 4, 3))

	// Rows 4 bytes apart for a region 2 wide.
	cpu.writeTexture(texture, []byte{90, 91, 0, 0, 92, 93}, 4, image.Rect(1, 1, 3, 3))

	var got []byte
	for _, texel := range cpu.textures[texture].pixels {
		got = append(got, texel[0])
	}
	if want := []byte{1, 2, 3, 4, 5, 90, 91, 8, 9, 92, 93, 12}; !slices.Equal(got, want) {
		t.Errorf("texels %v, want %v", got, want)
	}
}

type cpuTarget struct {
	width, height int
	// channels is how many bytes a write gives for each texel.
	channels int
	pixels   [][4]uint8
}

func newCPUGPU() *cpuGPU {
	return &cpuGPU{
		fakeGPU:  newFakeGPU(),
		targets:  map[webgpu.TextureView]*cpuTarget{},
		textures: map[webgpu.Texture]*cpuTarget{},
		contents: map[webgpu.Buffer][]byte{},
	}
}

func (cpu *cpuGPU) newTarget(width, height int, format webgpu.TextureFormat) (webgpu.Texture, webgpu.TextureView, error) {
	texture, view, err := cpu.fakeGPU.newTarget(width, height, format)
	made := &cpuTarget{width: width, height: height, pixels: make([][4]uint8, width*height)}
	cpu.targets[view], cpu.textures[texture] = made, made
	return texture, view, err
}

func (cpu *cpuGPU) submit(work encodeWork) error {
	var instances []instance
	if len(work.instances) > 0 {
		instances = unsafe.Slice((*instance)(unsafe.Pointer(&work.instances[0])), len(work.instances)/instanceSize)
	}
	for _, encoded := range work.passes {
		if copied := encoded.copy; copied != nil {
			copy(cpu.textures[copied.to].pixels, cpu.textures[copied.from].pixels)
			continue
		}
		on, ok := cpu.targets[encoded.view]
		if !ok {
			return errors.New("a pass on an unknown view")
		}
		if encoded.load == loadClear {
			clear(on.pixels)
		}
		first := encoded.first
		for _, run := range encoded.runs {
			var sampled *cpuTarget
			if run.bind != 0 {
				sampled = cpu.targets[cpu.binds[run.bind]]
			}
			for _, one := range instances[first : first+run.count] {
				on.draw(one, sampled)
			}
			first += run.count
		}
	}
	if copied := work.copy; copied != nil {
		source := cpu.textures[copied.texture]
		data := make([]byte, copied.bytesPerRow*copied.height)
		for y := range copied.height {
			for x := range copied.width {
				copy(data[y*copied.bytesPerRow+x*4:], source.pixels[y*source.width+x][:])
			}
		}
		cpu.contents[copied.buffer] = data
	}
	return nil
}

// encodeInto is not modelled: the model has no encoder of a host.
func (cpu *cpuGPU) encodeInto(webgpu.CommandEncoder, encodeWork) error {
	return errors.New("the model has no host encoder")
}

func (cpu *cpuGPU) read(buffer webgpu.Buffer, _ uint64, _ time.Duration) ([]byte, error) {
	return cpu.contents[buffer], nil
}

type point struct{ x, y float64 }

// turn is positive when spot is right of the way from start to end, on a screen
// whose y grows downwards.
func turn(start, end, spot point) float64 {
	return (end.x-start.x)*(spot.y-start.y) - (end.y-start.y)*(spot.x-start.x)
}

// triangles4Offsets are the samples of DrawTriangles with AntiAlias.
var triangles4Offsets = [4]point{{-0.25, -0.25}, {0.25, -0.25}, {-0.25, 0.25}, {0.25, 0.25}}

// vector8Offsets are the sample points of vector.FillPath: D3D11's standard
// eight, in 16ths.
var vector8Offsets = [8]point{{1, -3}, {-1, 3}, {5, 1}, {-3, -5}, {-5, 5}, {-7, -1}, {3, 7}, {7, -7}}

// boxCoverage is how much of the pixel centred at spot a box with rounded
// corners covers, as its signed distance tells it: half a pixel inside the
// outline is all of it, half a pixel outside none.
func boxCoverage(spot point, x0, y0, x1, y1, radius float64) float64 {
	qx := max(x0-spot.x, spot.x-x1) + radius
	qy := max(y0-spot.y, spot.y-y1) + radius
	distance := math.Hypot(max(qx, 0), max(qy, 0)) + min(max(qx, qy), 0) - radius
	return min(max(0.5-distance, 0), 1)
}

// roundCoverage is the coverage of a rounded fill, or of the outline width wide
// just inside it when width is above zero. radius and width are those that
// hold after clamping. A pixel takes the radius of the corner of its quarter of
// the box. An outline is its box less the box inside it; when no inside is
// left, it is the fill. Whether one is left is decided in float32, as the
// planner and the shader compute it.
func roundCoverage(spot point, x0, y0, x1, y1, radius float64, corners render.Corners, width float64) float64 {
	left, high := spot.x < (x0+x1)/2, spot.y < (y0+y1)/2
	corner := render.CornerBR
	switch {
	case left && high:
		corner = render.CornerTL
	case high:
		corner = render.CornerTR
	case left:
		corner = render.CornerBL
	}
	if corners&corner == 0 {
		radius = 0
	}
	covered := boxCoverage(spot, x0, y0, x1, y1, radius)
	inner := 2 * float32(width)
	if width > 0 && float32(x1)-float32(x0) > inner && float32(y1)-float32(y0) > inner {
		covered -= boxCoverage(spot, x0+width, y0+width, x1-width, y1-width, max(radius-width, 0))
	}
	return covered
}

type vec4 [4]float64

// draw shades the pixels of the quad of one instance and lays them over the
// target.
func (on *cpuTarget) draw(one instance, sampled *cpuTarget) {
	left := int(math.Round((float64(one.quad[0]) + 1) / 2 * float64(on.width)))
	right := int(math.Round((float64(one.quad[2]) + 1) / 2 * float64(on.width)))
	top := int(math.Round((1 - float64(one.quad[1])) / 2 * float64(on.height)))
	bottom := int(math.Round((1 - float64(one.quad[3])) / 2 * float64(on.height)))
	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			centre := point{float64(x) + 0.5, float64(y) + 0.5}
			var source vec4
			if sampled == nil {
				source = shade(one, centre)
			} else {
				source = shadePicture(one, centre, sampled)
			}
			pixel := &on.pixels[y*on.width+x]
			// The source in 8 bits and the blend in whole numbers, as
			// Mesa's software rasteriser, which drew the goldens, does it.
			var src [4]int
			for channel := range pixel {
				src[channel] = int(math.RoundToEven(float64(float32(min(max(source[channel], 0), 1)) * 255)))
			}
			for channel := range pixel {
				blended := src[channel] + (int(pixel[channel])*(255-src[3])+127)/255
				pixel[channel] = uint8(min(blended, 255))
			}
		}
	}
}

func unpack(packed uint32) vec4 {
	return vec4{
		float64(packed&0xff) / 255, float64(packed>>8&0xff) / 255,
		float64(packed>>16&0xff) / 255, float64(packed>>24) / 255,
	}
}

func colorAt(one instance, height float64) vec4 {
	top := unpack(one.top)
	if !one.kind.gradient() {
		return top
	}
	bottom := unpack(one.bottom)
	y0, y1 := float64(one.box[1]), float64(one.box[3])
	t := min(max((height-y0)/max(y1-y0, 1), 0), 1)
	for channel := range top {
		top[channel] += (bottom[channel] - top[channel]) * t
	}
	return top
}

func scaled(color vec4, by float64) vec4 {
	return vec4{color[0] * by, color[1] * by, color[2] * by, color[3] * by}
}

func eighthBits(value float64) float64 { return math.Floor(value*255+0.5) / 255 }

func shade(one instance, centre point) vec4 {
	switch one.kind.aa() {
	case aaSDF:
		width := 0.0
		if one.kind.shape() == shapeRing {
			width = float64(one.params[2])
		}
		covered := roundCoverage(centre, float64(one.box[0]), float64(one.box[1]), float64(one.box[2]), float64(one.box[3]),
			float64(one.params[0]), one.kind.corners(), width)
		return scaled(colorAt(one, centre.y), covered)
	case aaVector8:
		covered := 0
		for _, offset := range vector8Offsets {
			if inside(one, point{centre.x - offset.x/16, centre.y - offset.y/16}) {
				covered++
			}
		}
		return scaled(colorAt(one, centre.y), float64(covered)/8)
	case aaTriangles4:
		var sum vec4
		for _, offset := range triangles4Offsets {
			sample := point{centre.x + offset.x, centre.y + offset.y}
			if !inside(one, sample) {
				continue
			}
			color := colorAt(one, sample.y)
			for channel := range sum {
				sum[channel] += eighthBits(color[channel]) / 4
			}
		}
		return sum
	}
	if inside(one, centre) {
		return colorAt(one, centre.y)
	}
	return vec4{}
}

// shadePicture is fragment_main of shaders/pictures.wgsl.
func shadePicture(one instance, centre point, sampled *cpuTarget) vec4 {
	x0, y0 := float64(one.box[0]), float64(one.box[1])
	if !within(centre, x0, y0, float64(one.box[2]), float64(one.box[3])) {
		return vec4{}
	}
	// The pixel's centre from the box's corner, in float32 as the shader has it.
	acrossBy, downBy := float32(centre.x)-one.box[0], float32(centre.y)-one.box[1]
	texel := func(x, y int) vec4 {
		if x < 0 || y < 0 || x >= sampled.width || y >= sampled.height {
			return vec4{}
		}
		stored := sampled.pixels[y*sampled.width+x]
		return vec4{float64(stored[0]) / 255, float64(stored[1]) / 255, float64(stored[2]) / 255, float64(stored[3]) / 255}
	}
	under := func(u, v float32) (int, int) {
		x := int(math.Floor(float64(u)))
		y := int(math.Floor(float64(v)))
		return min(max(x, 0), sampled.width-1), min(max(y, 0), sampled.height-1)
	}
	switch one.kind.shape() {
	case shapeMask:
		return scaled(unpack(one.top), texel(under(acrossBy, downBy))[3])
	case shapePathMask:
		return scaled(unpack(one.top), texel(under(acrossBy, downBy))[0])
	case shapeGlyph:
		// Cut to the slot: the texels around it are other glyphs'.
		x := min(max(int(math.Floor(float64(acrossBy))), 0), int(one.params[2])-1)
		y := min(max(int(math.Floor(float64(downBy))), 0), int(one.params[3])-1)
		return scaled(unpack(one.top), texel(int(one.params[0])+x, int(one.params[1])+y)[0])
	}
	u, v := float32(acrossBy*one.params[0]), float32(downBy*one.params[1])
	if render.Filter(one.params[2]) == render.FilterNearest {
		return texel(under(u, v))
	}
	// Between the four texels whose centres surround the point.
	left, top := math.Floor(float64(u-0.5)), math.Floor(float64(v-0.5))
	right, bottom := float64(u-0.5)-left, float64(v-0.5)-top
	x, y := int(left), int(top)
	var blended vec4
	for channel := range blended {
		upper := texel(x, y)[channel]*(1-right) + texel(x+1, y)[channel]*right
		lower := texel(x, y+1)[channel]*(1-right) + texel(x+1, y+1)[channel]*right
		blended[channel] = upper*(1-bottom) + lower*bottom
	}
	return blended
}

func within(spot point, x0, y0, x1, y1 float64) bool {
	return spot.x >= x0 && spot.x < x1 && spot.y >= y0 && spot.y < y1
}

func inside(one instance, spot point) bool {
	x0, y0 := float64(one.box[0]), float64(one.box[1])
	x1, y1 := float64(one.box[2]), float64(one.box[3])
	switch one.kind.shape() {
	case shapeFrame:
		width := float64(one.params[2])
		return within(spot, x0, y0, x1, y1) && !within(spot, x0+width, y0+width, x1-width, y1-width)
	case shapeLine:
		corners := [4]point{
			{x0, y0}, {x1, y1},
			{float64(one.params[0]), float64(one.params[1])}, {float64(one.params[2]), float64(one.params[3])},
		}
		for i, from := range corners {
			to := corners[(i+1)%len(corners)]
			side := turn(from, to, spot)
			// A sample on an edge is inside on a top or a left edge only.
			topLeft := to.y < from.y || to.y == from.y && to.x > from.x
			if side < 0 || side == 0 && !topLeft {
				return false
			}
		}
		return true
	}
	return within(spot, x0, y0, x1, y1)
}

// eighths is count eighths of white as a byte of a pixel.
func eighths(count int) uint8 { return uint8((count*255 + 4) / 8) }

// The model, before any GPU, draws the goldens of the reference for square
// shapes, lines and text: no channel is more than one off. That one is how the blend
// of the GPU rounds, which no formula here should chase; anything larger is a
// shape or a sample point that the renderer has wrong. Rounded shapes are not
// covered as the reference covers them (round_test.go checks them).
func TestModelDrawsTheGoldens(t *testing.T) {
	roundingOnly := rendertest.Tolerance{MaxDelta: 1, MaxPixels: 128 * 96}
	device := newDeviceOn(newCPUGPU(), deviceOptions{})
	// The panel of draw-mask is a path on whole pixels, which is exact.
	rendertest.RunSuite(t, device, roundingOnly, rendertest.Only(slices.Concat(squareScenes, []string{"draw-image", "draw-mask"}, textScenes)...))
}

// The coverage of a path is not the reference's, so the scenes with one differ from the goldens by what suite_test.go says.
// This logs by how much the model differs, to tell a class of the renderer from
// one of a GPU, and judges nothing.
func TestModelDrawsThePathGoldens(t *testing.T) {
	device := newDeviceOn(newCPUGPU(), deviceOptions{})
	logDifferences(t, device, pictureScenes)
}

// The reference moves the geometry by each offset, so the renderer takes the
// offset from the centre. Boxes along the axes cannot tell the sign, since the
// offsets of either axis are symmetric; a corner can. This one ends 6/16 left
// of the centre of pixel 10,20 and 2/16 below it: no sample lies in it, but
// with the offsets added the one at (7, 1) would.
func TestVector8OffsetsAreSubtracted(t *testing.T) {
	white := color.RGBA{255, 255, 255, 255}
	tests := []struct {
		name    string
		box     render.Box
		eighths int
	}{
		{"a left edge a quarter in", render.Box{X0: 10.25, Y0: 0, X1: 40, Y1: 40}, 6},
		{"a left edge three quarters in", render.Box{X0: 10.75, Y0: 0, X1: 40, Y1: 40}, 2},
		{"a corner that tells the sign", render.Box{X1: 10.125 + 1.0/32, Y1: 20.625 + 1.0/32}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			offscreen := newDeviceOn(newCPUGPU(), deviceOptions{}).NewOffscreen(64, 64)

			offscreen.FillRect(test.box, white)

			if got, want := offscreen.ReadPixels().RGBAAt(10, 20).R, eighths(test.eighths); got != want {
				t.Errorf("coverage %d, want %d eighths = %d", got, test.eighths, want)
			}
		})
	}
}
