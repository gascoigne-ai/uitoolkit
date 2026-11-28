// Package wgpurender draws the toolkit's render.Canvas with wgpu-native,
// without cgo. So far it draws geometry on offscreens: fills, gradients,
// rounded shapes, borders, lines and clips. The pictures of the Ebitengine
// renderer are the contract of render/rendertest, so it repeats that renderer's
// anti-aliasing for square shapes and lines. Rounded fills and outlines are a
// signed distance in the shader instead.
//
// A canvas records one instance a shape on the CPU (plan.go says which), a
// frame encodes the records in one go (frame.go), and shaders/geometry.wgsl
// covers the pixels.
package wgpurender
