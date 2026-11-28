package wgpurender

import (
	"image"
	"math"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// pixels is the quad of an instance back in pixels of a width by height target.
func pixels(one instance, width, height int) [4]float64 {
	across := func(ndc float32) float64 { return (float64(ndc) + 1) / 2 * float64(width) }
	down := func(ndc float32) float64 { return (1 - float64(ndc)) / 2 * float64(height) }
	return [4]float64{across(one.quad[0]), down(one.quad[1]), across(one.quad[2]), down(one.quad[3])}
}

func TestQuadIsWholePixelsInsideTheClip(t *testing.T) {
	nan, huge := float32(math.NaN()), float32(1e30)
	tests := []struct {
		name string
		clip image.Rectangle
		draw func(canvas render.Canvas)
		want image.Rectangle // empty: nothing is recorded
	}{
		{"grown by one pixel", image.Rect(0, 0, 128, 96),
			func(canvas render.Canvas) {
				canvas.FillRect(render.Box{X0: 10.25, Y0: 20.5, X1: 30.5, Y1: 40.75}, opaque)
			},
			image.Rect(9, 19, 32, 42)},
		{"cut to the target", image.Rect(0, 0, 128, 96),
			func(canvas render.Canvas) { canvas.FillRect(render.Box{X0: -huge, Y0: -5, X1: huge, Y1: 200}, opaque) },
			image.Rect(0, 0, 128, 96)},
		{"cut to the clip", image.Rect(12, 24, 20, 30),
			func(canvas render.Canvas) { canvas.FillRect(render.Box{X0: 10, Y0: 20, X1: 30, Y1: 40}, opaque) },
			image.Rect(12, 24, 20, 30)},
		{"a slanted line", image.Rect(0, 0, 128, 96),
			func(canvas render.Canvas) { canvas.StrokeLine(10, 10, 40, 50, 10, opaque) },
			image.Rect(5, 6, 45, 54)},
		{"outside the target", image.Rect(0, 0, 128, 96),
			func(canvas render.Canvas) { canvas.FillRect(render.Box{X0: 130, Y0: 40, X1: 150, Y1: 60}, opaque) },
			image.Rectangle{}},
		{"no number", image.Rect(0, 0, 128, 96),
			func(canvas render.Canvas) { canvas.FillRect(render.Box{X0: nan, Y0: 1, X1: 8, Y1: 8}, opaque) },
			image.Rectangle{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := recorded(func(canvas render.Canvas) { test.draw(canvas.Sub(test.clip)) })

			if test.want.Empty() {
				if len(got) != 0 {
					t.Errorf("recorded %v", pixels(got[0], 128, 96))
				}
				return
			}
			if len(got) != 1 {
				t.Fatalf("%d instances, want 1", len(got))
			}
			want := [4]float64{float64(test.want.Min.X), float64(test.want.Min.Y), float64(test.want.Max.X), float64(test.want.Max.Y)}
			for i, edge := range pixels(got[0], 128, 96) {
				if math.Abs(edge-want[i]) > 1e-4 {
					t.Fatalf("quad %v, want %v", pixels(got[0], 128, 96), want)
				}
			}
		})
	}
}

func TestSubKeepsCoordinates(t *testing.T) {
	device, _ := fakeDevice()
	part := device.NewOffscreen(128, 96).Sub(image.Rect(20, 10, 60, 50))

	if got, want := part.Bounds(), image.Rect(20, 10, 60, 50); got != want {
		t.Errorf("Bounds %v, want %v", got, want)
	}
	box := render.Box{X0: 30, Y0: 20, X1: 40, Y1: 30}
	part.FillRect(box, opaque)

	if got := device.frame.offscreenInstances; len(got) != 1 || got[0].box != [4]float32{30, 20, 40, 30} {
		t.Errorf("instances %+v, want the box as given", got)
	}
	if got, want := part.Sub(image.Rect(0, 0, 128, 96)).Bounds(), part.Bounds(); got != want {
		t.Errorf("a wider Sub of a Sub: %v, want %v", got, want)
	}
}

func TestSubOfDisjointClipsRecordsNothing(t *testing.T) {
	got := recorded(func(canvas render.Canvas) {
		nothing := canvas.Sub(image.Rect(0, 0, 10, 10)).Sub(image.Rect(20, 20, 30, 30))
		if !nothing.Bounds().Empty() {
			t.Errorf("Bounds %v, want empty", nothing.Bounds())
		}
		everything := render.Box{X0: -100, Y0: -100, X1: 200, Y1: 200}
		nothing.FillRect(everything, opaque)
		nothing.FillRoundRect(everything, 8, render.CornersAll, opaque, opaque)
		nothing.StrokeRoundRect(everything, 8, 2, opaque)
		nothing.StrokeLine(0, 0, 100, 90, 5, opaque)
	})
	if len(got) != 0 {
		t.Errorf("recorded %d instances", len(got))
	}
}
