package rendertest

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

// Tolerance is what a golden comparison forgives. A pixel whose channels all
// differ by at most NoiseFloor is rounding noise and not counted. Of the rest,
// at most MaxPixels may differ, each channel by at most MaxDelta. A MaxDelta
// below NoiseFloor forgives no counted pixel. The zero value requires equal
// pictures.
type Tolerance struct {
	MaxDelta  uint8
	MaxPixels int
	// NoiseFloor is the largest channel gap that counts as noise, so that a
	// renderer that rounds blends by 1 or 2 everywhere can be held tightly on
	// the rest.
	NoiseFloor uint8
}

// Difference is how far apart two pictures are.
type Difference struct {
	// Pixels is how many pixels differ in any channel.
	Pixels int
	// Worst is the largest difference of one channel.
	Worst uint8
	// First is the first pixel that differs at all, noise included, in row
	// order; it means nothing when Pixels is 0.
	First image.Point
	// Deltas counts pixels by their largest channel gap; Deltas[0] counts the
	// equal ones. Compare fills it so that Within can apply any floor without
	// comparing again. A hand-built Difference without it acts as if no pixel
	// were noise.
	//
	// It is a fixed array with a bin for every gap of 8 bits. Rejected: giving
	// Compare the tolerance, which merges measuring with judging; and scanning
	// Diff again, which cannot work, as red on black loses the gap. Revisit
	// for a floor per channel, for spatial rules or for channels wider than 8
	// bits.
	Deltas [maxChannelGap + 1]int
	// Diff shows the differing pixels in red on black.
	Diff *image.RGBA
}

// Compare compares two pictures channel by channel, alpha included. Pictures
// of different bounds cannot be compared and are an error.
func Compare(got, want *image.RGBA) (Difference, error) {
	bounds := want.Bounds()
	if got.Bounds() != bounds {
		return Difference{}, fmt.Errorf("compare: the bounds are %v, want %v", got.Bounds(), bounds)
	}
	found := Difference{Diff: image.NewRGBA(bounds)}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			found.add(image.Pt(x, y), channelGap(got.RGBAAt(x, y), want.RGBAAt(x, y)))
		}
	}
	return found, nil
}

// maxChannelGap is the largest gap of a channel of 8 bits.
const maxChannelGap = math.MaxUint8

// The colors of Difference.Diff: black where a pixel is equal, red where not.
var (
	diffSame    = color.RGBA{A: 255}
	diffDiffers = color.RGBA{R: 255, A: 255}
)

// add counts the pixel at point, whose channels differ by at most delta.
func (d *Difference) add(point image.Point, delta uint8) {
	d.Deltas[delta]++
	if delta == 0 {
		d.Diff.SetRGBA(point.X, point.Y, diffSame)
		return
	}
	d.Diff.SetRGBA(point.X, point.Y, diffDiffers)
	if d.Pixels == 0 {
		d.First = point
	}
	d.Pixels++
	d.Worst = max(d.Worst, delta)
}

// channelGap is the largest difference between a channel of got and of want.
func channelGap(got, want color.RGBA) uint8 {
	gap := func(a, b uint8) uint8 { return max(a, b) - min(a, b) }
	return max(gap(got.R, want.R), gap(got.G, want.G), gap(got.B, want.B), gap(got.A, want.A))
}

// Beyond is how many pixels differ by more than floor in some channel;
// Beyond(0) is Pixels.
func (d Difference) Beyond(floor uint8) int {
	beyond := d.Pixels
	// gap is an int: a uint8 would never pass a floor of 255.
	for gap := 1; gap <= int(floor); gap++ {
		beyond -= d.Deltas[gap]
	}
	return max(0, beyond)
}

// Within reports whether tolerance forgives the difference: no pixel is beyond
// the noise floor, or few enough are, each within MaxDelta.
func (d Difference) Within(tolerance Tolerance) bool {
	counted := d.Beyond(tolerance.NoiseFloor)
	return counted == 0 || (counted <= tolerance.MaxPixels && d.Worst <= tolerance.MaxDelta)
}
