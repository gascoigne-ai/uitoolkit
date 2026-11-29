status: todo
kind: feature
commit: feat(wgpu): images, offscreen and path rendering
scope: renderer/wgpu/**,.harness/architecture/toolkit.md,.harness/overview.md,Makefile
not_before: 2026-11-25
depends_on: 012-wgpu-pipelines

# wgpu renderer stage d and e: textures and paths

Goal: Textured quads, `Image` upload, `Offscreen` with `ReadPixels`. Paths: all 28 icons use strokes with caps and joins and `x/image/vector` only fills, so this task adds a stroker (**asks the user first** if it needs a new dependency) and rasterizes to a cached texture. Icon cache lives in the renderer.

Decision (user, 2026-11-26): the stroker is decided when this task is reached: compare open-source options and propose three, then wait for the pick.

## Decisions (user, 2026-11-28)
- Stroker: our own, written in `renderer/wgpu`, rasterized with `golang.org/x/image/vector` (already approved; no ported code, no other new dependency). Path scenes will differ from the goldens at edges: their limits are measured and brought to the user before they are declared, and tests against an analytic model carry correctness.
- Drawing an offscreen on the main target and then drawing into it again in the same frame shows what it held when it was drawn: the renderer snapshots it.
- The path cache is built: 256 entries or 8 Mi texels, dropped whole when full.
- If the linear-filtered scenes cannot reach noise floor 2, their measured limits are brought to the user as a new class.

## Decisions (user, 2026-11-29)
- Scene limits approved as measured, noise floor 2, no margin (pixels beyond / worst gap): fill-path 458/36, stroke-path-caps 752/34, stroke-path-joins 744/28, offscreen 120/32, sub-pictures 266/33.
- Linear filtering copies where the reference moves image edges (up to 3/16 px), not their true positions.
- `golang.org/x/sys` as an indirect requirement of `x/image/vector` is accepted.

## Model
Model: texture cache keyed by device; dropped on device loss.

## Acceptance
- Test first: `rendertest` image, offscreen and path scenes pass.
- The repo's check command passes (`make check`, temp HOME/XDG).
