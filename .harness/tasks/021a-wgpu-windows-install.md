status: blocked
kind: feature
commit: feat(wgpu): install wgpu-native on Windows
scope: backend/wgpu/internal/install/**,.harness/architecture/toolkit.md,.harness/rules.md
not_before: 2026-12-09

# wgpu-native for windows/amd64: pin, target, data directory

Goal: `install.Resolve`, the fetch command and `make wgpu-native` know windows/amd64.

## Decisions (user, 2026-12-09)
- Windows support follows the X11 and macOS window: own code over system libraries, written from Microsoft's documentation, nothing ported. windows/amd64 only; windows/arm64 stays an `errors.ErrUnsupported` stub that builds.
- Minimum system: Windows 11.
- Approved: wgpu-windows-x86_64-msvc-release.zip of the pinned v29.0.1.1, sha256 7e67d7445c42aeb85e30f88930fd8d7d83ee769e3390aeb1ada75ebf3cf78132.

## Blocked: which zip (needs the user)
The msvc DLL imports VCRUNTIME140.dll, which Windows 11 does not include either. Choose one:
- gnu zip (recommended): wgpu-windows-x86_64-gnu-release.zip, sha256 d471e3614733c1d4ddd61bfd19868356477d0d37bf531bf8c6cb64a7f579bd2a; needs approval.
- msvc zip, and the README requires the Visual C++ Redistributable.
- The archive holds `lib/wgpu_native.dll` (no `lib` prefix in the file name).

## Model
- Pin: one `sha256 <zip> <hex>` line. `targets` gets `{"windows", "amd64", <zip>, "wgpu_native.dll"}`.
- `dataDir` on windows: `%LOCALAPPDATA%` (must be absolute, else an error naming LibraryPath and UITOOLKIT_WGPU_LIB) + `uitoolkit\wgpu-native`, checked before the HOME rule (Windows has no HOME). Access stays a lookup by (version, os, arch); no new structure.

## Steps
- Test first: `dataDir("windows", getenv)` table (absolute, relative, empty LOCALAPPDATA); `Resolve` on windows/amd64 is no longer unsupported, windows/arm64 still is; every target is pinned (existing test catches the new row).
- Run the fetch command once by hand for `-os windows -arch amd64` into a temp dir (network): digest accepted, entry found. Say so in the report.
- Docs: toolkit.md install section (Windows data dir, platforms); rules.md approved-deps line names the Windows zip.

## Acceptance
- Tests failed before and pass after; `make check` passes (temp HOME/XDG).
