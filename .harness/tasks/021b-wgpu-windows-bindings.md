status: todo
kind: feature
commit: feat(wgpu): bind wgpu-native on Windows
scope: backend/wgpu/internal/webgpu/**,backend/wgpu/internal/webgputest/**,backend/wgpu/internal/draw/**,backend/wgpu/embed_native_test.go,Makefile,.github/workflows/check.yml,.harness/architecture/toolkit.md
not_before: 2026-12-09
depends_on: 021a-wgpu-windows-install

# Load wgpu-native and draw offscreen on windows/amd64

Goal: `webgpu.Load`, the callbacks, the device and `wgpurender.NewDevice` work on windows/amd64 with D3D12; a Windows CI job runs the native tests on WARP.

## Facts (checked in the purego v0.11.0 and Go sources)
- Direct calls with struct arguments are fine on Win64: purego passes a struct of other than 1, 2, 4 or 8 bytes as a pointer to a kept-alive copy (`addStructWindows`).
- Callbacks are not: on Windows `purego.NewCallback` is `syscall.NewCallback`, which panics for an argument over 8 bytes and for anything but one uintptr result. Win64 passes the 16-byte stringView as a pointer to the caller's copy.
- purego has no Dlopen/Dlsym on Windows.

## Model
- Handlers: one untagged file with both sets as named functions, the System V set (`message stringView`, no result) and the Windows set (`message *stringView`, returns uintptr 0); both call `complete` / `report`. Registration per OS: `trampolines_sysv.go`, `trampolines_windows.go`.
- Library seam: `dl_unix.go` (purego, `rtldNoLoad`) and `dl_windows.go` (stdlib syscall: `LoadLibraryExW` with LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|LOAD_LIBRARY_SEARCH_DEFAULT_DIRS for a path, APPLICATION_DIR|SYSTEM32 for the bare name `wgpu_native.dll`; `GetModuleHandleExW` for LoadLoaded; `GetProcAddress`; `FreeLibrary`). `library.go` and `embed.go` call the seam.
- `InstanceBackendDX12 = 1 << 3`; `sTypeSurfaceSourceWindowsHWND = 5`; `surfaceSourceWindowsHWND{Chain, Hinstance, Hwnd}`; exported `WindowsHWND{Instance, Window uintptr}` as a SurfaceSource, accepted by `describeSurface` only for goos "windows" and only with both non-zero.
- Build tag `((darwin || linux) && (amd64 || arm64)) || (windows && amd64)` on every file now tagged `(darwin || linux) && (amd64 || arm64)` here and in `internal/draw`, `internal/webgputest`, root `embed_native_test.go`; the `_other` files take the exact complement. `thread_test.go` stays Unix-only (pthread).
- webgputest: on windows DX12 and ForceFallback; required mode wants a CPU-type adapter. The sandbox test also redirects LOCALAPPDATA, APPDATA, USERPROFILE on windows.

## Steps
- Test first on Linux: handler tables (each Windows handler completes its registry from a `*stringView`); reflection test that each Windows handler type has args of at most 8 bytes, no floats, one uintptr result; `describeSurface` table for WindowsHWND; `layout.c` rows for the HWND struct, its sType and `WGPUInstanceBackend_DX12`, then `make wgpu-layout`.
- Makefile `vet`: `CGO_ENABLED=0 GOOS=windows GOARCH=amd64` and `GOARCH=arm64` `go vet ./backend/wgpu/... ./examples/wgpu-window`.
- CI: job `wgpu-windows` on windows-latest, shell bash: fetch with `go run ./internal/install/cmd/fetch -dir "$GITHUB_WORKSPACE/.cache/wgpu-native" -os windows -arch amd64` (working-directory backend/wgpu), then `CGO_ENABLED=0 UITOOLKIT_WGPU_REQUIRED=1 UITOOLKIT_WGPU_NO_DOWNLOAD=1 UITOOLKIT_WGPU_LIB=<abs dll> go test -count=1 -timeout 15m ./backend/wgpu/...`, timeout-minutes 20. No make (not assumed on the image).
- Docs: toolkit.md (bindings platforms, callbacks on Win64, library loading, tests on WARP).

## Acceptance
- `make check` passes on Linux (cross vet compiles the Windows files and tests).
- Windows CI: the user pushes a branch after this commit. If WARP cannot make the device, or the renderer suite misses its tolerances on WARP, write the measured numbers here and stop: tolerances and a newer WARP need the user's approval (never loosen).
