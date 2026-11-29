package wgpurender

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/pathmask"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// These tests run on the CPU: the model of the shaders shades what the frame
// records (modelOffscreen), and the fake port records what it is asked.

var (
	clear4 = color.RGBA{}
	red    = color.RGBA{255, 0, 0, 255}
	green  = color.RGBA{0, 255, 0, 255}
	blue   = color.RGBA{0, 0, 255, 255}
	half   = color.RGBA{60, 40, 20, 128}
)

func modelOffscreen(width, height int) (*Device, render.Offscreen) {
	device := newDeviceOn(newCPUGPU(), deviceOptions{})
	return device, device.NewOffscreen(width, height)
}

// rows is a picture as rows of pixels.
func rows(pixels ...[]color.RGBA) *image.RGBA {
	picture := image.NewRGBA(image.Rect(0, 0, len(pixels[0]), len(pixels)))
	for y, row := range pixels {
		for x, value := range row {
			picture.SetRGBA(x, y, value)
		}
	}
	return picture
}

func expectPixels(t *testing.T, got *image.RGBA, want func(x, y int) color.RGBA) {
	t.Helper()
	failures := 0
	for y := range got.Rect.Dy() {
		for x := range got.Rect.Dx() {
			if found, wanted := got.RGBAAt(x, y), want(x, y); found != wanted {
				if failures++; failures <= 4 {
					t.Errorf("pixel %d,%d = %v, want %v", x, y, found, wanted)
				}
			}
		}
	}
}

func TestNewImageCopiesAndPremultiplies(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 5, 4))
	source.SetNRGBA(2, 1, color.NRGBA{200, 100, 0, 128})
	source.SetNRGBA(3, 2, color.NRGBA{9, 9, 9, 255})
	// A part of a picture, whose bounds do not start at 0, 0.
	part := source.SubImage(image.Rect(2, 1, 4, 3))
	device, offscreen := modelOffscreen(4, 4)

	made := device.NewImage(part)
	source.SetNRGBA(2, 1, color.NRGBA{1, 1, 1, 1})
	offscreen.DrawImage(made, 1, 1, 1, render.FilterNearest)

	if want := image.Rect(0, 0, 2, 2); made.Bounds() != want {
		t.Errorf("bounds %v, want %v", made.Bounds(), want)
	}
	expectPixels(t, offscreen.ReadPixels(), func(x, y int) color.RGBA {
		switch image.Pt(x, y) {
		case image.Pt(1, 1):
			return color.RGBA{100, 50, 0, 128}
		case image.Pt(2, 2):
			return color.RGBA{9, 9, 9, 255}
		}
		return clear4
	})
}

func TestNewImageRefusesASizeNoTextureHas(t *testing.T) {
	device, _ := fakeDevice()
	for name, size := range map[string]image.Point{"empty": {0, 4}, "too wide": {maxTextureSide + 1, 1}} {
		t.Run(name, func(t *testing.T) {
			expectPanic(t, "wgpurender: image of", func() { device.NewImage(image.NewAlpha(image.Rectangle{Max: size})) })
		})
	}
}

func TestANearestImageTakesTheTexelUnderEachPixelCentre(t *testing.T) {
	device, offscreen := modelOffscreen(8, 8)
	made := device.NewImage(rows([]color.RGBA{red, green}, []color.RGBA{blue, red}))

	// From 1.25 to 6.25: the centres 1.5 to 5.5, of which the first texel has
	// those below 3.75.
	offscreen.DrawImage(made, 1.25, 1.25, 2.5, render.FilterNearest)

	expectPixels(t, offscreen.ReadPixels(), func(x, y int) color.RGBA {
		if x < 1 || x > 5 || y < 1 || y > 5 {
			return clear4
		}
		return [2][2]color.RGBA{{red, green}, {blue, red}}[min((y-1)/3, 1)][min((x-1)/3, 1)]
	})
}

// Where an edge of a picture lies on a pixel centre, the reference draws as if
// it lay just past it, on both axes: renderer/ebiten, probed under Xvfb and
// Mesa, and the draws at x 66.5 of the scenes draw-image and draw-mask.
func TestAnEdgeOnAPixelCentreIsTakenAsJustPastIt(t *testing.T) {
	colors := []color.RGBA{red, green, blue}
	for name, mask := range map[string]bool{"image": false, "mask": true} {
		t.Run(name, func(t *testing.T) {
			device, offscreen := modelOffscreen(8, 8)
			made := device.NewImage(rows(colors, []color.RGBA{blue, red, green}, []color.RGBA{green, blue, red}))

			if mask {
				offscreen.DrawMask(made, 2.5, 2.5, red)
			} else {
				offscreen.DrawImage(made, 2.5, 2.5, 1, render.FilterNearest)
			}

			expectPixels(t, offscreen.ReadPixels(), func(x, y int) color.RGBA {
				if x < 3 || x > 5 || y < 3 || y > 5 {
					return clear4
				}
				if mask {
					return red
				}
				return [3][3]color.RGBA{{red, green, blue}, {blue, red, green}, {green, blue, red}}[y-3][x-3]
			})
		})
	}
}

// The wanted values are what renderer/ebiten drew under Xvfb and Mesa, probed
// on 2026-11-29: the red and green of the pixels from 2 on, of a picture of two
// texels, (200,0,0,200) and (0,100,0,100), drawn linearly over transparent at 3
// plus a fraction along an axis and 2 across it. The same came out along x, with
// the texels in a row, and along y, with them in a column.
func TestALinearImageIsSampledAsTheReferenceSamplesIt(t *testing.T) {
	tests := []struct {
		scale, fraction float64
		want            [][2]uint8
	}{
		{1, 0, [][2]uint8{{0, 0}, {200, 0}, {0, 100}, {0, 0}}},
		{1, 0.125, [][2]uint8{{0, 0}, {200, 0}, {0, 100}, {0, 0}}},
		{1, 0.25, [][2]uint8{{0, 0}, {137, 0}, {62, 69}, {0, 0}}},
		{1, 0.375, [][2]uint8{{0, 0}, {137, 0}, {62, 69}, {0, 0}}},
		{1, 0.5, [][2]uint8{{0, 0}, {0, 0}, {137, 31}, {0, 69}, {0, 0}}},
		{1, 0.75, [][2]uint8{{0, 0}, {0, 0}, {137, 31}, {0, 69}, {0, 0}}},
		{1, 0.875, [][2]uint8{{0, 0}, {0, 0}, {200, 0}, {0, 100}, {0, 0}}},
		{2.5, 0, [][2]uint8{{0, 0}, {96, 0}, {123, 7}, {69, 34}, {14, 62}, {0, 48}, {0, 0}}},
		{2.5, 0.25, [][2]uint8{{0, 0}, {79, 0}, {134, 0}, {86, 26}, {31, 53}, {0, 57}, {0, 0}}},
		{2.5, 0.5, [][2]uint8{{0, 0}, {0, 0}, {113, 0}, {106, 15}, {51, 43}, {0, 67}, {0, 39}, {0, 0}}},
		{5, 0.5, [][2]uint8{{0, 0}, {0, 0}, {79, 0}, {103, 0}, {112, 4}, {88, 16}, {64, 28}, {40, 40}, {16, 52}, {0, 56}, {0, 44}, {0, 32}, {0, 0}}},
	}
	texels := []color.RGBA{{200, 0, 0, 200}, {0, 100, 0, 100}}
	for _, test := range tests {
		for _, axis := range []string{"x", "y"} {
			t.Run(fmt.Sprintf("scale %v at %v along %s", test.scale, test.fraction, axis), func(t *testing.T) {
				device, offscreen := modelOffscreen(24, 24)
				if axis == "x" {
					offscreen.DrawImage(device.NewImage(rows(texels)), 3+test.fraction, 2, test.scale, render.FilterLinear)
				} else {
					offscreen.DrawImage(device.NewImage(rows(texels[:1], texels[1:])), 2, 3+test.fraction, test.scale, render.FilterLinear)
				}

				got := offscreen.ReadPixels()

				for i, want := range test.want {
					found := got.RGBAAt(2+i, 2)
					if axis == "y" {
						found = got.RGBAAt(2, 2+i)
					}
					if max(found.R, want[0])-min(found.R, want[0]) > 1 || max(found.G, want[1])-min(found.G, want[1]) > 1 {
						t.Errorf("pixel %d: red %d green %d, the reference %d %d", 2+i, found.R, found.G, want[0], want[1])
					}
				}
			})
		}
	}
}

// Where the steps change, probed at every 64th of a pixel: at 3, 8 and 13
// sixteenths, the same at positions below zero.
func TestTheEdgesOfALinearImageSnapToTheReferencesSteps(t *testing.T) {
	tests := []struct{ at, want float64 }{
		{3, 3}, {3 + 11.0/64, 3}, {3 + 12.0/64, 3 + 5.0/16}, {3 + 31.0/64, 3 + 5.0/16},
		{3.5, 3 + 11.0/16}, {3 + 51.0/64, 3 + 11.0/16}, {3 + 52.0/64, 4}, {3 + 63.0/64, 4},
		{-3 + 11.0/64, -3}, {-3 + 12.0/64, -3 + 5.0/16},
	}
	for _, test := range tests {
		planned, drawn := planImage(image.Pt(4, 4), test.at, test.at, 1.3, render.FilterLinear)
		// The far edges are snapped each for itself, here those of a box 5 wide.
		far, _ := planImage(image.Pt(4, 4), test.at-5, test.at-5, 1.25, render.FilterLinear)
		if !drawn || planned.box[0] != float32(test.want) || planned.box[1] != float32(test.want) {
			t.Errorf("a left and top edge at %v: box %v, want %v", test.at, planned.box, test.want)
		}
		if math.Abs(float64(far.box[2])-test.want) > 1e-6 || math.Abs(float64(far.box[3])-test.want) > 1e-6 {
			t.Errorf("a right and bottom edge at %v: box %v, want %v", test.at, far.box, test.want)
		}
	}
}

func TestAnImageOfNoScaleDrawsNothing(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(8, 8)
	made := device.NewImage(rows([]color.RGBA{red}))

	for _, scale := range []float64{0, -2} {
		offscreen.DrawImage(made, 1, 1, scale, render.FilterNearest)
	}
	offscreen.DrawMask(made, 1, 1, clear4)
	offscreen.DrawImage(made, 100, 1, 1, render.FilterNearest)
	offscreen.ReadPixels()

	if passes := onlySubmission(t, fake).passes; len(passes) != 0 {
		t.Errorf("passes %v, want none", passes)
	}
}

func TestAMaskPaintsTheColorThroughItsAlphaAlone(t *testing.T) {
	device, offscreen := modelOffscreen(4, 2)
	// Colored, so that a renderer that multiplies channel by channel shows.
	mask := device.NewImage(rows([]color.RGBA{{255, 0, 0, 255}, {0, 51, 0, 51}, {}}))

	offscreen.DrawMask(mask, 1, 0, color.RGBA{100, 200, 250, 250})

	expectPixels(t, offscreen.ReadPixels(), func(x, y int) color.RGBA {
		switch image.Pt(x, y) {
		case image.Pt(1, 0):
			return color.RGBA{100, 200, 250, 250}
		case image.Pt(2, 0):
			return color.RGBA{20, 40, 50, 50}
		}
		return clear4
	})
}

func TestAnOffscreenIsDrawnAsAnImageAndAsAMask(t *testing.T) {
	device, offscreen := modelOffscreen(6, 2)
	aside := device.NewOffscreen(2, 2)
	aside.FillRect(render.Box{X1: 1, Y1: 2}, green)

	offscreen.DrawImage(aside, 0, 0, 1, render.FilterNearest)
	offscreen.DrawMask(aside, 3, 0, red)

	expectPixels(t, offscreen.ReadPixels(), func(x, _ int) color.RGBA {
		return map[int]color.RGBA{0: green, 3: red}[x]
	})
}

func TestAPathIsItsCoverageTimesTheColor(t *testing.T) {
	_, offscreen := modelOffscreen(32, 32)
	var triangle render.Path
	triangle.MoveTo(3.25, 2)
	triangle.LineTo(29, 11.5)
	triangle.LineTo(7, 28.75)
	var rasterizer pathmask.Rasterizer
	coverage := rasterizer.Mask(pathmask.Fill(triangle.Segments()), image.Rect(0, 0, 32, 32))

	offscreen.FillPath(&triangle, half)

	got := offscreen.ReadPixels()
	partial := 0
	for y := range 32 {
		for x := range 32 {
			mask := int(coverage.AlphaAt(x, y).A)
			if mask > 0 && mask < 255 {
				partial++
			}
			found := got.RGBAAt(x, y)
			for i, pair := range [4][2]uint8{{found.R, half.R}, {found.G, half.G}, {found.B, half.B}, {found.A, half.A}} {
				want := (int(pair[1])*mask + 127) / 255
				if int(pair[0])-want > 1 || want-int(pair[0]) > 1 {
					t.Fatalf("pixel %d,%d channel %d is %d, want %d of coverage %d", x, y, i, pair[0], want, mask)
				}
			}
		}
	}
	if partial == 0 {
		t.Error("no pixel of the edge is covered in part")
	}
}

// The pieces of a stroke overlap, and the color is laid once over what they
// cover together.
func TestATranslucentStrokeBlendsOnce(t *testing.T) {
	_, offscreen := modelOffscreen(48, 40)
	backdrop := color.RGBA{32, 32, 36, 255}
	glass := color.RGBA{120, 40, 10, 160}
	var corner render.Path
	corner.MoveTo(10, 30)
	corner.LineTo(20, 10)
	corner.LineTo(30, 30)
	offscreen.FillRect(render.Box{X1: 48, Y1: 40}, backdrop)

	offscreen.StrokePath(&corner, render.Stroke{Width: 6, Join: render.LineJoinRound, Cap: render.LineCapRound}, glass)

	// src + dst × (1 − 160/255).
	once := color.RGBA{132, 52, 23, 255}
	got := offscreen.ReadPixels()
	for _, at := range []image.Point{{20, 11}, {20, 12}, {19, 13}, {21, 13}, {15, 20}, {25, 20}} {
		if found := got.RGBAAt(at.X, at.Y); found != once {
			t.Errorf("pixel %v = %v, want one blend %v", at, found, once)
		}
	}
	for y := range 40 {
		for x := range 48 {
			if found := got.RGBAAt(x, y); found.R > once.R {
				t.Fatalf("pixel %d,%d = %v is more than one blend", x, y, found)
			}
		}
	}
}

func square(x, y, side float32) *render.Path {
	var path render.Path
	path.MoveTo(x, y)
	path.LineTo(x+side, y)
	path.LineTo(x+side, y+side)
	path.LineTo(x, y+side)
	return &path
}

func TestAPathKeepsToItsClip(t *testing.T) {
	_, offscreen := modelOffscreen(16, 16)

	offscreen.Sub(image.Rect(4, 5, 9, 16)).FillPath(square(2, 2, 10), red)
	// The same path whole, after the cut one: the clip is part of what tells
	// two masks apart.
	offscreen.Sub(image.Rect(0, 0, 4, 16)).FillPath(square(2, 2, 10), green)

	expectPixels(t, offscreen.ReadPixels(), func(x, y int) color.RGBA {
		switch at := image.Pt(x, y); {
		case at.In(image.Rect(4, 5, 9, 12)):
			return red
		case at.In(image.Rect(2, 2, 4, 12)):
			return green
		}
		return clear4
	})
}

// samples describes the runs of a pass by the textures they sample.
func samples(fake *fakeGPU, encoded encodedPass) []string {
	var got []string
	for _, run := range encoded.runs {
		name := "geometry"
		if run.bind != 0 {
			name = fake.views[fake.binds[run.bind]]
		}
		got = append(got, fmt.Sprintf("%s x%d", name, run.count))
	}
	return got
}

func TestRunsSplitOnProgramAndTextureAndKeepTheOrder(t *testing.T) {
	for _, on := range []string{"offscreen", "main"} {
		t.Run(on, func(t *testing.T) {
			device, fake := fakeDevice()
			var canvas render.Canvas = device.NewOffscreen(64, 64)
			first := device.NewImage(rows([]color.RGBA{red}))   // t0
			second := device.NewImage(rows([]color.RGBA{blue})) // t1
			if on == "main" {
				canvas = beginMain(t, device)
			}

			mark(canvas, 0)
			canvas.DrawImage(first, 1, 1, 1, render.FilterNearest)
			canvas.DrawMask(first, 2, 1, opaque)
			canvas.DrawImage(second, 3, 1, 1, render.FilterNearest)
			mark(canvas, 4)
			mark(canvas, 5)
			canvas.DrawImage(first, 6, 1, 1, render.FilterNearest)
			if on == "main" {
				endMain(t, device)
			} else {
				canvas.(render.Offscreen).ReadPixels()
			}

			work := onlySubmission(t, fake)
			if len(work.passes) != 1 {
				t.Fatalf("%d passes, want 1", len(work.passes))
			}
			want := []string{"geometry x1", "t0 x2", "t1 x1", "geometry x2", "t0 x1"}
			if got := samples(fake, work.passes[0]); !slices.Equal(got, want) {
				t.Errorf("runs %q, want %q", got, want)
			}
			if got, want := lefts(work.instances), []float32{0, 1, 2, 3, 4, 5, 6}; !slices.Equal(got, want) {
				t.Errorf("instances %v, want %v", got, want)
			}
			wanted := []pipelineKey{{program: programGeometry}, {program: programPicture}}
			for i := range wanted {
				wanted[i].format, wanted[i].samples = fake.created[0].format, 1
			}
			if !slices.Equal(fake.created, wanted) {
				t.Errorf("pipelines %v, want %v", fake.created, wanted)
			}
		})
	}
}

type foreignImage struct{}

func (foreignImage) Bounds() image.Rectangle { return image.Rect(0, 0, 4, 4) }

func TestImagesOfOthersPanic(t *testing.T) {
	device, _ := fakeDevice()
	other, _ := fakeDevice()
	offscreen := device.NewOffscreen(8, 8)
	tests := map[string]render.Image{
		"not of this renderer":      foreignImage{},
		"an image of another":       other.NewImage(rows([]color.RGBA{red})),
		"an offscreen of another":   other.NewOffscreen(4, 4),
		"a canvas, which is bounds": offscreen.Sub(image.Rect(0, 0, 4, 4)),
		"nil":                       nil,
	}
	for name, img := range tests {
		t.Run(name, func(t *testing.T) {
			expectPanic(t, "render: image from another renderer", func() {
				offscreen.DrawImage(img, 0, 0, 1, render.FilterNearest)
			})
			expectPanic(t, "render: image from another renderer", func() { offscreen.DrawMask(img, 0, 0, opaque) })
		})
	}
}

func TestAnOffscreenDrawnOnItselfPanics(t *testing.T) {
	device, _ := fakeDevice()
	offscreen := device.NewOffscreen(8, 8)
	part := offscreen.Sub(image.Rect(0, 0, 4, 4))

	for name, call := range map[string]func(){
		"image":           func() { offscreen.DrawImage(offscreen, 0, 0, 1, render.FilterNearest) },
		"mask, via a Sub": func() { part.DrawMask(offscreen, 0, 0, opaque) },
	} {
		t.Run(name, func(t *testing.T) { expectPanic(t, "wgpurender: an offscreen drawn on itself", call) })
	}
}

func TestAReleasedOffscreenIsNoImage(t *testing.T) {
	device, fake := fakeDevice()
	offscreen, gone := device.NewOffscreen(8, 8), device.NewOffscreen(8, 8)
	offscreen.DrawImage(gone, 0, 0, 1, render.FilterNearest)
	gone.Release()

	expectPanic(t, "wgpurender: offscreen used after Release", func() {
		offscreen.DrawImage(gone, 0, 0, 1, render.FilterNearest)
	})
	offscreen.ReadPixels()

	if len(fake.binds) != 1 || len(fake.released) != 1 || fake.released[0].bind == 0 || fake.released[0].view == 0 {
		t.Errorf("released %v of %d bind groups, want the view and its bind group", fake.released, len(fake.binds))
	}
}

func TestACacheHitWritesNothing(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(128, 128)
	stroke := render.Stroke{Width: 2, Join: render.LineJoinMiter, MiterLimit: 4}

	offscreen.FillPath(square(10, 10, 20.5), red)
	offscreen.FillPath(square(10, 10, 20.5), green)                               // another color
	offscreen.FillPath(square(40, 52, 20.5), blue)                                // moved by whole pixels
	offscreen.Sub(image.Rect(0, 0, 100, 100)).FillPath(square(10, 10, 20.5), red) // a clip that cuts nothing
	if got := len(fake.writes); got != 1 {
		t.Fatalf("%d writes for one shape, want 1", got)
	}

	offscreen.FillPath(square(10.5, 10, 20.5), red) // another fraction
	offscreen.StrokePath(square(10, 10, 20.5), stroke, red)
	stroke.Join = render.LineJoinBevel
	offscreen.StrokePath(square(10, 10, 20.5), stroke, red)
	offscreen.Sub(image.Rect(0, 0, 20, 100)).FillPath(square(10, 10, 20.5), red) // cut
	if got := len(fake.writes); got != 5 {
		t.Errorf("%d writes for five shapes, want 5", got)
	}
	if got := len(device.paths.masks); got != 5 {
		t.Errorf("%d masks kept, want 5", got)
	}
}

func TestAMaskIsOneByteAPixelOfWhatThePathTouches(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(128, 128)

	offscreen.FillPath(square(10.5, 20, 30), red)

	if len(fake.writes) != 1 {
		t.Fatalf("%d writes, want 1", len(fake.writes))
	}
	write := fake.writes[0]
	if write.width != 31 || write.height != 30 || write.bytesPerRow != 31 || len(write.data) != 31*30 {
		t.Errorf("a write of %d by %d, %d a row, %d bytes; want 31 by 30", write.width, write.height, write.bytesPerRow, len(write.data))
	}
	offscreen.ReadPixels()
	if got := onlySubmission(t, fake).instances[0].box; got != [4]float32{10, 20, 41, 50} {
		t.Errorf("box %v, want the pixels of the mask", got)
	}
}

func TestACacheHitAllocatesNothing(t *testing.T) {
	device, _ := fakeDevice()
	offscreen := device.NewOffscreen(128, 128)
	path := square(10.25, 10, 20)
	stroke := render.Stroke{Width: 2, Join: render.LineJoinRound}
	offscreen.StrokePath(path, stroke, red)
	if len(device.paths.masks) != 1 {
		t.Fatalf("%d masks kept, want 1", len(device.paths.masks))
	}

	if got := testing.AllocsPerRun(200, func() { offscreen.StrokePath(path, stroke, red) }); got != 0 {
		t.Errorf("%v allocations a hit, want none", got)
	}
}

func TestPathsThatCoverNothingMakeNothing(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(64, 64)
	var empty, line, endless render.Path
	line.MoveTo(1, 1)
	line.LineTo(30, 1)

	offscreen.FillPath(&empty, red)
	offscreen.FillPath(&line, red) // encloses nothing
	offscreen.FillPath(square(100, 100, 10), red)
	offscreen.FillPath(square(1, 1, 10), clear4)
	offscreen.StrokePath(&line, render.Stroke{}, red)
	offscreen.StrokePath(&endless, render.Stroke{Width: 3}, red)
	offscreen.Sub(image.Rectangle{}).FillPath(square(1, 1, 10), red)
	offscreen.ReadPixels()

	if len(fake.writes) != 0 || len(onlySubmission(t, fake).passes) != 0 {
		t.Errorf("%d writes, passes %v; want none", len(fake.writes), onlySubmission(t, fake).passes)
	}
}

// A path may come from a file: far coordinates and widths draw what they cover
// of the target, in a mask no larger than the clip.
func TestAFarPathIsCutToTheClip(t *testing.T) {
	_, offscreen := modelOffscreen(16, 16)

	offscreen.Sub(image.Rect(2, 3, 12, 13)).FillPath(square(-1e30, -1e30, 3e30), red)
	offscreen.Sub(image.Rect(12, 0, 16, 16)).StrokePath(square(1, 1, 5), render.Stroke{Width: 1e30, MiterLimit: 1e30}, green)

	got := offscreen.ReadPixels()
	if got.RGBAAt(2, 3) != red || got.RGBAAt(11, 12) != red || got.RGBAAt(1, 3) != clear4 || got.RGBAAt(2, 13) != clear4 {
		t.Errorf("the huge square covers %v %v, outside %v %v", got.RGBAAt(2, 3), got.RGBAAt(11, 12), got.RGBAAt(1, 3), got.RGBAAt(2, 13))
	}
}

// distinct draws the i-th of many paths no two of which are one shape.
func distinct(canvas render.Canvas, i int, side float32) {
	canvas.FillPath(square(1, 1, side+float32(i)/512), red)
}

func releasedTextures(fake *fakeGPU) int {
	count := 0
	for _, gone := range fake.released {
		if gone.texture != 0 && gone.bind != 0 {
			count++
		}
	}
	return count
}

func TestAFullCacheIsDroppedWhole(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(64, 64)
	for i := range maxMasks {
		distinct(offscreen, i, 4)
	}
	if got := len(device.paths.masks); got != maxMasks {
		t.Fatalf("%d masks, want %d", got, maxMasks)
	}

	distinct(offscreen, maxMasks, 4)

	if got := len(device.paths.masks); got != 1 {
		t.Errorf("%d masks after one more, want 1", got)
	}
	if got := releasedTextures(fake); got != 0 {
		t.Errorf("%d textures released with passes that name them recorded", got)
	}
	offscreen.ReadPixels()
	if got := releasedTextures(fake); got != maxMasks {
		t.Errorf("%d textures released after the submit, want %d", got, maxMasks)
	}
}

func TestTheCacheHoldsABoundedNumberOfTexels(t *testing.T) {
	device, _ := fakeDevice()
	offscreen := device.NewOffscreen(1100, 1100)
	// Each mask is 1001 by 1001: eight fit in 8 Mi texels, nine do not.
	for i := range 8 {
		distinct(offscreen, i, 1000.25)
	}
	if got := len(device.paths.masks); got != 8 {
		t.Fatalf("%d masks, want 8", got)
	}

	distinct(offscreen, 8, 1000.25)

	if got := len(device.paths.masks); got != 1 {
		t.Errorf("%d masks after the ninth, want 1", got)
	}
}

func TestALargeMaskIsNotKept(t *testing.T) {
	tests := map[string]struct{ width, height float32 }{
		"over 2048 a side": {maxCachedSide + 1, 2},
		"over 1 Mi texels": {1025, 1025},
	}
	for name, size := range tests {
		t.Run(name, func(t *testing.T) {
			device, fake := fakeDevice()
			offscreen := device.NewOffscreen(2100, 1100)
			var path render.Path
			path.MoveTo(0, 0)
			path.LineTo(size.width, 0)
			path.LineTo(size.width, size.height)
			path.LineTo(0, size.height)

			offscreen.FillPath(&path, red)
			offscreen.FillPath(&path, red)

			if len(fake.writes) != 2 || len(device.paths.masks) != 0 {
				t.Errorf("%d writes and %d masks kept, want 2 and none", len(fake.writes), len(device.paths.masks))
			}
			if got := releasedTextures(fake); got != 0 {
				t.Errorf("%d textures released before the submit", got)
			}
			offscreen.ReadPixels()
			if got := releasedTextures(fake); got != 2 {
				t.Errorf("%d textures released after the submit, want 2", got)
			}
		})
	}
}

// The pinned release was never seen to report a lost device, so this is tried
// with the fake alone.
func TestALostDeviceDropsTheCacheAndFailsEverySubmit(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(64, 64)
	main := beginMain(t, device)
	offscreen.FillPath(square(1, 1, 10), red)
	main.FillRect(render.Box{X1: 4, Y1: 4}, red)
	// The loss is not the first of what the device reported.
	fake.submitErr = errors.Join(webgpu.DeviceError{Code: 2}, webgpu.DeviceError{Lost: true, Code: 1})

	err := device.endFrame()

	if !errors.Is(err, errDeviceLost) {
		t.Errorf("endFrame: %v, want %v", err, errDeviceLost)
	}
	if len(device.paths.masks) != 0 || releasedTextures(fake) != 1 || len(device.pipelines) != 0 || fake.closed != 1 {
		t.Errorf("%d masks, %d textures released, %d pipelines, closed %d times", len(device.paths.masks), releasedTextures(fake), len(device.pipelines), fake.closed)
	}

	fake.submitErr = nil
	writes := len(fake.writes)
	offscreen.FillPath(square(1, 1, 10), red)
	if len(fake.writes) != writes {
		t.Error("a path was uploaded to a lost device")
	}
	beginMain(t, device)
	if err := device.endFrame(); !errors.Is(err, errDeviceLost) {
		t.Errorf("a later empty frame: %v, want %v", err, errDeviceLost)
	}
	expectPanic(t, errDeviceLost.Error(), func() { offscreen.ReadPixels() })
	if len(fake.submitted) != 0 {
		t.Errorf("submitted %v to a lost device", fake.submitted)
	}
}

func TestADeviceErrorThatIsNoLossDoesNotLoseTheDevice(t *testing.T) {
	device, fake := fakeDevice()
	beginMain(t, device)
	fake.submitErr = webgpu.DeviceError{Code: 2}
	mark(device.NewOffscreen(8, 8), 0)
	if err := device.endFrame(); err == nil || errors.Is(err, errDeviceLost) {
		t.Errorf("endFrame: %v, want the error and no loss", err)
	}
	fake.submitErr = nil
	beginMain(t, device)
	endMain(t, device)
}

// drawOnce draws a picture nobody keeps.
//
//go:noinline
func drawOnce(device *Device, canvas render.Canvas) {
	canvas.DrawImage(device.NewImage(rows([]color.RGBA{red})), 0, 0, 1, render.FilterNearest)
}

func TestACollectedImageIsReleasedAfterTheNextSubmit(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(8, 8)
	kept := device.NewImage(rows([]color.RGBA{blue}))
	drawOnce(device, offscreen)
	// What is recorded still names the picture, so it is not collected.
	runtime.GC()
	offscreen.ReadPixels()

	deadline := time.Now().Add(10 * time.Second)
	for releasedTextures(fake) == 0 && time.Now().Before(deadline) {
		runtime.GC()
		time.Sleep(time.Millisecond)
		mark(offscreen, 0)
		offscreen.ReadPixels()
	}

	if got := releasedTextures(fake); got != 1 {
		t.Errorf("%d textures released, want the one picture nobody keeps", got)
	}
	runtime.KeepAlive(kept)
}

// sampleOnMain opens a frame, draws source on its main target, and returns the
// canvas.
func sampleOnMain(t *testing.T, device *Device, source render.Offscreen) render.Canvas {
	t.Helper()
	main := beginMain(t, device)
	main.DrawImage(source, 0, 0, 1, render.FilterNearest)
	return main
}

// The offscreen passes run before the main pass, so an offscreen drawn on the
// main target and then drawn into again would show there what it holds last.
// What it held is copied aside first.
func TestAnOffscreenRedrawnAfterTheMainPassSampledItIsSnapshotted(t *testing.T) {
	device, fake := fakeDevice()
	off := device.NewOffscreen(8, 8) // A
	mark(off, 0)
	sampleOnMain(t, device, off)

	off.Clear()
	mark(off, 1)
	endMain(t, device)

	work := onlySubmission(t, fake)
	if got, want := fake.passNames(work), []string{"A 0+1", "copy A>t0", "A clear 1+1", "M 2+1"}; !slices.Equal(got, want) {
		t.Fatalf("passes %q, want %q", got, want)
	}
	if got, want := samples(fake, work.passes[3]), []string{"t0 x1"}; !slices.Equal(got, want) {
		t.Errorf("the main pass samples %q, want the snapshot %q", got, want)
	}
	if got, want := *work.passes[1].copy, (textureCopy{width: 8, height: 8}); got.width != want.width || got.height != want.height {
		t.Errorf("a copy of %d by %d", got.width, got.height)
	}
	if got := releasedTextures(fake); got != 1 {
		t.Errorf("%d textures released after the frame, want the snapshot", got)
	}

	// Drawn on the main target again, it is the offscreen itself, and a write
	// in the next frame with no sample before it copies nothing.
	sampleOnMain(t, device, off)
	endMain(t, device)
	if got, want := samples(fake, fake.submitted[1].passes[0]), []string{"A x1"}; !slices.Equal(got, want) {
		t.Errorf("the next frame samples %q, want %q", got, want)
	}
	beginMain(t, device)
	mark(off, 2)
	endMain(t, device)
	if got, want := fake.passNames(fake.submitted[2]), []string{"A 0+1"}; !slices.Equal(got, want) {
		t.Errorf("a later frame encodes %q, want %q", got, want)
	}
}

func TestEachCycleOfSampleAndWriteTakesASnapshot(t *testing.T) {
	device, fake := fakeDevice()
	off := device.NewOffscreen(8, 8)
	main := sampleOnMain(t, device, off)
	mark(off, 1)
	mark(off, 2) // no sample since: no second copy
	main.DrawImage(off, 0, 0, 1, render.FilterNearest)
	mark(off, 3)
	main.DrawImage(off, 0, 0, 1, render.FilterNearest)
	endMain(t, device)

	work := onlySubmission(t, fake)
	if got, want := fake.passNames(work), []string{"copy A>t0", "A 0+2", "copy A>t1", "A 2+1", "M 3+3"}; !slices.Equal(got, want) {
		t.Fatalf("passes %q, want %q", got, want)
	}
	if got, want := samples(fake, work.passes[4]), []string{"t0 x1", "t1 x1", "A x1"}; !slices.Equal(got, want) {
		t.Errorf("the main pass samples %q, want %q", got, want)
	}
}

func TestAReadInAnOpenFrameKeepsTheSample(t *testing.T) {
	device, fake := fakeDevice()
	off := device.NewOffscreen(8, 8)
	sampleOnMain(t, device, off)
	off.ReadPixels() // the main pass stays pending

	off.Clear()
	off.ReadPixels()

	if got := releasedTextures(fake); got != 0 {
		t.Errorf("%d textures released with the frame open", got)
	}
	endMain(t, device)
	last := len(fake.submitted) - 1
	if got, want := fake.passNames(fake.submitted[1]), []string{"copy A>t0", "A clear 0+0"}; !slices.Equal(got, want) {
		t.Errorf("the second read encodes %q, want %q", got, want)
	}
	if got, want := samples(fake, fake.submitted[last].passes[0]), []string{"t0 x1"}; !slices.Equal(got, want) {
		t.Errorf("the main pass samples %q, want %q", got, want)
	}
}

func TestAWriteWithoutAMainSampleTakesNoSnapshot(t *testing.T) {
	device, fake := fakeDevice()
	off, other := device.NewOffscreen(8, 8), device.NewOffscreen(8, 8)
	beginMain(t, device)
	other.DrawImage(off, 0, 0, 1, render.FilterNearest)
	mark(off, 1)
	off.Clear()
	endMain(t, device)

	if got, want := fake.passNames(onlySubmission(t, fake)), []string{"B 0+1", "A 1+1", "A clear 2+0"}; !slices.Equal(got, want) {
		t.Errorf("passes %q, want %q", got, want)
	}
}

func TestTheModelShowsWhatAnOffscreenHeldWhenItWasDrawn(t *testing.T) {
	device := newDeviceOn(newCPUGPU(), deviceOptions{})
	drawsWhatItHeld(t, device)
}

// drawsWhatItHeld ends a frame on an offscreen standing in for a window, on
// which another was drawn and then drawn into again.
func drawsWhatItHeld(t *testing.T, device *Device) {
	t.Helper()
	window, off := device.NewOffscreen(8, 4).(*offscreen), device.NewOffscreen(4, 4)
	main, err := device.beginFrame(window.target.view, offscreenFormat, image.Pt(8, 4))
	if err != nil {
		t.Fatal(err)
	}
	off.FillRect(render.Box{X1: 4, Y1: 4}, red)
	main.DrawImage(off, 0, 0, 1, render.FilterNearest)
	off.Clear()
	off.FillRect(render.Box{X1: 4, Y1: 4}, green)
	main.DrawImage(off, 4, 0, 1, render.FilterNearest)
	if err := device.endFrame(); err != nil {
		t.Fatal(err)
	}

	got := window.ReadPixels()
	if first, second := got.RGBAAt(1, 1), got.RGBAAt(5, 1); first != red || second != green {
		t.Errorf("the window shows %v and %v, want %v then %v", first, second, red, green)
	}
}
