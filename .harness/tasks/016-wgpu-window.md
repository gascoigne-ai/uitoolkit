status: todo
kind: feature
commit: feat(wgpu): standalone window loop on macOS and X11
scope: renderer/wgpu/window/**,renderer/wgpu/internal/webgpu/**,renderer/wgpu/*_test.go,examples/showcase/**,Makefile,.github/**,CLAUDE.md,.harness/architecture/toolkit.md,.harness/overview.md
not_before: 2026-11-25
depends_on: 015-wgpu-embed-api

# wgpu renderer stage h: window, input, showcase

Goal: Window and surface without CGO: start with X11 (works under XWayland); state the Wayland scope (needs `libwayland-client`, `libxkbcommon`, xdg-shell, decorations, IME, cursor shapes, fractional scale: its own later task). Events become `core.Input` and `render.Key`; the host delivers key repeat (no ticks). Skipped frames keep the previous image. Wire `-renderer=wgpu` in the showcase behind the build tag; the wgpu-only binary builds with `CGO_ENABLED=0` (the showcase itself links ebiten, so the check applies to a wgpu-only main).

## Decisions (user, 2026-11-28)
- macOS is supported: this task delivers a macOS (Cocoa, no CGO) window as well as the X11 one.
- It also does the live surface Outdated/Lost check, moved from `011`, on both.
- From 015 (user, 2026-11-29): the renderer keeps the UI in a layer. The window clears the surface and composites the layer on every frame it presents, through `Begin`/`End(drew)`; add a direct path only if a measured cost asks for it.

## Decisions (user, 2026-11-29)
- Our own window code over libX11 and AppKit through purego (with `purego/objc`), written from the platforms' documentation; nothing is ported. On Linux a test holds its input equal to Ebitengine's.
- The system libraries are approved (see `rules.md`).
- Four commits, each passing the check: `feat(wgpu): bind the surface calls of wgpu-native`; `feat(wgpu): standalone window loop on X11`; `feat(wgpu): standalone window loop on macOS`; `feat(showcase): draw the showcase with wgpu`. The last one removes this task file. Scope widened as the `scope` line says.
- Key repeat: the window reports held durations in ticks and core repeats with the OS timing the application passes (`Sampler.Repeat`); characters the OS repeats are typed. No change to the render contract.
- X11 diagonal resize cursors are the built-in X font shapes.
- Intel Macs are build-only in CI.
- macOS redraws live while the window is resized.
- The showcase's wgpu tolerances are measured and approved by the user before any is committed. Goldens are not regenerated.
- Wayland is task 016z (backlog).
- Found in step 1: configuring the surface of a destroyed X window aborts the process, and the dead surface can still acquire for a few frames. Its capabilities then list no format: the window reads them before every configure and ends `Run` with an error on an empty list. A frame that is not presented after an acquire is followed by a reconfigure (lavapipe times out otherwise).
- Step 2: the window is Vulkan only on Linux; `New` fails without a driver. The test against a real input-method server stays opt-in: no new CI packages.
- Step 2 design changes were confirmed by an Opus review. `Layout` still rounds the logical size up (Ebitengine truncates); at scale 1 they agree. For step 4's parity test: one process per renderer, compare `Down` by `render.Key`, assert scale 1.
- Step 3: the live macOS window tests open real windows, on the user's Mac as in macOS CI.

## Model
Model: window state machine is a table of events to transitions.

## Acceptance
- Test first: event translation tests; showcase runs on both renderers and the sections match within tolerance.
- The repo's check command passes (`make check`, temp HOME/XDG).
