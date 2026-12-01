status: blocked
kind: feature
commit: feat(wgpu): window icon on X11
scope: renderer/wgpu/window/**,.harness/architecture/toolkit.md
not_before: 2026-12-02
depends_on: 019-wgpu-window-neutral

# wgpu window: Icon on X11

Blocked: backlog (user, 2026-12-02). Unblocked when the user asks for it.

Goal: `window.Icon(images...)` on X11 through `_NET_WM_ICON` (an array of C longs, encoded by pure, testable code). macOS has no window icon: `Icon` stays refused there by contract (the Dock icon is `desktop.SetDockIcon`). Until then task 019 refuses it on both.

## Model
Model: unchanged

## Acceptance
- Test first: the encoding of images into the property; the X11 row of `supportedFeatures` gains `FeatureIcon`.
- The repo's check command passes (`make check`, temp HOME/XDG).
