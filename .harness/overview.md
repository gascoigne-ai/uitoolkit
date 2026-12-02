# Overview

`uitoolkit` is a Go GUI toolkit. It was extracted from gascoigne-workshop (which still uses it) and is being split into a renderer-agnostic toolkit plus renderer modules.

## Layout

The tree for readers, with a dependency diagram, is `docs/layout.md`; this section is the agent's view of the same layout.

Two tiers. The top of the repo is what an app reads and imports: `README.md`, `docs/`, `examples/` and the API packages below. Everything an app does not import directly is behind a name that says so:

- `internal/` (`text`, `rendertest`): shaping and the golden suite, for the renderers and the tests of this repo. Go keeps them from apps.
- `backend/` (`ebiten`, `wgpu`): the renderers, each its own module so that Ebitengine, purego and wgpu-native stay out of the root module. An app imports one, so they cannot sit under `internal/`. `render` and `window` are the contract they implement.

| Package | Role |
|---|---|
| `core` | tokens, colors, geometry, input, clipboard, fonts, `Ctx` drawing calls |
| `view` | element tree, flex layout, runtime, `Behavior`/`Custom` extension point |
| `widget` | components with their own drawing, input or state |
| `markup` | HTML-like templates that build `view` and `widget` trees |
| `theming` | JSON themes, palettes, high-contrast |
| `engine` | frame pacing, key bindings |
| `desktop/*` | OS probes: display scale, key repeat, file chooser, system info, fonts |
| `render`, `internal/text`, `internal/rendertest` | the renderer contract, a GPU-free font measurer, a recording fake and the golden suite every renderer passes |
| `window` | the contract of both renderers' window (Ebitengine and wgpu): options (`Title`, `Size`, `MinSize`, `Resizable`, `Fullscreen`, `Icon`), `Config`, `Runner` |
| `backend/ebiten` | the Ebitengine renderer, its own module (package `ebitenrender`) |
| `backend/wgpu` | the wgpu renderer (package `wgpurender`), its own module, built without cgo: the bindings of wgpu-native (`internal/webgpu`), the rasterisers of paths (`internal/pathmask`) and glyphs (`internal/glyphmask`), a canvas that draws all of `render.Canvas`, text from a glyph atlas, and `window`, which runs a `render.Host` in an X11 or AppKit window of its own, as a `window.Runner` |
| `examples` | the widget `showcase`, on either renderer (`showcase/wgpu` is the one with wgpu alone, without cgo), `wgpu-embed`, a wgpu program with the UI over its own drawing, and `wgpu-window`, a UI in a window of the wgpu renderer; their own module |

```mermaid
flowchart LR
  markup --> widget --> view --> core
  markup --> view
  engine --> core
  theming --> core
  core --> render
  window --> render
  view --> render
  ebiten["backend/ebiten"] --> render
  ebiten --> window
  wgpu["backend/wgpu"] --> render
  wgpu --> window
  wgpu --> native["wgpu-native, loaded at run time"]
```

## Direction

No package of the root module imports Ebitengine: `core`, `view`, `widget`, `markup` and `engine` draw through `render`, and the Ebitengine renderer is the separate module `backend/ebiten`. The wgpu renderer (`backend/wgpu`: own FFI, no CGO) draws all of `render.Canvas`, text included, and can be embedded in another wgpu program (`examples/wgpu-embed`). It opens a window of its own on X11 and on macOS. The neutral `window` package (imports only `render`) holds the options and the `Runner` contract; both renderers implement it (`ebitenrender.NewWindow`, `wgpuwindow.New`). Tasks 020 and 021 add a sub-rectangle and texture target for embedding, and typed handles in place of raw ones. The queue in `tasks/` continues. Order and reasons are in the task files.

## Where to change what

| Change | Where |
|---|---|
| a widget | `widget`: a composition of `view` elements, or a `view.Custom` behavior; options, tests, the package doc index and the markup tables (`CLAUDE.md`, API rules) |
| a primitive (color, geometry, drawing call) | `core` |
| a template attribute | `markup` (rule 9) |
| the look (a token, size, control style, widget look) | the code, `docs/ui-guidelines.md` in the same commit, and the goldens (`style.md`) |
