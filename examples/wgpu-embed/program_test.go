package main

import (
	"image"
	"io"
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/internal/text"
	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/theming"
)

// testDevice is a device with no GPU: faces measured by internal/text, and
// offscreens and images that only record.
type testDevice struct{}

func (testDevice) NewFontSource(data []byte) (render.FontSource, error) {
	return text.NewFontSource(data)
}

func (testDevice) NewOffscreen(width, height int) render.Offscreen {
	return rendertest.NewOffscreen(width, height)
}

func (testDevice) NewImage(source image.Image) render.Image {
	return &rendertest.Image{Rect: source.Bounds()}
}

func TestTheProgramDrawsTheFirstFrameAndEveryTenth(t *testing.T) {
	ctx, err := core.NewCtx(theming.Dark(), testDevice{})
	if err != nil {
		t.Fatal(err)
	}
	shown := &program{ctx: ctx}
	canvas := rendertest.NewOffscreen(viewWidth, viewHeight)

	var drew []int
	for number := range 31 {
		shown.frame = number
		if shown.Draw(canvas) {
			drew = append(drew, number)
		}
	}

	if want := []int{0, 10, 20, 30}; !slices.Equal(drew, want) {
		t.Errorf("frames %v drew, want %v", drew, want)
	}
}

func TestFramesBelowOneAreRefused(t *testing.T) {
	for _, arguments := range [][]string{{"-frames", "0"}, {"-frames", "-3"}} {
		if _, err := parse(arguments, io.Discard); err == nil {
			t.Errorf("%v: no error", arguments)
		}
	}
}
