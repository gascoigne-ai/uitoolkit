# Renderers

The toolkit draws through `render.Canvas` and runs in a window that implements `window.Runner`. Two renderers exist, each its own Go module under `backend/`, so the root module has no GPU dependency.

| | `backend/ebiten` | `backend/wgpu` |
|---|---|---|
| Packages | `ebitenrender` | `wgpurender` (drawing), `wgpuwindow` (window) |
| Built on | [Ebitengine](https://ebitengine.org) | wgpu-native, bound with purego |
| cgo | needed; on Linux the X11 and OpenGL dev packages | none; build with `CGO_ENABLED=0` |
| Platforms | what Ebitengine supports | Linux (X11, XWayland) and macOS |
| Embedding | no | yes: draw the UI over your own wgpu frame (`examples/wgpu-embed`) |

## Ebitengine

`ebitenrender.NewWindow` opens the window; `ebitenrender.NewDevice` makes the drawing device. [getting-started.md](getting-started.md) lists the Linux packages Ebitengine needs.

## wgpu

`wgpuwindow.New` opens a window of its own; `wgpurender.NewDevice` draws into a wgpu device you already have. The renderer loads the pinned wgpu-native shared library at run time:

- the first run downloads it into your data directory and checks its sha256;
- `UITOOLKIT_WGPU_NO_DOWNLOAD=1` turns the download off;
- `-wgpu-lib` (the examples) or the `LibraryPath` option uses a library of your own;
- `make wgpu-native` fetches the pinned release into `.cache/` for the tests.

The Linux window loads `libX11.so.6` at run time.

## Writing a renderer

Implement `render.Canvas` and a `window.Runner`, then run the golden suite of `internal/rendertest` against it; both existing renderers pass it. [layout.md](layout.md) shows where the contracts sit.
