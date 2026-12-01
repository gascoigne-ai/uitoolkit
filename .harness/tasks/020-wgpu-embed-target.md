status: todo
kind: feature
commit: feat(wgpu): embed into a sub-rectangle or a texture
scope: renderer/wgpu/*.go,renderer/wgpu/*_test.go,examples/wgpu-embed/**,.harness/architecture/toolkit.md
not_before: 2026-12-01

# wgpu embedding: sub-rectangle and texture target

Goal: A host with its own render pipeline can place the UI where it wants. Today `Begin(encoder, view)`/`End(drew)` composites a full-view layer only. Add a typed target: a host view with an optional viewport (`render.Rect`), and an arbitrary host texture the host samples later. The UI is clipped to the rect; input coordinates are the host's, relative to the rect.

## Decisions (user, 2026-12-01)
- Both targets: a sub-rectangle of a host view and an arbitrary host texture.
- Out of scope: drawing into the host's open render pass.
- Only wgpu embeds; ebiten does not.

- Texture formats are RGBA8Unorm and BGRA8Unorm only; the host creates and owns the texture, the renderer draws into it between `Begin` and `End` (user, 2026-12-02).

- Texture target: replace (user, 2026-12-02). The pass clears the whole texture to transparent and composites the UI; a `TextureTarget` has no viewport. `ViewTarget` carries the optional `image.Rectangle` viewport (there is no `render.Rect`).

## Model
Model: a target is a sum of view-with-viewport and texture; the design settles ownership.

## Acceptance
- Test first: goldens through `render/rendertest` for a sub-rectangle and a texture target; pixels outside the rect stay untouched.
- `examples/wgpu-embed` shows both; the run check is a screenshot under `xvfb-run`.
- The repo's check command passes (`make check`, temp HOME/XDG).
