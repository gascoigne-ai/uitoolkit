// Package wgpurender draws the toolkit's render.Canvas with wgpu-native,
// without cgo. So far it draws everything but text on offscreens: fills,
// gradients, rounded shapes, borders, lines, paths, images, masks, offscreens
// and clips. The pictures of the Ebitengine renderer are the contract of
// render/rendertest, so it repeats that renderer's anti-aliasing for square
// shapes and lines. Rounded fills and outlines are a signed distance in the
// shader instead, and paths are covered by their area.
//
// A canvas records one instance a call on the CPU (plan.go and paths.go say
// which), a frame encodes the records in one go (frame.go), and the shaders
// cover the pixels (shaders/geometry.wgsl) or sample a texture for them
// (shaders/pictures.wgsl): a picture, an offscreen, or the coverage of a path,
// which internal/pathmask rasterises on the CPU and a cache keeps.
package wgpurender
