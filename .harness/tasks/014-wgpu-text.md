status: todo
kind: feature
commit: feat(wgpu): glyph atlas text
scope: renderer/wgpu/**,render/text/**,renderer/ebiten/textconformance_test.go,Makefile,.harness/architecture/toolkit.md,.harness/overview.md
not_before: 2026-11-25
depends_on: 013-wgpu-images-paths

# wgpu renderer stage f: text

Goal: Shape with `render/text` (task 007), rasterize glyphs to an R8 atlas (shelf packer, LRU eviction, 8 subpixel-x bins, whole-pixel y, keyed by face, size and scale); stem boost as a coverage-gamma uniform. Tabs are pre-expanded by `tabsAsGaps`.

## Decisions (user, 2026-11-29)
- Design: a paged R8 atlas of masks rasterized as the reference rasterizes them, 4 kept pages of 1024x1024, least recently used page evicted, never one used since the last submit, overflow pages for such a frame.
- Scope widened as the `scope` line says. Two commits: first `feat(text): glyphs and outlines placed as the reference places them`, then the commit above.
- No coverage-gamma uniform (replaces the stem boost of the goal): `core.Ctx.Text` already draws two passes and the contract stays one pass.
- Subpixel bins follow the reference: 8, 4, 2 or 1 by line height (replaces "8 subpixel-x bins").
- Color, bitmap and SVG glyphs: outlines only, drawn in the text color. The docs say so; task 014z holds the backlog entry.
- Rasterization lives in `renderer/wgpu/internal/glyphmask`.
- The `render/text` half is committed (`feat(text)`, with a `fix(text)` for a panic in `Measure`). What is left is the wgpu commit.
- For a font with bitmap strikes a glyph's outline may not fit its mask box: the renderer checks it and draws such a glyph as a path. Matching the reference's box stays a documented limit. Test with a synthetic box.
- A composite-glyph expansion bound is task 014y (backlog).
- Approved: draw-text may be 2 from the CPU model (two glyphs on one pixel; Metal). The glyph mask tests allow 0.67% of total area and 37 of 255 a pixel for the library's curve flattening.

## Model
Model: atlas entry = glyph id, face, size, scale, subpixel bin; eviction LRU; structure and the rejected alternative go in the doc comment.

## Acceptance
- Test first: `rendertest` text scenes pass; showcase code-view scroll stress does not grow the atlas without bound.
- The repo's check command passes (`make check`, temp HOME/XDG).
