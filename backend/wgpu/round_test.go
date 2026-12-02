//go:build (darwin || linux) && (amd64 || arm64)

package wgpurender

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// roundCall is one rounded fill, or with a width above zero one rounded
// outline.
type roundCall struct {
	box           render.Box
	radius, width float32
	corners       render.Corners
	top, bottom   color.RGBA
}

func (call roundCall) draw(canvas render.Canvas) {
	if call.width > 0 {
		canvas.StrokeRoundRect(call.box, call.radius, call.width, call.top)
		return
	}
	canvas.FillRoundRect(call.box, call.radius, call.corners, call.top, call.bottom)
}

// clamped is the radius and the width that hold in the box of the call: a whole
// radius of at least one and at most half the shorter side, and a width of at
// most half the shorter side.
func (call roundCall) clamped() (radius, width float64) {
	side := float64(min(call.box.X1-call.box.X0, call.box.Y1-call.box.Y0))
	radius = min(max(1, math.Round(float64(call.radius))), math.Floor(side/2))
	return radius, min(float64(call.width), side/2)
}

// pixel is what the call leaves on a transparent pixel, in the steps of 8 bits.
func (call roundCall) pixel(x, y int) [4]float64 {
	spot := point{float64(x) + 0.5, float64(y) + 0.5}
	radius, width := call.clamped()
	corners := call.corners
	bottom := call.bottom
	if call.width > 0 {
		corners, bottom = render.CornersAll, call.top
	}
	covered := roundCoverage(spot, float64(call.box.X0), float64(call.box.Y0),
		float64(call.box.X1), float64(call.box.Y1), radius, corners, width)
	y0, y1 := float64(call.box.Y0), float64(call.box.Y1)
	t := min(max((spot.y-y0)/max(y1-y0, 1), 0), 1)
	from := [4]uint8{call.top.R, call.top.G, call.top.B, call.top.A}
	to := [4]uint8{bottom.R, bottom.G, bottom.B, bottom.A}
	var want [4]float64
	for channel := range want {
		want[channel] = (float64(from[channel]) + (float64(to[channel])-float64(from[channel]))*t) * covered
	}
	return want
}

var white = color.RGBA{255, 255, 255, 255}

func fillCall(box render.Box, radius float32, corners render.Corners) roundCall {
	return roundCall{box: box, radius: radius, corners: corners, top: white, bottom: white}
}

func ringCall(box render.Box, radius, width float32) roundCall {
	return roundCall{box: box, radius: radius, width: width, corners: render.CornersAll, top: white, bottom: white}
}

func TestRoundRectCoverageMatchesTheAnalyticModel(t *testing.T) {
	var (
		wholeBox = render.Box{X0: 5, Y0: 6, X1: 105, Y1: 82}
		fraction = render.Box{X0: 5.25, Y0: 6.5, X1: 104.75, Y1: 81.8}
		odd      = render.Box{X0: 10.3, Y0: 9.1, X1: 83.3, Y1: 32.1}
	)
	var calls []roundCall
	for corners := render.Corners(1); corners <= render.CornersAll; corners++ {
		calls = append(calls, fillCall(wholeBox, 17, corners), fillCall(fraction, 12, corners))
	}
	for _, radius := range []float32{1, 1.4, 4.6, 11, 100, float32(math.Inf(1))} {
		calls = append(calls, fillCall(odd, radius, render.CornersAll), ringCall(odd, radius, 2))
	}
	for _, width := range []float32{0.5, 1, 2.5, 7, 11.25, 11.5, 40} {
		calls = append(calls, ringCall(odd, 4, width), ringCall(fraction, 20, width))
	}
	calls = append(calls,
		roundCall{box: fraction, radius: 24, corners: render.CornersAll, top: white},
		roundCall{box: wholeBox, radius: 9, corners: render.CornersTop,
			top: color.RGBA{200, 100, 0, 255}, bottom: color.RGBA{0, 40, 90, 128}})
	offscreen := openDevice(t).NewOffscreen(128, 96)
	for _, call := range calls {
		t.Run(fmt.Sprintf("%v r%v w%v c%d", call.box, call.radius, call.width, call.corners), func(t *testing.T) {
			offscreen.Clear()
			call.draw(offscreen)

			got := offscreen.ReadPixels()

			for y := range 96 {
				for x := range 128 {
					want, found := call.pixel(x, y), got.RGBAAt(x, y)
					for channel, value := range [4]uint8{found.R, found.G, found.B, found.A} {
						if math.Abs(float64(value)-want[channel]) > 1 {
							t.Fatalf("pixel %d,%d = %v, want %.2f", x, y, found, want)
						}
					}
				}
			}
		})
	}
}

// covered is the area in pixels that the alpha of a picture adds up to, and how
// far off that sum may be for being stored in 8 bits: half a step for each
// pixel covered in part.
func covered(picture *image.RGBA) (area, stored float64) {
	sum, partial := 0, 0
	for i := 3; i < len(picture.Pix); i += 4 {
		sum += int(picture.Pix[i])
		if picture.Pix[i] != 0 && picture.Pix[i] != 255 {
			partial++
		}
	}
	return float64(sum) / 255, float64(partial) * 0.5 / 255
}

// roundArea is the area of a box of width by height whose rounded corners each
// lose what their quarter circle leaves of its square.
func roundArea(width, height, radius float64, corners render.Corners) float64 {
	lost := (1 - math.Pi/4) * radius * radius
	area := width * height
	for _, corner := range []render.Corners{render.CornerTL, render.CornerTR, render.CornerBR, render.CornerBL} {
		if corners&corner != 0 {
			area -= lost
		}
	}
	return area
}

// The area is held to 0.5% of itself, plus what 8 bits cannot tell: in a ring
// half a pixel wide most pixels are half covered, and each is stored as 128 of
// 255, which alone is 0.4% too much. The user approved this allowance for
// storage on 2026-11-28.
func TestRoundRectAreaIsAnalytic(t *testing.T) {
	wholeBox := render.Box{X0: 5, Y0: 6, X1: 105, Y1: 82}
	fraction := render.Box{X0: 5.25, Y0: 6.5, X1: 104.75, Y1: 81.8}
	var calls []roundCall
	for _, box := range []render.Box{wholeBox, fraction} {
		for _, radius := range []float32{1, 6, 20, 38} {
			calls = append(calls, fillCall(box, radius, render.CornersAll), fillCall(box, radius, render.CornersTop),
				fillCall(box, radius, render.CornerBR))
			for _, width := range []float32{0.5, 1, 2.5, 8, 25} {
				calls = append(calls, ringCall(box, radius, width))
			}
		}
	}
	offscreen := openDevice(t).NewOffscreen(128, 96)
	for _, call := range calls {
		t.Run(fmt.Sprintf("%v r%v w%v c%d", call.box, call.radius, call.width, call.corners), func(t *testing.T) {
			offscreen.Clear()
			call.draw(offscreen)

			got, stored := covered(offscreen.ReadPixels())

			radius, width := call.clamped()
			across, down := float64(call.box.X1-call.box.X0), float64(call.box.Y1-call.box.Y0)
			want := roundArea(across, down, radius, call.corners)
			if width > 0 {
				want -= roundArea(across-2*width, down-2*width, max(radius-width, 0), call.corners)
			}
			if math.Abs(got-want) > want*0.005+stored {
				t.Errorf("area %.2f, want %.2f within 0.5%% and %.2f of storage (off by %.3f%%)", got, want, stored, (got-want)/want*100)
			}
		})
	}
}

func TestWholeStraightEdgesAreExact(t *testing.T) {
	const radius = 4
	box := render.Box{X0: 8, Y0: 8, X1: 40, Y1: 32}
	offscreen := openDevice(t).NewOffscreen(48, 40)
	for _, call := range []roundCall{fillCall(box, radius, render.CornersAll), ringCall(box, radius, 3)} {
		t.Run(fmt.Sprintf("w%v", call.width), func(t *testing.T) {
			offscreen.Clear()
			call.draw(offscreen)

			got := offscreen.ReadPixels()

			for y := range 40 {
				for x := range 48 {
					inBox := x >= 8 && x < 40 && y >= 8 && y < 32
					inCorner := inBox && (x < 8+radius || x >= 40-radius) && (y < 8+radius || y >= 32-radius)
					inner := call.width > 0 && x >= 11 && x < 37 && y >= 11 && y < 29
					alpha := got.RGBAAt(x, y).A
					switch {
					case !inCorner:
						want := uint8(0)
						if inBox && !inner {
							want = 255
						}
						if alpha != want {
							t.Fatalf("pixel %d,%d has alpha %d, want exactly %d", x, y, alpha, want)
						}
					case call.width == 0:
						// A pixel half a pixel or more inside the arc is full.
						centreX, centreY := 40.0-radius, 32.0-radius
						if x < 8+radius {
							centreX = 8 + radius
						}
						if y < 8+radius {
							centreY = 8 + radius
						}
						if math.Hypot(float64(x)+0.5-centreX, float64(y)+0.5-centreY) <= radius-0.5 && alpha != 255 {
							t.Fatalf("pixel %d,%d inside the arc has alpha %d, want 255", x, y, alpha)
						}
					}
				}
			}
		})
	}
}
