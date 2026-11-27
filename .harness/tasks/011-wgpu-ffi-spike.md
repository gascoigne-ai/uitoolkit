status: todo
kind: feature
commit: feat(wgpu): spike the no-CGO wgpu-native bindings
scope: renderer/wgpu/**,.harness/rules.md,go.work,go.work.sum,Makefile,.github/workflows/check.yml,.github/actions/wgpu-deps/**,.gitignore,.harness/architecture/toolkit.md,.harness/overview.md,CLAUDE.md,.harness/tasks/011-wgpu-ffi-spike.md
not_before: 2026-11-25
depends_on: 010-rendertest-suite

# Prove purego can drive wgpu-native with CGO_ENABLED=0

Goal: **Asks the user first**: `github.com/ebitengine/purego` becomes a direct dependency. New module `renderer/wgpu`. Spike (throwaway notes in the task file, then a small package): `Dlopen` of `libwgpu_native`; instance, adapter, device through the async callbacks; by-value structs (`CallbackInfo`, `WGPUStringView`) and which purego forms work on linux/amd64; float args via `RegisterFunc`; callbacks registered once and dispatched by userdata (slots are limited and never freed); callbacks on foreign threads; pinning of nested descriptors (`runtime.Pinner`) or C memory; surface status Outdated/Lost. Generate struct offsets from the pinned `webgpu.h` with a C compiler in CI and compare in a test. Pin the wgpu-native version.

Decision (user, 2026-11-26): `github.com/ebitengine/purego` is approved as a direct dependency; add it to the approved list in `.harness/rules.md` when it lands.

## Decisions (user, 2026-11-28)
- The pinned wgpu-native release may be downloaded: `make wgpu-native` fetches it, checks its sha256 and unpacks it into a gitignored `.cache/`; never committed. `rules.md` lists it, pinned by version and hash.
- Mesa's software Vulkan driver (`mesa-vulkan-drivers`, `libvulkan1`) is installed in CI and the check container; there and in CI the native tests must run, not skip.
- Scope is widened to the files the new module needs, including the layers line of `CLAUDE.md`.
- "We should support OSX": the bindings are proven on macOS too (Metal): the native tests pass on a Mac and in a macOS CI job.
- The live surface Outdated/Lost check moves to `016`, which has a window; here only the status-to-action table is tested.

## Model
Model: handle types are `uintptr` newtypes; invariant: no Go pointer is retained by C after a call returns.

## Acceptance
- Test first: offset test against the generated table; a test that clears a texture on a software adapter and reads it back (skipped when the library is absent).
- Builds with `CGO_ENABLED=0`.
- The repo's check command passes (`make check`, temp HOME/XDG).
