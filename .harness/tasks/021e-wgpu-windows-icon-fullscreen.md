status: todo
kind: feature
commit: feat(wgpu): window icon and fullscreen on Windows
scope: backend/wgpu/window/**,.harness/architecture/toolkit.md
not_before: 2026-12-09
depends_on: 021d-wgpu-windows-window

# Icon and Fullscreen honored on Windows

## Model
- Icon: per WM_SETICON size (GetSystemMetricsForDpi SM_CXICON for ICON_BIG, SM_CXSMICON for ICON_SMALL) the image chosen by `win32` (021c); CreateDIBSection color bitmap + empty 1-bpp CreateBitmap mask -> CreateIconIndirect; both HICONs and bitmaps destroyed in Close (bitmaps right after CreateIconIndirect). Re-sent on WM_DPICHANGED. An icon Windows cannot hold is a plain error from New before the window is made (same bounds as X11).
- Fullscreen: WS_POPUP at the rcMonitor of MonitorFromWindow(MONITOR_DEFAULTTONEAREST) before show; no minimum; drawn at monitor size; no toggle (contract has none; Alt+F4 closes).
- `featuresBySystem["Windows"]` gains Icon and Fullscreen.

## Steps
- Test first: featuresBySystem accepts all four on Windows (pure, every OS); live (Windows): WM_GETICON returns non-zero big and small icons; a fullscreen window's client rect equals the monitor rect and its style has WS_POPUP; a too-big icon fails New.
- Docs: toolkit.md (icon and fullscreen on Windows; the exe's Explorer icon needs a resource, not done).

## Acceptance
- `make check` passes; Windows CI green after the user's push.
