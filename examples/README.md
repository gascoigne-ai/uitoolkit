# Examples

A module of its own; `go.work` joins it to the toolkit.

| Example | What it shows | Run |
|---|---|---|
| `hello` | the smallest app: a field, a button, a counter | `go run ./examples/hello` |
| `showcase` | every widget in one window; both renderers, wgpu by default | `go run ./examples/showcase` (`-renderer=ebiten` for Ebitengine) |
| `showcase/wgpu` | the same, on wgpu without cgo | `CGO_ENABLED=0 go run ./examples/showcase/wgpu` |
| `wgpu-window` | a UI in a window of the wgpu renderer | `CGO_ENABLED=0 go run ./examples/wgpu-window` |
| `wgpu-embed` | the UI over a program's own wgpu drawing; opens no window, writes a PNG | `make wgpu-native`, then see the command in `wgpu-embed/main.go` |
