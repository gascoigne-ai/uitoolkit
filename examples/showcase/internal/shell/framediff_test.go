package shell

import (
	"image"
	"image/color"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/internal/text"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// recordingDevice makes the offscreens and images of the fake renderer.
type recordingDevice struct{}

func (recordingDevice) NewFontSource(data []byte) (render.FontSource, error) {
	return text.NewFontSource(data)
}
func (recordingDevice) NewOffscreen(width, height int) render.Offscreen {
	return rendertest.NewOffscreen(width, height)
}
func (recordingDevice) NewImage(source image.Image) render.Image {
	return &rendertest.Image{Rect: source.Bounds()}
}

var (
	red  = color.RGBA{R: 255, A: 255}
	blue = color.RGBA{B: 255, A: 255}
	box  = render.Box{X1: 10, Y1: 10}
	font = render.Face{Source: &rendertest.FixedFont{AdvanceEm: 0.5, AscentEm: 0.8, DescentEm: 0.2}, Size: 12}
)

// frameOf draws one frame of draw on a fresh recorder of diff, and says whether
// the host would report it as new.
func frameOf(diff *frameDiff, bounds image.Rectangle, draw func(render.Canvas)) bool {
	screen := rendertest.NewCanvas(bounds.Dx(), bounds.Dy())
	diff.begin(screen.Bounds())
	draw(diff.canvas(screen))
	return diff.end()
}

func TestFrameDiffFirstFrameIsNew(t *testing.T) {
	var diff frameDiff
	if !frameOf(&diff, image.Rect(0, 0, 20, 20), func(c render.Canvas) { c.FillRect(box, red) }) {
		t.Error("the first frame is not new")
	}
}

func TestFrameDiffAnIdenticalFrameIsNotNew(t *testing.T) {
	var diff frameDiff
	draw := func(c render.Canvas) {
		c.FillRect(box, red)
		c.DrawText(font, "hello", 1, 2, blue)
		c.Sub(image.Rect(0, 0, 5, 5)).StrokeLine(0, 0, 4, 4, 1, red)
	}
	frameOf(&diff, image.Rect(0, 0, 20, 20), draw)
	if frameOf(&diff, image.Rect(0, 0, 20, 20), draw) {
		t.Error("the same drawing twice is new")
	}
	// The one before stays the one to compare with: nothing was new in between.
	if frameOf(&diff, image.Rect(0, 0, 20, 20), draw) {
		t.Error("the same drawing a third time is new")
	}
}

func TestFrameDiffSeesEachChange(t *testing.T) {
	path := func(x float32) *render.Path {
		var p render.Path
		p.MoveTo(0, 0)
		p.LineTo(x, 5)
		return &p
	}
	otherFace := render.Face{Source: &rendertest.FixedFont{AdvanceEm: 0.6}, Size: 12}
	device := &stampedDevice{Device: recordingDevice{}}
	picture, other := device.NewImage(image.Rect(0, 0, 4, 4)), device.NewImage(image.Rect(0, 0, 4, 4))
	cases := []struct {
		name string
		a, b func(render.Canvas)
	}{
		{"rect color", func(c render.Canvas) { c.FillRect(box, red) }, func(c render.Canvas) { c.FillRect(box, blue) }},
		{"rect box", func(c render.Canvas) { c.FillRect(box, red) }, func(c render.Canvas) { c.FillRect(render.Box{X1: 11, Y1: 10}, red) }},
		{"gradient", func(c render.Canvas) { c.FillRectGradient(box, red, blue) }, func(c render.Canvas) { c.FillRectGradient(box, blue, red) }},
		{"round rect radius", func(c render.Canvas) { c.FillRoundRect(box, 2, render.CornersAll, red, red) }, func(c render.Canvas) { c.FillRoundRect(box, 3, render.CornersAll, red, red) }},
		{"round rect corners", func(c render.Canvas) { c.FillRoundRect(box, 2, render.CornersAll, red, red) }, func(c render.Canvas) { c.FillRoundRect(box, 2, render.CornersTop, red, red) }},
		{"stroke rect width", func(c render.Canvas) { c.StrokeRect(box, 1, red) }, func(c render.Canvas) { c.StrokeRect(box, 2, red) }},
		{"stroke round rect", func(c render.Canvas) { c.StrokeRoundRect(box, 2, 1, red) }, func(c render.Canvas) { c.StrokeRoundRect(box, 3, 1, red) }},
		{"line end", func(c render.Canvas) { c.StrokeLine(0, 0, 5, 5, 1, red) }, func(c render.Canvas) { c.StrokeLine(0, 0, 5, 6, 1, red) }},
		{"fill path", func(c render.Canvas) { c.FillPath(path(5), red) }, func(c render.Canvas) { c.FillPath(path(6), red) }},
		{"stroke path", func(c render.Canvas) { c.StrokePath(path(5), render.Stroke{Width: 1}, red) }, func(c render.Canvas) { c.StrokePath(path(5), render.Stroke{Width: 2}, red) }},
		{"image", func(c render.Canvas) { c.DrawImage(picture, 0, 0, 1, render.FilterNearest) }, func(c render.Canvas) { c.DrawImage(other, 0, 0, 1, render.FilterNearest) }},
		{"image filter", func(c render.Canvas) { c.DrawImage(picture, 0, 0, 1, render.FilterNearest) }, func(c render.Canvas) { c.DrawImage(picture, 0, 0, 1, render.FilterLinear) }},
		{"image position", func(c render.Canvas) { c.DrawImage(picture, 0, 0, 1, render.FilterNearest) }, func(c render.Canvas) { c.DrawImage(picture, 1, 0, 1, render.FilterNearest) }},
		{"mask color", func(c render.Canvas) { c.DrawMask(picture, 0, 0, red) }, func(c render.Canvas) { c.DrawMask(picture, 0, 0, blue) }},
		{"text", func(c render.Canvas) { c.DrawText(font, "a", 0, 0, red) }, func(c render.Canvas) { c.DrawText(font, "b", 0, 0, red) }},
		{"face", func(c render.Canvas) { c.DrawText(font, "a", 0, 0, red) }, func(c render.Canvas) { c.DrawText(otherFace, "a", 0, 0, red) }},
		{"face size", func(c render.Canvas) { c.DrawText(font, "a", 0, 0, red) }, func(c render.Canvas) { c.DrawText(render.Face{Source: font.Source, Size: 13}, "a", 0, 0, red) }},
		{"order", func(c render.Canvas) { c.FillRect(box, red); c.FillRect(box, blue) }, func(c render.Canvas) { c.FillRect(box, blue); c.FillRect(box, red) }},
		{"one more call", func(c render.Canvas) { c.FillRect(box, red) }, func(c render.Canvas) { c.FillRect(box, red); c.FillRect(box, red) }},
		{"clip", func(c render.Canvas) { c.Sub(image.Rect(0, 0, 5, 5)).FillRect(box, red) }, func(c render.Canvas) { c.Sub(image.Rect(0, 0, 6, 5)).FillRect(box, red) }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var diff frameDiff
			frameOf(&diff, image.Rect(0, 0, 20, 20), test.a)
			if !frameOf(&diff, image.Rect(0, 0, 20, 20), test.b) {
				t.Error("a changed frame is not new")
			}
		})
	}
}

// A resize makes the renderer's layer blank again, so the same drawing on a
// canvas of another size must be drawn.
func TestFrameDiffASizeChangeIsNew(t *testing.T) {
	var diff frameDiff
	draw := func(c render.Canvas) { c.FillRect(box, red) }
	frameOf(&diff, image.Rect(0, 0, 20, 20), draw)
	if !frameOf(&diff, image.Rect(0, 0, 30, 20), draw) {
		t.Error("the same drawing on a larger canvas is not new")
	}
}

// A caller may build a path in one value and change it between calls.
func TestFrameDiffCopiesAPathAtTheCall(t *testing.T) {
	var diff frameDiff
	var path render.Path
	path.MoveTo(0, 0)
	path.LineTo(5, 5)
	frameOf(&diff, image.Rect(0, 0, 20, 20), func(c render.Canvas) { c.FillPath(&path, red) })
	path.LineTo(9, 9)
	if !frameOf(&diff, image.Rect(0, 0, 20, 20), func(c render.Canvas) { c.FillPath(&path, red) }) {
		t.Error("a path that grew is not new")
	}
}

// An offscreen is an image that is drawn on: what was drawn on it, or a Clear,
// changes every frame that shows it.
func TestFrameDiffSeesAnOffscreenChange(t *testing.T) {
	device := &stampedDevice{Device: recordingDevice{}}
	offscreen := device.NewOffscreen(8, 8)
	show := func(c render.Canvas) { c.DrawImage(offscreen, 0, 0, 1, render.FilterNearest) }
	var diff frameDiff
	frameOf(&diff, image.Rect(0, 0, 20, 20), show)
	if frameOf(&diff, image.Rect(0, 0, 20, 20), show) {
		t.Fatal("an offscreen nobody drew on is new")
	}
	steps := []struct {
		name string
		do   func()
	}{
		{"a fill", func() { offscreen.FillRect(box, red) }},
		{"a fill on a Sub", func() { offscreen.Sub(image.Rect(0, 0, 4, 4)).FillRect(box, blue) }},
		{"a clear", func() { offscreen.Clear() }},
	}
	for _, step := range steps {
		step.do()
		if !frameOf(&diff, image.Rect(0, 0, 20, 20), show) {
			t.Errorf("%s on the offscreen: the frame is not new", step.name)
		}
		if frameOf(&diff, image.Rect(0, 0, 20, 20), show) {
			t.Errorf("%s on the offscreen: the frame after it is new", step.name)
		}
	}
}

// An image no wrapper made cannot be told from another one, so a frame that
// shows it is new every time: more work, never a screen that is out of date.
func TestFrameDiffAForeignImageIsAlwaysNew(t *testing.T) {
	foreign := &rendertest.Image{Rect: image.Rect(0, 0, 4, 4)}
	show := func(c render.Canvas) { c.DrawImage(foreign, 0, 0, 1, render.FilterNearest) }
	var diff frameDiff
	frameOf(&diff, image.Rect(0, 0, 20, 20), show)
	if !frameOf(&diff, image.Rect(0, 0, 20, 20), show) {
		t.Error("a frame with an image from outside is not new")
	}
}

// A renderer's canvas refuses an image that is not its own, so what reaches it
// is the image the renderer made, not the wrapper's.
func TestFrameDiffForwardsTheRealImages(t *testing.T) {
	device := &stampedDevice{Device: recordingDevice{}}
	picture := device.NewImage(image.Rect(0, 0, 4, 4))
	offscreen := device.NewOffscreen(4, 4)
	screen := rendertest.NewCanvas(20, 20)
	var diff frameDiff
	diff.begin(screen.Bounds())
	canvas := diff.canvas(screen)
	canvas.DrawImage(picture, 0, 0, 1, render.FilterNearest)
	canvas.DrawMask(offscreen, 0, 0, red)
	for _, one := range screen.Ops() {
		switch drawn := one.(type) {
		case rendertest.DrawImage:
			if _, wrapped := drawn.Image.(*stampedImage); wrapped {
				t.Error("the wrapper of an image reached the canvas")
			}
		case rendertest.DrawMask:
			if _, wrapped := drawn.Mask.(*stampedOffscreen); wrapped {
				t.Error("the wrapper of an offscreen reached the canvas")
			}
		}
	}
	if len(screen.Ops()) != 2 {
		t.Errorf("%d calls reached the canvas, want 2", len(screen.Ops()))
	}
}

func TestFrameDiffForgetMakesTheNextFrameNew(t *testing.T) {
	var diff frameDiff
	draw := func(c render.Canvas) { c.FillRect(box, red) }
	frameOf(&diff, image.Rect(0, 0, 20, 20), draw)
	diff.forget()
	if !frameOf(&diff, image.Rect(0, 0, 20, 20), draw) {
		t.Error("the frame after forget is not new")
	}
}
