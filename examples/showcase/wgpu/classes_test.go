package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/wgpubackend"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// textNoiseFloor is the noise of text: the toolkit draws a string in two
// passes, and a pixel both blend over is rounded once more than the noise floor
// counts.
const textNoiseFloor = wgpubackend.NoiseFloor + 1

// class is a reason the two renderers may differ by more than noise, in the
// order a pixel of several is counted by.
type class int

const (
	iconClass class = iota
	pictureClass
	roundedClass
	pathClass
	textClass
	classCount
)

var classNames = [classCount]string{"icons", "pictures", "rounded", "paths", "text"}

// mipmapBelow is the scale under which Ebitengine draws a picture, filtered
// linearly, from a copy it has filtered down to half the size or less (its
// mipmaps). The renderer takes the closest texels of the picture itself, as
// render.FilterLinear says. With Ebitengine's mipmaps off, its images shot has
// the medium picture of the renderer exactly and the small one within 1
// (2026-11-30, lavapipe).
const mipmapBelow = 0.5

// arcReach is how far from the arc of a rounded corner a pixel may differ.
const arcReach = 1.5

// allowance is where a call of one class may differ. In area, the pixels it
// holds: all of them when has is nil. Any class but text asks the pixel to be
// next to a change of color in the picture and in the golden alike, so that the
// inside of a shape, and an edge that one of the two has not, may not differ.
// The arc of a rounded corner (arc) is the one place where the golden may have no
// edge, see arcBareLimit.
type allowance struct {
	class class
	area  image.Rectangle
	has   func(at image.Point) bool
	arc   bool
}

// arcBareLimit is how far a pixel on the arc of a rounded corner may differ
// where the golden has no edge. The renderer covers the first row of an arc by
// distance, a pixel a little short of full, where the reference's corner mask of
// a large radius covers it fully: next to a shape of one color all round, such as
// the accent bar of a selected row, that is a step of 3 and no edge in the golden.
const arcBareLimit = wgpubackend.NoiseFloor + 1

// covered is the box of whole pixels within one of the rectangle from (x0, y0)
// to (x1, y1), as far as clip lets a call paint.
func covered(x0, y0, x1, y1 float64, clip image.Rectangle) image.Rectangle {
	return image.Rect(int(math.Floor(x0))-1, int(math.Floor(y0))-1,
		int(math.Ceil(x1))+1, int(math.Ceil(y1))+1).Intersect(clip)
}

// rim is where a rounded shape differs: within one pixel of its straight edges,
// which are width wide for an outline and nothing for a fill, and within
// arcReach of the arcs of the corners it rounds, an outline's on both its sides.
// Its inside is held to noise.
func rim(box render.Box, radius, width float64, rounded render.Corners, clip image.Rectangle) []allowance {
	x0, y0, x1, y1 := float64(box.X0), float64(box.Y0), float64(box.X1), float64(box.Y1)
	radius = max(min(radius, (x1-x0)/2, (y1-y0)/2), 0)
	// of is the radius of a corner, nothing for one left square.
	of := func(corner render.Corners) float64 {
		if rounded&corner == 0 {
			return 0
		}
		return radius
	}
	var found []allowance
	for _, edge := range [][4]float64{
		{x0 + of(render.CornerTL), y0, x1 - of(render.CornerTR), y0 + width},
		{x0 + of(render.CornerBL), y1 - width, x1 - of(render.CornerBR), y1},
		{x0, y0 + of(render.CornerTL), x0 + width, y1 - of(render.CornerBL)},
		{x1 - width, y0 + of(render.CornerTR), x1, y1 - of(render.CornerBR)},
	} {
		found = append(found, allowance{class: roundedClass, area: covered(edge[0], edge[1], edge[2], edge[3], clip)})
	}
	for _, corner := range []struct {
		which render.Corners
		// x and y are the corner of the box, and towardX and towardY point from
		// it into the box.
		x, y, towardX, towardY float64
	}{
		{render.CornerTL, x0, y0, 1, 1}, {render.CornerTR, x1, y0, -1, 1},
		{render.CornerBL, x0, y1, 1, -1}, {render.CornerBR, x1, y1, -1, -1},
	} {
		r := of(corner.which)
		if r == 0 {
			continue
		}
		centreX, centreY := corner.x+corner.towardX*r, corner.y+corner.towardY*r
		found = append(found, allowance{
			class: roundedClass,
			arc:   true,
			area: covered(min(corner.x, centreX), min(corner.y, centreY),
				max(corner.x, centreX), max(corner.y, centreY), clip),
			has: func(at image.Point) bool {
				away := math.Hypot(float64(at.X)+0.5-centreX, float64(at.Y)+0.5-centreY)
				return away >= r-width-arcReach && away <= r+arcReach
			},
		})
	}
	return found
}

// path is within one pixel of the box of the points of a path, control points
// too, so of every curve of it, grown by reach.
func path(segments []render.Segment, reach float64, clip image.Rectangle) []allowance {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	pointsOf := map[render.Verb]int{render.VerbMove: 1, render.VerbLine: 1, render.VerbCubic: 3}
	for _, segment := range segments {
		for i := range pointsOf[segment.Verb] {
			x, y := float64(segment.Coords[2*i]), float64(segment.Coords[2*i+1])
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
		}
	}
	if x0 > x1 {
		return nil
	}
	return []allowance{{class: pathClass, area: covered(x0-reach, y0-reach, x1+reach, y1+reach, clip)}}
}

// allowances are where a call may make the two renderers differ by more than
// noise. A call of a kind that is not listed may not.
func allowances(op rendertest.Op) []allowance {
	switch op := op.(type) {
	case rendertest.FillRoundRect:
		return rim(op.Box, float64(op.Radius), 0, op.Corners, op.Clip)
	case rendertest.StrokeRoundRect:
		return rim(op.Box, float64(op.Radius), float64(op.Width), render.CornersAll, op.Clip)
	case rendertest.FillPath:
		return path(op.Segments, 0, op.Clip)
	case rendertest.StrokePath:
		// A miter reaches half the width times its limit from the line.
		reach := float64(op.Stroke.Width) / 2 * max(float64(op.Stroke.MiterLimit), 1)
		return path(op.Segments, reach, op.Clip)
	case rendertest.DrawText:
		metrics := op.Face.Metrics()
		area := covered(op.Left, op.Top, op.Left+op.Face.Measure(op.Text), op.Top+metrics.Ascent+metrics.Descent, op.Clip)
		return []allowance{{class: textClass, area: area}}
	case rendertest.DrawMask:
		return maskAllowances(op)
	case rendertest.DrawImage:
		// Which shows on the edges inside the picture.
		if op.Filter != render.FilterLinear || op.Scale >= mipmapBelow {
			return nil
		}
		size := op.Image.Bounds().Size()
		area := covered(op.Left, op.Top, op.Left+float64(size.X)*op.Scale, op.Top+float64(size.Y)*op.Scale, op.Clip)
		return []allowance{{class: pictureClass, area: area}}
	}
	return nil
}

// maskAllowances are those of the calls that painted the mask, such as the
// paths of an icon, where the mask is drawn.
func maskAllowances(op rendertest.DrawMask) []allowance {
	mask, ok := op.Mask.(*recordingOffscreen)
	if !ok {
		return nil
	}
	shift := image.Pt(int(math.Round(op.Left)), int(math.Round(op.Top)))
	var found []allowance
	for _, painted := range *mask.ops {
		for _, one := range allowances(painted) {
			inMask := one
			found = append(found, allowance{
				class: iconClass,
				area:  inMask.area.Add(shift).Intersect(op.Clip),
				has: func(at image.Point) bool {
					return inMask.has == nil || inMask.has(at.Sub(shift))
				},
			})
		}
	}
	return found
}

// TestShowcaseDiffersOnlyOnRoundedPathAndTextOps holds the class of every
// difference, which the limits of a shot cannot: they count pixels anywhere, so
// a wrong fill of the same size as the rough edges would pass them. Every pixel
// beyond the noise floor is on an edge, in the picture and the golden alike, of
// the rim of a rounded shape, of a path, drawn directly or through a mask, or
// inside a picture drawn below half its size; or it is on text, by one step. With
// -v it logs how many each class took, shot by shot.
func TestShowcaseDiffersOnlyOnRoundedPathAndTextOps(t *testing.T) {
	opened := openedHidden(t)
	for _, taken := range shell.Shots() {
		t.Run(taken.Name, func(t *testing.T) {
			plain := renderShot(t, opened, taken)
			recording := &recordingDevice{Device: opened.Device}
			recorded := opened
			recorded.Device = recording
			got := renderShot(t, recorded, taken)
			if !bytes.Equal(got.Pix, plain.Pix) {
				t.Fatal("recording the calls changed the picture")
			}
			if len(recording.read) == 0 {
				t.Fatal("no calls were recorded")
			}
			want := goldenOf(t, taken.Name)
			found, byClass := judge(got, want, recording.read)
			var counted []string
			for one, count := range byClass {
				counted = append(counted, fmt.Sprintf("%s %d", classNames[one], count))
			}
			t.Logf("%-22s beyond the noise floor, by class: %s, outside every class %d",
				taken.Name, strings.Join(counted, ", "), len(found))
			for _, at := range found[:min(len(found), 5)] {
				t.Errorf("pixel %v is %v, the golden %v, where no call may differ by that",
					at, got.RGBAAt(at.X, at.Y), want.RGBAAt(at.X, at.Y))
			}
			if len(found) > 5 {
				t.Errorf("%d such pixels in all", len(found))
			}
		})
	}
}

// judge takes each pixel beyond the noise floor by the first class that may
// differ there, and returns those no call of ops may differ at as strays.
func judge(got, want *image.RGBA, ops []rendertest.Op) (strays []image.Point, byClass [classCount]int) {
	// in marks the pixels each class holds.
	var in [classCount]*image.Alpha
	for one := range in {
		in[one] = image.NewAlpha(got.Rect)
	}
	// arcs marks the pixels on the arc of a rounded corner.
	arcs := image.NewAlpha(got.Rect)
	for _, op := range ops {
		for _, one := range allowances(op) {
			area := one.area.Intersect(got.Rect)
			for y := area.Min.Y; y < area.Max.Y; y++ {
				for x := area.Min.X; x < area.Max.X; x++ {
					if one.has == nil || one.has(image.Pt(x, y)) {
						in[one.class].SetAlpha(x, y, color.Alpha{A: 255})
						if one.arc {
							arcs.SetAlpha(x, y, color.Alpha{A: 255})
						}
					}
				}
			}
		}
	}
	for y := range got.Rect.Dy() {
		for x := range got.Rect.Dx() {
			apart := gap(got.RGBAAt(x, y), want.RGBAAt(x, y))
			if apart <= wgpubackend.NoiseFloor {
				continue
			}
			edge := onEdge(got, x, y) && onEdge(want, x, y)
			bareArc := apart <= arcBareLimit && arcs.AlphaAt(x, y).A != 0
			taken := classCount
			for one := range classCount {
				may := edge
				if one == textClass {
					may = apart <= textNoiseFloor
				}
				if one == roundedClass {
					may = edge || bareArc
				}
				if may && in[one].AlphaAt(x, y).A != 0 {
					taken = one
					break
				}
			}
			if taken == classCount {
				strays = append(strays, image.Pt(x, y))
				continue
			}
			byClass[taken]++
		}
	}
	return strays, byClass
}

// onEdge reports whether a neighbor of the pixel differs from it by more than
// the noise floor.
func onEdge(picture *image.RGBA, x, y int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			at := image.Pt(x+dx, y+dy)
			if at.In(picture.Rect) && gap(picture.RGBAAt(x, y), picture.RGBAAt(at.X, at.Y)) > wgpubackend.NoiseFloor {
				return true
			}
		}
	}
	return false
}

func gap(a, b color.RGBA) int {
	widest := 0
	for _, pair := range [4][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}, {a.A, b.A}} {
		widest = max(widest, int(max(pair[0], pair[1])-min(pair[0], pair[1])))
	}
	return widest
}
