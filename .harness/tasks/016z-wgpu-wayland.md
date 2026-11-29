status: blocked
kind: feature
commit: feat(wgpu): standalone window loop on Wayland
scope: renderer/wgpu/window/**,renderer/wgpu/internal/webgpu/**,Makefile,.github/**,.harness/architecture/toolkit.md
not_before: 2026-11-29
depends_on: 016-wgpu-window

# wgpu window: native Wayland

Blocked: backlog (user, 2026-11-29). Unblocked when the user asks for it. Until then the X11 window runs under XWayland, at scale 1 on a HiDPI screen.

Goal: A native Wayland window. It needs `libwayland-client` and `libxkbcommon`, xdg-shell, decorations (xdg-decoration or libdecor), IME (text-input-v3), cursor shapes (`wp_cursor_shape_v1` or libwayland-cursor), fractional scale (`wp_fractional_scale_v1` with viewporter) and the Wayland surface source of wgpu-native. The libraries need the user's approval.

## Model
Model: the platform port gets a third implementation; the design settles it.

## Acceptance
- Test first: event translation tests; the showcase runs in a native Wayland window.
- The repo's check command passes (`make check`, temp HOME/XDG).
