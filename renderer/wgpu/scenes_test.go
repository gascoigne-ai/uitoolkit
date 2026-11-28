package wgpurender

import "slices"

// squareScenes and roundedScenes are the scenes of the suite that need only the
// operations the renderer has. Each rounded one has a looser tolerance of its own:
// the renderer anti-aliases their shapes otherwise than the reference.
var (
	squareScenes   = []string{"fill-rect", "fill-rect-gradient", "stroke-rect", "stroke-line", "sub-shapes"}
	roundedScenes  = []string{"fill-round-rect", "stroke-round-rect", "sub-round-shapes"}
	geometryScenes = slices.Concat(squareScenes, roundedScenes)
)
