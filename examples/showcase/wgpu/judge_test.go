package main

import (
	"image"
	"image/color"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// An accent bar clipped out of a rounded row has one color all round, so at the
// first row of a corner arc the golden has no edge while the renderer, which
// covers the arc by distance, is a step short of it. That pixel is on the arc
// of a rounded shape and is held to one step more than the noise floor, and
// only there.
func TestJudgeAcceptsABareArcPixelOfARoundedShapeWithinOneStepOfTheFloor(t *testing.T) {
	accent := color.RGBA{232, 138, 166, 255}
	bounds := image.Rect(0, 0, 20, 20)
	rounded := rendertest.FillRoundRect{Clip: bounds, Box: render.Box{X1: 20, Y1: 20}, Radius: 8, Corners: render.CornersAll}
	// A pixel on the arc of the bottom left corner, whose center is (8, 12).
	onArc, inside := image.Pt(0, 12), image.Pt(10, 10)
	tests := []struct {
		name   string
		ops    []rendertest.Op
		at     image.Point
		step   uint8
		strays int
	}{
		{"on the arc, one step over the floor", []rendertest.Op{rounded}, onArc, 3, 0},
		{"on the arc, two steps over the floor", []rendertest.Op{rounded}, onArc, 4, 1},
		{"on the arc of no call", nil, onArc, 3, 1},
		{"inside the shape, away from its arcs", []rendertest.Op{rounded}, inside, 3, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			want := image.NewRGBA(bounds)
			for y := range 20 {
				for x := range 20 {
					want.SetRGBA(x, y, accent)
				}
			}
			got := image.NewRGBA(bounds)
			copy(got.Pix, want.Pix)
			shorter := accent
			shorter.R -= test.step
			got.SetRGBA(test.at.X, test.at.Y, shorter)
			strays, _ := judge(got, want, test.ops)
			if len(strays) != test.strays {
				t.Errorf("strays %v, want %d", strays, test.strays)
			}
		})
	}
}
