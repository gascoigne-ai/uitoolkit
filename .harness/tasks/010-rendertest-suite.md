status: todo
kind: feature
commit: test(render): add the cross-renderer golden suite
scope: render/rendertest/**,renderer/ebiten/suite_test.go,.harness/architecture/toolkit.md,.harness/overview.md,examples/showcase/renderers.go,examples/showcase/golden_test.go,renderer/ebiten/canvas.go,renderer/ebiten/canvas_test.go,CHANGELOG.md
not_before: 2026-11-25
depends_on: 009-showcase

# One golden-image suite every renderer must pass

Goal: Scenes for every `Canvas` op (fills, gradients, rounded corners, rings, AA lines, paths with caps and joins, clip via `Sub`, text, images, offscreen) plus the showcase sections. The ebiten renderer is the reference; a renderer passes with a per-pixel tolerance it declares.

## Decisions (user, 2026-11-27)
- Scope is widened for the ebiten suite test and the docs. Only if goldens turn out to depend on atlas placement: also a separate test package (`renderer/ebiten/internal/suitetest`) or an off-atlas offscreen in `renderer/ebiten/device.go`.
- The showcase switches to `rendertest.Tolerance` and `rendertest.Compare` now.
- The Ebitengine renderer applies a translucent colour's alpha twice in gradient fills, rounded fills and rounded outlines; it is fixed here (test first) before the goldens are committed.
- No platform skip: as for the showcase, goldens and the check run on Linux amd64.

## Model
Model: a scene is a name and a draw func; goldens are PNG files under `render/rendertest/testdata`.

## Acceptance
- Test first: the suite runs against `renderer/ebiten` with tolerance 0.
- The repo's check command passes (`make check`, temp HOME/XDG).
