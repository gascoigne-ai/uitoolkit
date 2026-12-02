# uitoolkit

A small GUI toolkit for Go: a view tree with flex layout, a widget set, HTML-like templates (`markup`), JSON themes and desktop helpers. It started inside gascoigne-workshop and is now its own repository.

The toolkit draws through the `render` contract, so the root module needs no GPU library and no cgo. You pick a renderer: Ebitengine or wgpu (see [Pick a renderer](#pick-a-renderer)).

## Start here

| I want to... | Go to |
|---|---|
| see every widget | `go run ./examples/showcase` |
| run the smallest app | `go run ./examples/hello` |
| build a first window | [docs/getting-started.md](docs/getting-started.md) |
| know sizes, colors, widgets, keyboard rules | [docs/ui-guidelines.md](docs/ui-guidelines.md) |
| pick a renderer | [docs/renderers.md](docs/renderers.md) |
| read or run the examples | [examples/](examples/README.md) |
| find where code lives | [docs/layout.md](docs/layout.md) |

`examples` is a module of its own; `go.work` joins the four modules for local work. No version is tagged yet, so depend on a local clone through `replace` directives: [getting-started.md](docs/getting-started.md#depending-on-it-today) has the exact `go.mod` lines.

## Pick a renderer

| | Ebitengine (`backend/ebiten`) | wgpu (`backend/wgpu`) |
|---|---|---|
| cgo | needed | none (`CGO_ENABLED=0`) |
| Window | Ebitengine's | its own, on X11 or XWayland (Linux) and macOS |
| Embed in another program | no | yes, over your own wgpu drawing |
| Run the showcase | `go run ./examples/showcase -renderer=ebiten` | `CGO_ENABLED=0 go run ./examples/showcase/wgpu` |

The wgpu renderer loads the pinned wgpu-native library at run time. The first run downloads it into your data directory and checks its sha256 (`UITOOLKIT_WGPU_NO_DOWNLOAD=1` turns that off, `-wgpu-lib` uses a library of your own). Details: [docs/renderers.md](docs/renderers.md).

## Map

The packages an app imports sit at the top of the repository:

| Package | What it is |
|---|---|
| `view` | write views here: element tree, flex layout, runtime |
| `widget` | buttons, fields, tables, dialogs, menus, tabs |
| `markup` | the same trees from HTML-like templates |
| `theming` | JSON themes, palettes, high contrast |
| `core` | tokens, colors, geometry, input, drawing calls |
| `engine` | frame pacing, key bindings |
| `desktop` | display scale, key repeat, file chooser, fonts |
| `render`, `window` | the contracts a renderer and its window implement |

`backend/` holds the renderers, `internal/` the support code shared by them, `examples/` runnable programs, `docs/` the guides. `.harness/` is the agent harness (rules, tasks).

## Develop

`make check` runs everything (needs a display, or `xvfb-run -a make check`). `make wgpu-native` fetches the pinned wgpu-native release into `.cache/` for the wgpu tests.

Licensed under Apache 2.0.
