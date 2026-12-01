status: blocked
kind: feature
commit: feat(wgpu): fullscreen window
scope: renderer/wgpu/window/**,.harness/architecture/toolkit.md
not_before: 2026-12-02
depends_on: 019-wgpu-window-neutral

# wgpu window: Fullscreen

Blocked: backlog (user, 2026-12-02). Unblocked when the user asks for it.

Goal: `window.Fullscreen()` works on X11 (`_NET_WM_STATE_FULLSCREEN` before map; Xvfb has no window manager, so a live check needs one) and macOS (`toggleFullScreen:` after show; asynchronous, a new Space, interacts with live resize). Until then task 019 refuses it through `Check`, while Ebitengine honors it on Linux, so one `Config` can run on ebiten and fail on wgpu.

## Model
Model: the window gets a fullscreen phase in its state table; the design settles it.

## Acceptance
- Test first: option reaches the platform; the refusal in `supportedFeatures` goes.
- The repo's check command passes (`make check`, temp HOME/XDG).
