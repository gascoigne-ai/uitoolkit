status: todo
kind: feature
commit: feat(wgpu): window implements the neutral window contract
scope: renderer/wgpu/window/**,examples/**,.harness/architecture/toolkit.md
not_before: 2026-12-01
depends_on: 017-window-package,016-wgpu-window

# wgpu window implements the neutral window

Goal: `renderer/wgpu/window` satisfies `window` (options map to its own; X11 and Cocoa internals stay). The showcase and examples start through `window` only; the start-up part of `examples/showcase/internal/shell` `Backend` goes (tolerances and input-parity bits that remain stay). Unsupported options follow the answer of 017.

## Model
Model: unchanged

## Acceptance
- Test first: option mapping; the showcase starts on both renderers through one code path.
- The repo's check command passes (`make check`, temp HOME/XDG).
