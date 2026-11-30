package main

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// wrongFill adds a patch of a wrong color inside every rounded fill that
// patch picks one for.
type wrongFill struct {
	render.Canvas
	patch func(box render.Box, radius float32) (render.Box, bool)
}

func (faulty wrongFill) FillRoundRect(box render.Box, radius float32, corners render.Corners, top, bottom color.RGBA) {
	faulty.Canvas.FillRoundRect(box, radius, corners, top, bottom)
	if patch, ok := faulty.patch(box, radius); ok {
		wrong := color.RGBA{R: top.R, G: top.G ^ 0x30, B: top.B, A: 255}
		faulty.Canvas.FillRect(patch, wrong)
	}
}

// insideAButton is a patch left of the label of a button.
func insideAButton(box render.Box, _ float32) (render.Box, bool) {
	width, height := box.X1-box.X0, box.Y1-box.Y0
	return render.Box{X0: box.X0 + 8, Y0: box.Y0 + 6, X1: box.X0 + 14, Y1: box.Y0 + 10},
		width >= 60 && width <= 140 && height >= 20 && height <= 40
}

// middleOf is a patch of four by four pixels in the middle of box.
func middleOf(box render.Box) render.Box {
	middleX, middleY := (box.X0+box.X1)/2, (box.Y0+box.Y1)/2
	return render.Box{X0: middleX - 2, Y0: middleY - 2, X1: middleX + 2, Y1: middleY + 2}
}

// insideACircle is a patch in the middle of a circle, such as a knob.
func insideACircle(box render.Box, radius float32) (render.Box, bool) {
	width, height := box.X1-box.X0, box.Y1-box.Y0
	return middleOf(box), width == height && height >= 10 && 2*radius >= width
}

// insideAPill is a patch in the middle of a pill, such as the track of a
// switch.
func insideAPill(box render.Box, radius float32) (render.Box, bool) {
	width, height := box.X1-box.X0, box.Y1-box.Y0
	return middleOf(box), width > height && height >= 10 && width <= 80 && 2*radius >= height
}

// hollowIcons clears the solid inside of every mask that is drawn.
type hollowIcons struct {
	render.Canvas
	device render.Device
}

func (faulty hollowIcons) DrawMask(mask render.Image, left, top float64, clr color.RGBA) {
	picture := mask.(render.Offscreen).ReadPixels()
	hollow := image.NewRGBA(picture.Rect)
	copy(hollow.Pix, picture.Pix)
	solid := func(x, y int) bool {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if picture.RGBAAt(x+dx, y+dy).A != 255 {
					return false
				}
			}
		}
		return true
	}
	for y := range picture.Rect.Dy() {
		for x := range picture.Rect.Dx() {
			if solid(x, y) {
				hollow.SetRGBA(x, y, color.RGBA{})
			}
		}
	}
	faulty.Canvas.DrawMask(faulty.device.NewImage(hollow), left, top, clr)
}

// shiftedPicture draws the picture of one width, in pixels as drawn, one pixel
// to the right.
type shiftedPicture struct {
	render.Canvas
	width float64
}

func (faulty shiftedPicture) DrawImage(img render.Image, left, top, scale float64, filter render.Filter) {
	if drawn := float64(img.Bounds().Dx()) * scale; drawn > faulty.width-1 && drawn < faulty.width+1 {
		left++
	}
	faulty.Canvas.DrawImage(img, left, top, scale, filter)
}

// A check that no fault fails proves nothing: each of these draws a frame wrong
// in a way the limits of a shot, which count pixels anywhere, could let pass,
// inside a call whose class may differ somewhere.
func TestTheClassCheckRefusesAFault(t *testing.T) {
	opened := openedHidden(t)
	controls := []struct {
		name, shot string
		fault      func(render.Canvas) render.Canvas
	}{
		{"a wrong fill inside a button", "buttons",
			func(canvas render.Canvas) render.Canvas { return wrongFill{canvas, insideAButton} }},
		{"a hollow inside of an icon", "images",
			func(canvas render.Canvas) render.Canvas { return hollowIcons{canvas, opened.Device} }},
		{"the large picture one pixel off", "images",
			func(canvas render.Canvas) render.Canvas { return shiftedPicture{canvas, 320} }},
		{"the medium picture one pixel off", "images",
			func(canvas render.Canvas) render.Canvas { return shiftedPicture{canvas, 160} }},
		{"the small picture one pixel off", "images",
			func(canvas render.Canvas) render.Canvas { return shiftedPicture{canvas, 80} }},
		{"a wrong inside of a circle", "toggles",
			func(canvas render.Canvas) render.Canvas { return wrongFill{canvas, insideACircle} }},
		{"a wrong inside of a pill", "toggles",
			func(canvas render.Canvas) render.Canvas { return wrongFill{canvas, insideAPill} }},
	}
	for _, control := range controls {
		t.Run(control.name, func(t *testing.T) {
			shots := shell.Shots()
			index := slices.IndexFunc(shots, func(one shell.Shot) bool { return one.Name == control.shot })
			if index < 0 {
				t.Fatalf("no shot %q", control.shot)
			}
			plain := renderShot(t, opened, shots[index])
			recording := &recordingDevice{Device: opened.Device, fault: control.fault}
			faulty := opened
			faulty.Device = recording
			got := renderShot(t, faulty, shots[index])
			if slices.Equal(got.Pix, plain.Pix) {
				t.Fatal("the fault changed no pixel")
			}
			found, _ := judge(got, goldenOf(t, control.shot), recording.read)
			if len(found) == 0 {
				t.Fatal("the class check passes the faulty frame")
			}
			t.Logf("%d pixels refused, the first %v", len(found), found[0])
		})
	}
}
