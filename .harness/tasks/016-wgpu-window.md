status: todo
kind: feature
commit: feat(wgpu): standalone window loop on macOS and X11
scope: renderer/wgpu/window/**,examples/showcase/**
not_before: 2026-11-25
depends_on: 015-wgpu-embed-api

# wgpu renderer stage h: window, input, showcase

Goal: Window and surface without CGO: start with X11 (works under XWayland); state the Wayland scope (needs `libwayland-client`, `libxkbcommon`, xdg-shell, decorations, IME, cursor shapes, fractional scale: its own later task). Events become `core.Input` and `render.Key`; the host delivers key repeat (no ticks). Skipped frames keep the previous image. Wire `-renderer=wgpu` in the showcase behind the build tag; the wgpu-only binary builds with `CGO_ENABLED=0` (the showcase itself links ebiten, so the check applies to a wgpu-only main).

## Decisions (user, 2026-11-28)
- macOS is supported: this task delivers a macOS (Cocoa, no CGO) window as well as the X11 one.
- It also does the live surface Outdated/Lost check, moved from `011`, on both.
- From 015 (user, 2026-11-29): the renderer keeps the UI in a layer. The window clears the surface and composites the layer on every frame it presents, through `Begin`/`End(drew)`; add a direct path only if a measured cost asks for it.

## Model
Model: window state machine is a table of events to transitions.

## Acceptance
- Test first: event translation tests; showcase runs on both renderers and the sections match within tolerance.
- The repo's check command passes (`make check`, temp HOME/XDG).
