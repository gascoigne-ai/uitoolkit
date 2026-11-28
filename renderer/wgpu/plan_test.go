package wgpurender

import (
	"image/color"
	"math"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// planned is what tells one branch of the reference from another.
type planned struct {
	shape   shape
	aa      aaRule
	corners render.Corners
	// gradient is whether the color changes with the height.
	gradient bool
	params   [4]float32
}

// recorded draws on a 128 by 96 offscreen and returns what was recorded.
func recorded(draw func(canvas render.Canvas)) []instance {
	device, _ := fakeDevice()
	draw(device.NewOffscreen(128, 96))
	return device.frame.offscreenInstances
}

func TestPlanFollowsTheReferenceBranches(t *testing.T) {
	var (
		red      = color.RGBA{200, 0, 0, 255}
		blue     = color.RGBA{0, 0, 200, 255}
		whole    = render.Box{X0: 4, Y0: 4, X1: 28, Y1: 22}
		fraction = render.Box{X0: 4.5, Y0: 4, X1: 28.5, Y1: 22}
		none     []planned
	)
	tests := []struct {
		name string
		draw func(canvas render.Canvas)
		want []planned
	}{
		{"a whole fill", func(canvas render.Canvas) { canvas.FillRect(whole, red) },
			[]planned{{shape: shapeRect, aa: aaCentre}}},
		{"a fractional fill", func(canvas render.Canvas) { canvas.FillRect(fraction, red) },
			[]planned{{shape: shapeRect, aa: aaVector8}}},
		{"a whole gradient", func(canvas render.Canvas) { canvas.FillRectGradient(whole, red, blue) },
			[]planned{{shape: shapeRect, aa: aaCentre, gradient: true}}},
		{"a fractional gradient", func(canvas render.Canvas) { canvas.FillRectGradient(fraction, red, blue) },
			[]planned{{shape: shapeRect, aa: aaTriangles4, gradient: true}}},
		{"a fractional gradient of one color", func(canvas render.Canvas) { canvas.FillRectGradient(fraction, red, red) },
			[]planned{{shape: shapeRect, aa: aaTriangles4}}},
		{"a whole border", func(canvas render.Canvas) { canvas.StrokeRect(whole, 2, red) },
			[]planned{{shape: shapeFrame, aa: aaCentre, params: [4]float32{0, 0, 2}}}},
		{"a border of fractional width", func(canvas render.Canvas) { canvas.StrokeRect(whole, 1.5, red) },
			[]planned{{shape: shapeFrame, aa: aaVector8, params: [4]float32{0, 0, 1.5}}}},
		{"a fractional border", func(canvas render.Canvas) { canvas.StrokeRect(fraction, 2, red) },
			[]planned{{shape: shapeFrame, aa: aaVector8, params: [4]float32{0, 0, 2}}}},
		{"a border as wide as the box less itself is a fill", func(canvas render.Canvas) { canvas.StrokeRect(whole, 9, red) },
			[]planned{{shape: shapeRect, aa: aaCentre}}},
		{"a border of no width", func(canvas render.Canvas) { canvas.StrokeRect(whole, 0, red) }, none},

		{"a line", func(canvas render.Canvas) { canvas.StrokeLine(4, 4, 20, 4, 1, red) },
			[]planned{{shape: shapeLine, aa: aaVector8, params: [4]float32{20, 4.5, 4, 4.5}}}},
		{"a line of no length", func(canvas render.Canvas) { canvas.StrokeLine(4, 4, 4, 4, 3, red) }, none},
		{"a line of no width", func(canvas render.Canvas) { canvas.StrokeLine(4, 4, 20, 4, 0, red) }, none},

		{"a color of nothing", func(canvas render.Canvas) { canvas.FillRect(whole, color.RGBA{}) }, none},
		{"two colors of nothing", func(canvas render.Canvas) {
			canvas.FillRoundRect(whole, 8, render.CornersAll, color.RGBA{}, color.RGBA{})
		}, none},
		{"a color of no alpha adds light", func(canvas render.Canvas) { canvas.FillRect(whole, color.RGBA{R: 40}) },
			[]planned{{shape: shapeRect, aa: aaCentre}}},
		{"a fade to nothing", func(canvas render.Canvas) { canvas.FillRectGradient(whole, red, color.RGBA{}) },
			[]planned{{shape: shapeRect, aa: aaCentre, gradient: true}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			expectPlanned(t, recorded(test.draw), test.want)
		})
	}
}

func expectPlanned(t *testing.T, got []instance, want []planned) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%d instances, want %d", len(got), len(want))
	}
	for i, one := range got {
		found := planned{one.kind.shape(), one.kind.aa(), one.kind.corners(), one.kind.gradient(), one.params}
		if found != want[i] {
			t.Errorf("instance %+v, want %+v", found, want[i])
		}
	}
}

// A rounded shape is one instance of the signed distance rule, with its radius
// and width clamped, or one of the square calls.
func TestRoundRectBranches(t *testing.T) {
	var (
		red      = color.RGBA{200, 0, 0, 255}
		blue     = color.RGBA{0, 0, 200, 255}
		whole    = render.Box{X0: 4, Y0: 4, X1: 28, Y1: 22}
		fraction = render.Box{X0: 4.5, Y0: 4, X1: 28.5, Y1: 22}
		odd      = render.Box{X0: 4, Y0: 4, X1: 28, Y1: 15.5}
		notANum  = float32(math.NaN())
		infinite = float32(math.Inf(1))
		none     []planned
	)
	fill := func(box render.Box, radius float32, corners render.Corners, top, bottom color.RGBA) func(render.Canvas) {
		return func(canvas render.Canvas) { canvas.FillRoundRect(box, radius, corners, top, bottom) }
	}
	stroke := func(box render.Box, radius, width float32) func(render.Canvas) {
		return func(canvas render.Canvas) { canvas.StrokeRoundRect(box, radius, width, red) }
	}
	rounded := func(corners render.Corners, gradient bool, radius float32) []planned {
		return []planned{{shape: shapeRoundFill, aa: aaSDF, corners: corners, gradient: gradient, params: [4]float32{radius}}}
	}
	ring := func(radius, width float32) []planned {
		return []planned{{shape: shapeRing, aa: aaSDF, corners: render.CornersAll, params: [4]float32{radius, 0, width}}}
	}
	square := func(rule aaRule, gradient bool) []planned {
		return []planned{{shape: shapeRect, aa: rule, gradient: gradient}}
	}
	frame := []planned{{shape: shapeFrame, aa: aaCentre, params: [4]float32{0, 0, 2}}}
	tests := []struct {
		name string
		draw func(canvas render.Canvas)
		want []planned
	}{
		{"a radius above half a side", fill(whole, 30, render.CornersAll, red, red), rounded(render.CornersAll, false, 9)},
		{"an infinite radius", fill(whole, infinite, render.CornersAll, red, red), rounded(render.CornersAll, false, 9)},
		{"half an odd side is cut to whole pixels", fill(odd, 30, render.CornersAll, red, red), rounded(render.CornersAll, false, 5)},
		{"a fractional radius is rounded", fill(whole, 4.4, render.CornersTop, red, blue), rounded(render.CornersTop, true, 4)},
		{"a fractional box", fill(fraction, 4, render.CornerBR, red, red), rounded(render.CornerBR, false, 4)},
		{"a huge radius of a huge box", fill(render.Box{X1: 1e9, Y1: 1e9}, 1e8, render.CornersAll, red, red),
			rounded(render.CornersAll, false, 1e8)},

		{"a fill of radius below one", fill(fraction, 0.5, render.CornersAll, red, red), square(aaVector8, false)},
		{"a fill of radius below one in two colors", fill(fraction, 0.5, render.CornersAll, red, blue), square(aaTriangles4, true)},
		{"a fill of a radius that is not a number", fill(whole, notANum, render.CornersAll, red, red), square(aaCentre, false)},
		{"a fill of no corner", fill(fraction, 8, 0, red, red), square(aaVector8, false)},
		{"a box too small to round is a gradient even in one color",
			fill(render.Box{X0: 4.5, Y0: 4, X1: 6, Y1: 22}, 8, render.CornersAll, red, red), square(aaTriangles4, false)},
		{"a fill of no color", fill(whole, 8, render.CornersAll, color.RGBA{}, color.RGBA{}), none},

		{"an outline keeps the fraction of its width", stroke(whole, 8, 2.5), ring(8, 2.5)},
		{"a width below one", stroke(whole, 8, 0.5), ring(8, 0.5)},
		{"a width above the radius is kept", stroke(whole, 3, 5), ring(3, 5)},
		{"a width above half a side", stroke(whole, 8, 40), ring(8, 9)},
		{"an infinite width", stroke(odd, 8, infinite), ring(5, 5.75)},
		{"an outline of radius below one", stroke(whole, 0.5, 2), frame},
		{"an outline of a radius that is not a number", stroke(whole, notANum, 2), frame},
		{"an outline of a box too small", stroke(render.Box{X0: 4, Y0: 4, X1: 5, Y1: 22}, 8, 1), square(aaCentre, false)},
		{"an outline of no width", stroke(whole, 8, 0), none},
		{"an outline of a width that is not a number", stroke(whole, 8, notANum), none},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			expectPlanned(t, recorded(test.draw), test.want)
		})
	}
}

func TestColorsArePackedAsGiven(t *testing.T) {
	got := recorded(func(canvas render.Canvas) {
		canvas.FillRectGradient(render.Box{X1: 4, Y1: 4}, color.RGBA{1, 2, 3, 4}, color.RGBA{250, 251, 252, 2})
	})
	if len(got) != 1 || got[0].top != 0x04030201 || got[0].bottom != 0x02fcfbfa {
		t.Errorf("instances %+v, want the bytes red first, not multiplied by alpha", got)
	}
}

// An upside down box still covers its rectangle, and every vertex of the
// reference's gradient then takes the top color.
func TestAnInvertedBoxIsNormalised(t *testing.T) {
	got := recorded(func(canvas render.Canvas) {
		canvas.FillRectGradient(render.Box{X0: 20, Y0: 30, X1: 4, Y1: 6}, opaque, color.RGBA{A: 255})
	})
	if len(got) != 1 {
		t.Fatalf("%d instances, want 1", len(got))
	}
	if want := [4]float32{4, 6, 20, 30}; got[0].box != want || got[0].top != got[0].bottom || got[0].kind.gradient() {
		t.Errorf("box %v colors %#x %#x, want %v and the top color alone", got[0].box, got[0].top, got[0].bottom, want)
	}
}

// The corners of a line are those of the reference's stroker, snapped to the
// 256ths of a pixel its rasteriser works in, in the order the shader's edge
// tests take them.
func TestALineIsItsFourSnappedCorners(t *testing.T) {
	got := recorded(func(canvas render.Canvas) { canvas.StrokeLine(70, 52, 124, 90, 8, opaque) })
	if len(got) != 1 {
		t.Fatalf("%d instances, want 1", len(got))
	}
	one := got[0]
	corners := [8]float32{one.box[0], one.box[1], one.box[2], one.box[3], one.params[0], one.params[1], one.params[2], one.params[3]}
	for _, value := range corners {
		if value*256 != float32(int32(value*256)) {
			t.Fatalf("corners %v are not whole 256ths", corners)
		}
	}
	// n is the normal (-38, 54)/66.03 times 4: (-2.302, 3.271).
	if want := [8]float32{72.30078125, 48.73046875, 126.30078125, 86.73046875, 121.69921875, 93.26953125, 67.69921875, 55.26953125}; corners != want {
		t.Errorf("corners %v, want %v", corners, want)
	}
}
