status: todo
kind: feature
commit: refactor(wgpu): typed handles, no third-party types in the API
scope: renderer/wgpu/**,renderer/ebiten/**,examples/wgpu-embed/**,.harness/architecture/toolkit.md
not_before: 2026-12-01
depends_on: 018-ebiten-window,020-wgpu-embed-target

# No third-party types in the public API

Goal: The exported `NativeDevice`, `NativeQueue`, `NativeEncoder`, `NativeView` (raw `uintptr`) and `Format uint32` become opaque typed values (`Format` an enum with RGBA8Unorm and BGRA8Unorm only); one documented constructor is the only unsafe boundary where a host hands in a raw handle. A test in each renderer module checks that no exported signature names an ebiten, wgpu, X11, Cocoa or purego type, except the listed escape hatches (`NewCanvas`, `KeyFromEbiten`, `KeyToEbiten`, the raw-handle constructor). The exceptions go into `toolkit.md`.

## Model
Model: unchanged

## Acceptance
- Test first: the leak audit fails on today's API for the reasons above, passes after.
- The repo's check command passes (`make check`, temp HOME/XDG).
