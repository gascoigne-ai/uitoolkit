package text

import "golang.org/x/image/math/fixed"

// subpixelUnits is how many parts a pixel has in 26.6 fixed point, and
// subpixelMask picks the part of a coordinate that is below a whole pixel.
const (
	subpixelUnits = 64
	subpixelMask  = subpixelUnits - 1
)

// toFixed is value, in pixels, as 26.6 fixed point, cut toward zero.
func toFixed(value float64) fixed.Int26_6 {
	return fixed.Int26_6(value * subpixelUnits)
}

// fromFixed is a 26.6 fixed point value in pixels.
func fromFixed(value fixed.Int26_6) float64 {
	return float64(value) / subpixelUnits
}
