status: todo
kind: feature
commit: feat(wgpu): fills, gradients, scissor and rounded SDF
scope: renderer/wgpu/**,render/rendertest/**,CLAUDE.md,.harness/architecture/toolkit.md,.harness/overview.md
not_before: 2026-11-25
depends_on: 011z-tolerance-noise-floor

# wgpu renderer stage b and c: geometry

Goal: Implements `render.Canvas` for solid and gradient rects, `Sub` as a clamped scissor (a scissor outside the target is a validation error; consider a per-vertex clip rect so two clips per widget do not flush the batch), rounded fill and ring outline as SDF in the fragment shader with per-corner radii, AA lines. Non-sRGB target view required (ebiten blends in gamma space; an sRGB view would change antialiasing); pipelines are keyed by format, sample count and depth format. One dynamic vertex buffer per frame. Offscreen is encoded as separate passes first, the main pass last.

## Decisions (user, 2026-11-28)
- `renderer/wgpu` may import `render` and `render/text` (tests also `render/rendertest`); the docs that state the layers change with it.
- Anti-aliasing reproduces the Ebitengine reference's sampling, so its goldens stay the contract.
- If one `{MaxDelta, MaxPixels}` tolerance cannot bound the measured differences tightly, a small separate task gives `rendertest.Tolerance` a noise floor before this one closes. A tolerance is never loosened just to pass.
- The noise floor is added first (`011z`).
- Rounded fills and ring outlines are a signed-distance field in the shader, as the goal says, not corner masks built on the CPU to match the reference. Their tolerance is agreed with the user before it is declared.
- Rounded shapes are checked this way: the two rounded cells of the `sub-shapes` scene move into a new scene with its own Ebitengine golden (rendered on Linux amd64), so the other shapes stay tight; the rounded scenes run as their own `RunSuite` group with a measured, looser tolerance; tests against an analytic model carry the SDF's correctness.

## Model
Model: a frame records a CPU command list; `End` encodes offscreen passes, then the main pass.

## Acceptance
- Test first: `rendertest` scenes for these ops pass within the declared tolerance on a software adapter.
- The repo's check command passes (`make check`, temp HOME/XDG).
