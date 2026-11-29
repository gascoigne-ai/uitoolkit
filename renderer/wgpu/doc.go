// Package wgpurender draws the toolkit's render.Canvas with wgpu-native,
// without cgo. So far it draws on offscreens: fills, gradients, rounded shapes,
// borders, lines, paths, images, masks, text, offscreens and clips. The
// pictures of the Ebitengine renderer are the contract of render/rendertest, so
// it repeats that renderer's anti-aliasing for square shapes and lines. Rounded
// fills and outlines are a signed distance in the shader instead, and paths are
// covered by their area. Text is drawn as that renderer draws it, from masks of
// its glyphs; a color glyph is its plain outline.
//
// A canvas records one instance a call, or one a glyph, on the CPU (plan.go,
// paths.go and text.go say which), a frame encodes the records in one go
// (frame.go), and the shaders cover the pixels (shaders/geometry.wgsl) or
// sample a texture for them (shaders/pictures.wgsl): a picture, an offscreen,
// the coverage of a path, which internal/pathmask rasterises on the CPU and a
// cache keeps, or a page of the glyph atlas (atlas.go), whose masks
// internal/glyphmask rasterises.
package wgpurender
