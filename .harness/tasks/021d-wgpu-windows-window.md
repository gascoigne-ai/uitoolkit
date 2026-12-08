status: todo
kind: feature
commit: feat(wgpu): standalone window loop on Windows
scope: backend/wgpu/window/**,backend/wgpu/internal/webgpu/imports_test.go,Makefile,.github/workflows/check.yml,CLAUDE.md,.harness/architecture/toolkit.md,.harness/rules.md,examples/wgpu-window/**
not_before: 2026-12-09
depends_on: 021b-wgpu-windows-bindings,021c-wgpu-win32-messages

# wgpuwindow on windows/amd64: open, draw, input, resize, DPI, close

## Decisions (user, 2026-12-09)
- Minimum system: Windows 11.
- System DLLs approved: user32, kernel32, gdi32, imm32, shcore, dwmapi (rules.md gets the line). Loaded with LoadLibraryExW(..., LOAD_LIBRARY_SEARCH_SYSTEM32), called through stdlib syscall; no purego in win32.
- Verification: Windows CI plus the user's manual checklist (in gascoigne-workshop `.harness/release.md`).

## Model
- `win32` `_windows.go`: class registered once (arrow cursor, no background brush); one process-wide WndProc (`syscall.NewCallback`, recovers a panic into a failure); `windows map[hwnd]*Window` under a mutex plus a `creating` slot for messages inside CreateWindowExW; lParam structs copied with RtlMoveMemory, never uintptr -> unsafe.Pointer.
- WndProc: WM_CLOSE / WM_QUERYENDSESSION -> CloseRequest (no DefWindowProc for WM_CLOSE); WM_ERASEBKGND returns 1; WM_PAINT to DefWindowProc; WM_SYSCOMMAND SC_KEYMENU returns 0; WM_SYSKEYDOWN also to DefWindowProc (Alt+F4); WM_SETCURSOR at HTCLIENT sets ours; WM_GETMINMAXINFO min track size = minimum at current DPI grown by AdjustWindowRectExForDpi (not when fixed or fullscreen); WM_DPICHANGED -> SetWindowPos(suggested rect) + DPI; SetCapture on a button down, ReleaseCapture when none is down; WM_UNICHAR UNICODE_NOCHAR returns TRUE; WM_IME_* to DefWindowProc (system composition window; no caret position exists in the contract, as XIMPreeditNothing on X11); LControl down peeks (PM_NOREMOVE) for a RAlt down with the same time.
- Process: SetProcessDpiAwarenessContext(PER_MONITOR_AWARE_V2) once, before any HWND (documented as a process-wide side effect, like the X11 locale); the minimum is Windows 11 (user, 2026-12-09), so no version check or older-system fallback.
- host `system_windows.go` (windows && amd64): openSystem locks the OS thread (Close unlocks; Run on another thread is an error); create hidden at CW_USEDEFAULT; scale = GetDpiForWindow/96; `physicalSizes` -> SetClientSize; `openSurface(asked, InstanceBackendDX12, webgpu.WindowsHWND{GetModuleHandleW(0), hwnd})`. native.go / system_other.go tags widened / complemented. `featuresBySystem["Windows"]` = Resizable, MinSize (Icon and Fullscreen come in 021e); platform string "the wgpu renderer on Windows".
- poll: drain PeekMessage/TranslateMessage/DispatchMessage; if nothing came and a deadline is set, MsgWaitForMultipleObjectsEx(1, &timer, INFINITE, QS_ALLINPUT, MWMO_INPUTAVAILABLE) with a high-resolution waitable timer (CreateWaitableTimerExW HIGH_RESOLUTION); no deadline waits for a message only; drain again; Modifiers and GetCursorPos/ScreenToClient each poll. wake = PostMessageW(WM_APP) (any goroutine; no nap slices on Windows).
- liveResizer: WM_ENTERSIZEMOVE starts SetTimer(USER_TIMER_MINIMUM); WM_TIMER and WM_SIZE in the modal loop call the live redraw; WM_EXITSIZEMOVE kills it. Ticks and frames go on during edge and title-bar drags; an open system menu gives none.
- Cursors: `[6]uint16` IDC ids by render.Cursor (ARROW, SIZEWE, SIZENS, SIZENWSE, SIZENESW, SIZEALL), handles from LoadCursorW(0, id) once.
- `window/internal/win32test` (stdlib only): SendInput with KEYEVENTF_SCANCODE, mouse input, LoadKeyboardLayoutW("00000409"), MapVirtualKeyExW.

## Steps
- Test first (live, `live_windows_test.go`, skip without library, fail in required mode): window opens and presents on WARP; resize through SetWindowPos reconfigures; ShowWindow minimize/restore goes hidden/shown with no configure at 0x0; WM_CLOSE ends Run with nil; DestroyWindow behind its back ends Run with an error; Wake from another goroutine ends a wait within one tick; Run on another thread fails; DPI read is 96 or more; SendInput keys reach Down by render.Key and typed text (US layout); the scan-code fixture equals MapVirtualKeyExW for every row; the cursor set per render.Cursor.
- Makefile vet already covers windows; CI job `wgpu-windows` also runs `./backend/wgpu/window/... ./examples/wgpu-window`.
- Docs: toolkit.md window section (Windows: phase mapping, loop, live resize, DPI, IME, what differs from Ebitengine), layer table; rules.md system DLLs line.

## Acceptance
- `make check` passes on Linux; Windows CI green after the user's push; manual items are the user's, listed in the workshop release checklist.

## Unconfirmed defaults
The user asked for changes to the proposed defaults and has named only Windows 11 so far. Confirm before running: dark title bar, exe icon and code signing deferred; message box on start failure; wgpu-native license texts in the zip; live redraw during resize.
