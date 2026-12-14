package widget

import (
	"image/color"
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// Widgets that paint with their own tokens drop the accent and the text color
// when disabled, so none looks as if it could be used.
func TestDisabledWidgetsDrawNoActiveColor(t *testing.T) {
	text := NewTextField("secret")
	empty := NewTextField("")
	slider := SliderState{}
	tests := []struct {
		name  string
		build func() *El
	}{
		{"field", func() *El { return Field(&text, W(100), Disabled()) }},
		{"field placeholder", func() *El { return Field(&empty, W(100), Placeholder("name"), Disabled()) }},
		{"checkbox", func() *El { return Checkbox(true, Disabled()) }},
		{"switch", func() *El { return Switch(true, Disabled()) }},
		{"slider", func() *El { return Slider(&slider, 0, 10, 1, 5, Disabled()) }},
		{"link button", func() *El { return LinkButton("more", Disabled()) }},
		{"primary button", func() *El { return PrimaryButton("Send", Disabled()) }},
	}
	for _, test := range tests {
		ctx := testCtx(t)
		root := Row(test.build())
		Layout(ctx, root, 200, 30)
		canvas := rendertest.NewCanvas(200, 30)
		Draw(ctx, root, canvas)
		active := []color.RGBA{ctx.Color(core.Accent), ctx.Color(core.AccentLine), ctx.Color(core.AccentText), ctx.Color(core.Text), ctx.Color(core.Muted)}
		for _, used := range opColors(canvas) {
			if slices.Contains(active, used) {
				t.Errorf("%s: drew in %v, an active color", test.name, used)
			}
		}
	}
}

// opColors are the opaque colors of the fills, outlines and texts drawn.
func opColors(canvas *rendertest.Canvas) []color.RGBA {
	var colors []color.RGBA
	for _, op := range canvas.Ops() {
		switch drawn := op.(type) {
		case rendertest.FillRect:
			colors = append(colors, drawn.Color)
		case rendertest.FillRoundRect:
			colors = append(colors, drawn.Top, drawn.Bottom)
		case rendertest.StrokeRect:
			colors = append(colors, drawn.Color)
		case rendertest.StrokeRoundRect:
			colors = append(colors, drawn.Color)
		case rendertest.DrawText:
			colors = append(colors, drawn.Color)
		case rendertest.DrawMask:
			colors = append(colors, drawn.Color)
		}
	}
	return colors
}

// A disabled segment group still shows which chip is chosen: the outline the
// selection set stays, the style outline of the others turns BorderStrong.
func TestDisabledSelectedChipKeepsItsOutline(t *testing.T) {
	for name, test := range map[string]struct {
		build func() *El
		want  core.Token
	}{
		"selected":   {func() *El { return SegmentChip("A", true, Disabled()) }, core.AccentLine},
		"unselected": {func() *El { return SegmentChip("A", false, Disabled()) }, core.BorderStrong},
		"icon":       {func() *El { return SegmentIconChip("gear", true, Disabled()) }, core.AccentLine},
	} {
		ctx := testCtx(t)
		root := Row(test.build())
		Layout(ctx, root, 200, 40)
		canvas := rendertest.NewCanvas(200, 40)
		Draw(ctx, root, canvas)
		var outlines []color.RGBA
		for _, op := range canvas.Ops() {
			if stroke, ok := op.(rendertest.StrokeRoundRect); ok {
				outlines = append(outlines, stroke.Color)
			}
		}
		if want := []color.RGBA{ctx.Color(test.want)}; !slices.Equal(outlines, want) {
			t.Errorf("%s: outlines %v, want %v", name, outlines, want)
		}
	}
}
