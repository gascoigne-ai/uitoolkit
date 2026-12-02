// Package wgpurender draws the toolkit's render.Canvas with wgpu-native,
// without cgo. It opens no window. A program that draws with wgpu-native itself
// embeds it: NewDevice takes the program's device and queue, made with
// NewNative from the raw pointers its own binding holds, Resize the size of
// its UI, and each frame Begin and End put the toolkit's UI over a view of the
// program's, or in a rectangle of it (ViewTarget), or into a texture of its own
// (TextureTarget), through the program's command encoder (embed.go;
// examples/wgpu-embed). A host that loads the library itself gets the path of
// the pinned release from ResolveLibrary, which downloads it into the user's
// data directory the first time (UITOOLKIT_WGPU_NO_DOWNLOAD=1 turns that off). It
// draws all of render.Canvas, on offscreens and on that UI: fills, gradients, rounded shapes,
// borders, lines, paths, images, masks, text, offscreens and clips. The
// pictures of the Ebitengine renderer are the contract of internal/rendertest, so
// it repeats that renderer's anti-aliasing for square shapes and lines. Rounded
// fills and outlines are a signed distance in the shader instead, and paths are
// covered by their area. Text is drawn as that renderer draws it, from masks of
// its glyphs; a color glyph is its plain outline.
//
// A canvas records one instance a call, or one a glyph, on the CPU (internal/draw/plan.go,
// paths.go and text.go say which), a frame encodes the records in one go
// (internal/draw/frame.go), and the shaders cover the pixels (internal/draw/shaders/geometry.wgsl) or
// sample a texture for them (internal/draw/shaders/pictures.wgsl): a picture, an offscreen,
// the coverage of a path, which internal/pathmask rasterises on the CPU and a
// cache keeps, or a page of the glyph atlas (internal/draw/atlas.go), whose masks
// internal/glyphmask rasterises.
package wgpurender
