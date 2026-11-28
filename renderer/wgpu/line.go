// The float32 geometry of a line's stroke.

package wgpurender

import "math"

type vertex struct{ x, y float32 }

func (a vertex) plus(other vertex) vertex  { return vertex{a.x + other.x, a.y + other.y} }
func (a vertex) minus(other vertex) vertex { return vertex{a.x - other.x, a.y - other.y} }

// times keeps the conversions that stop Go from fusing a product into a later
// sum: the corners of a line are what float32 gives, as in the reference.
func (a vertex) times(factor float32) vertex {
	return vertex{float32(factor * a.x), float32(factor * a.y)}
}
func (a vertex) perpendicular() vertex { return vertex{-a.y, a.x} }

// unit is a at length one.
func (a vertex) unit() vertex {
	length := float32(math.Hypot(float64(a.x), float64(a.y)))
	return vertex{a.x / length, a.y / length}
}

// subpixels are the steps of a pixel the reference's rasteriser snaps vertices
// to.
const subpixels = 256

func snap(value float32) float64 { return math.RoundToEven(float64(value)*subpixels) / subpixels }
