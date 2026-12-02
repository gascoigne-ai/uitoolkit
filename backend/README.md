# Renderers

Pick one; an app imports one of them. Each is a Go module of its own.

| Directory | Package | Use it when |
|---|---|---|
| `ebiten/` | `ebitenrender` | you want Ebitengine's window and are fine with cgo |
| `wgpu/` | `wgpurender` | you draw the UI into your own wgpu program, without cgo |
| `wgpu/window/` | `wgpuwindow` | you want the wgpu renderer in a window of its own (X11, macOS) |

More in [../docs/renderers.md](../docs/renderers.md).
