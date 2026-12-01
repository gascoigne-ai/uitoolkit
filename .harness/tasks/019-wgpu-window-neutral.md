status: todo
kind: feature
commit: feat(wgpu): window implements the neutral window contract
scope: renderer/wgpu/window/**,examples/**,.harness/architecture/toolkit.md,CLAUDE.md,.harness/overview.md,renderer/wgpu/*_test.go
not_before: 2026-12-01
depends_on: 017-window-package,018z-wgpuwindow-rename

# wgpu window implements the neutral window

Goal: `renderer/wgpu/window` satisfies `window` (options map to its own; X11 and Cocoa internals stay). The showcase and examples start through `window` only; the start-up part of `examples/showcase/internal/shell` `Backend` goes (tolerances and input-parity bits that remain stay). Unsupported options follow the answer of 017.

## Decisions (user, 2026-12-02)
- Constructor `New(config window.Config, opts ...Option)`; `Option` stays the wgpu window's own type (`LibraryPath`, test capture). The shell builds one `window.Config` for every renderer row.
- `Check` runs in `New` (before anything opens) and in `Run`.
- Build `MinSize` (X11 `WM_NORMAL_HINTS` `PMinSize`, Cocoa `contentMinSize`). `Fullscreen` and `Icon` are refused through `Check` for now; backlog tasks `019x-wgpu-fullscreen` and `019y-wgpu-x11-icon`.
- Scope widened by `CLAUDE.md` (layer row), `.harness/overview.md` and `renderer/wgpu/*_test.go` (`TestModuleImportsFollowThePerDirectoryTable`).
- The package rename is task `018z-wgpuwindow-rename`, done first.

## Model
Model: unchanged

## Acceptance
- Test first: option mapping; the showcase starts on both renderers through one code path.
- The repo's check command passes (`make check`, temp HOME/XDG).
