package wgpurender

import "slices"

// The scenes of the suite, grouped by what they are held to. squareScenes and
// roundedScenes need only the geometry of the renderer; pictureScenes need
// textures and paths too. draw-text comes with task 014.
var (
	squareScenes   = []string{"fill-rect", "fill-rect-gradient", "stroke-rect", "stroke-line", "sub-shapes"}
	roundedScenes  = []string{"fill-round-rect", "stroke-round-rect", "sub-round-shapes"}
	geometryScenes = slices.Concat(squareScenes, roundedScenes)
	pictureScenes  = []string{"fill-path", "stroke-path-caps", "stroke-path-joins", "draw-image", "draw-mask", "offscreen", "sub-pictures"}
	drawnScenes    = slices.Concat(geometryScenes, pictureScenes)
)
