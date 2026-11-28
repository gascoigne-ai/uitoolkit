status: todo
kind: feature
commit: test(render): let a tolerance ignore rounding noise
scope: render/rendertest/**,examples/showcase/golden_test.go,examples/showcase/renderers.go,.harness/architecture/toolkit.md,CHANGELOG.md
not_before: 2026-11-28
depends_on: 011-wgpu-ffi-spike

# A tolerance ignores differences up to a noise floor

Goal: `rendertest.Tolerance` gets a noise floor: a pixel whose channels all differ by no more than it is not counted against the tolerance. A renderer with blend rounding off by 1 or 2 over many pixels can then be held tightly on everything else. Zero values keep today's meaning, so the reference stays exact.

## Decisions (user, 2026-11-28)
- Added before `012`, which declares floor 2 for the scenes that differ only by rounding.

## Model
The designer writes it.

## Acceptance
- Test first.
- With no noise floor, every comparison decides as it does today.
- The repo's check command passes (`make check`, temp HOME/XDG).
