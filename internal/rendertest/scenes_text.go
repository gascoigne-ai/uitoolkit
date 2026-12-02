// The scene of the text stage.

package rendertest

import (
	"image"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// drawDrawText shows two sizes of the font of the suite on whole and
// fractional positions, a pair that kerns (AV), translucent text over other
// text and text cut by a Sub through its middle. Stage: text.
func drawDrawText(on stage, canvas render.Canvas) {
	small := render.Face{Source: on.font, Size: 12}
	large := render.Face{Source: on.font, Size: 16.5}
	canvas.DrawText(small, "Hamburgefons 12px", 4, 2, white)
	canvas.DrawText(small, "at 4.5, 17.25: gypq", 4.5, 17.25, white)
	canvas.DrawText(large, "AV To WA 16.5", 4, 33, amber)
	canvas.DrawText(large, "AVAVAVAV", 4.5, 52.75, veil)
	canvas.DrawText(large, "AVAVAVAV", 9.25, 55.5, glass)
	canvas.Sub(image.Rect(6, 79, 96, 87)).DrawText(large, "Clipped by a Sub", 3, 73, white)
}
