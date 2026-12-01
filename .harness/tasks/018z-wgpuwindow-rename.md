status: todo
kind: chore
commit: refactor(wgpu): window package is named wgpuwindow
scope: renderer/wgpu/window/**,renderer/wgpu/*_test.go,examples/**,.harness/architecture/toolkit.md,CLAUDE.md
not_before: 2026-12-02
depends_on: 018-ebiten-window

# Rename the package of renderer/wgpu/window to wgpuwindow

Goal: The root package `window` (task 017) and `renderer/wgpu/window` clash by name in every caller (`examples/showcase/internal/wgpubackend` imports both). The directory stays `renderer/wgpu/window`; its package name becomes `wgpuwindow`, as the module's own packages are `ebitenrender` and `wgpurender`. A rename only: no behavior changes, no test changes beyond the package name and import lines, and every test stays green. Docs and `CLAUDE.md` name the package where they mention it.

## Decisions (user, 2026-12-02)
- Own commit before task 019, so the feature commit does not carry the rename.

## Model
Model: unchanged

## Acceptance
- The repo's check command passes (`make check`, temp HOME/XDG); `git diff` shows renames and import lines only.
