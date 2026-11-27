package rendertest

import (
	"fmt"
	"image"
	"image/color"
)

// Tolerance is what a golden comparison forgives: at most MaxPixels pixels
// may differ, each channel by at most MaxDelta. The zero value requires equal
// pictures.
type Tolerance struct {
	MaxDelta  uint8
	MaxPixels int
}

// Difference is how far apart two pictures are.
type Difference struct {
	// Pixels is how many pixels differ in any channel.
	Pixels int
	// Worst is the largest difference of one channel.
	Worst uint8
	// First is the first differing pixel in row order; it means nothing when
	// Pixels is 0.
	First image.Point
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

// add counts the pixel at point, whose channels differ by at most delta.
func (d *Difference) add(point image.Point, delta uint8) {
	if delta == 0 {
		d.Diff.SetRGBA(point.X, point.Y, color.RGBA{A: 255})
		return
	}
	d.Diff.SetRGBA(point.X, point.Y, color.RGBA{R: 255, A: 255})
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

// Within reports whether tolerance forgives the difference.
func (d Difference) Within(tolerance Tolerance) bool {
	return d.Pixels == 0 || (d.Pixels <= tolerance.MaxPixels && d.Worst <= tolerance.MaxDelta)
}
