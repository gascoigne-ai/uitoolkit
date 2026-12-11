package widget

import (
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
)

// A touchpad's sideways swipe, and Shift with a mouse wheel on macOS (the
// system turns it into a sideways scroll), arrive as WheelX with no Wheel.
// The text views read only Wheel, so long lines could not be scrolled to.
func TestTextViewsScrollSidewaysWithWheelXAndBack(t *testing.T) {
	tests := []struct {
		name   string
		update func(t *testing.T, in core.Input) (scrollX, scrollY int)
	}{
		{"code view", codeViewWheel(t)},
		{"text area", textAreaWheel(t)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			scrollX, scrollY := test.update(t, core.Input{X: 50, Y: 50, WheelX: -2})
			if scrollX <= 0 || scrollY != 0 {
				t.Fatalf("after a swipe right: ScrollX %d, ScrollY %d, want ScrollX > 0 and ScrollY 0", scrollX, scrollY)
			}
			if back, _ := test.update(t, core.Input{X: 50, Y: 50, WheelX: 2}); back >= scrollX {
				t.Fatalf("a swipe back left left ScrollX at %d, was %d", back, scrollX)
			}
		})
	}
}

// codeViewWheel is a 300x100 code view of long lines, updated with an input.
func codeViewWheel(t *testing.T) func(t *testing.T, in core.Input) (int, int) {
	v, c, _, _ := viewport(t)
	v.SetLines(longLines())
	r := core.Rect{W: 300, H: 100}
	return func(t *testing.T, in core.Input) (int, int) {
		c.In = in
		v.Update(c, r)
		return v.ScrollX, v.ScrollY
	}
}

// textAreaWheel is a 300x100 editor of a long line, updated with an input.
func textAreaWheel(t *testing.T) func(t *testing.T, in core.Input) (int, int) {
	c := testCtx(t)
	area := NewTextArea(strings.Repeat("long text ", 100) + "\nend")
	r := core.Rect{W: 300, H: 100}
	return func(t *testing.T, in core.Input) (int, int) {
		c.In = in
		area.Update(c, r)
		return area.ScrollX, area.ScrollY
	}
}
