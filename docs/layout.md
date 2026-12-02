# Repository layout

Top level is what an app reads and imports. What an app does not import sits behind a name that says so.

```text
README.md  CHANGELOG.md  LICENSE  Makefile  go.work
docs/        guides (start at docs/README.md)
examples/    runnable programs, a module of its own
core view widget markup theming engine desktop render window    the API (root module)
backend/     renderers: ebiten/ and wgpu/, a module each
internal/    support code shared by the renderers and the tests
.harness/    agent harness: rules, architecture notes, tasks
```

## Where renderer code lives

`backend/ebiten` and `backend/wgpu` (with `backend/wgpu/window`) are the public face of a renderer: small packages an app imports. Their implementation is in the `internal/` of the same module, for example `backend/wgpu/internal/webgpu` (wgpu-native bindings) and `backend/wgpu/window/internal/x11`. The top-level `internal/` holds only what several modules share: `text` (shaping and metrics without a GPU) and `rendertest` (a recording fake and the golden suite). A renderer implementation cannot sit in the top-level `internal/`: the root module must not import Ebitengine or purego, so each would need a module of its own.

## Dependencies

```mermaid
flowchart LR
  markup --> widget --> view --> core
  markup --> view
  engine --> core
  theming --> core
  core --> render
  view --> render
  window --> render
  ebiten["backend/ebiten"] --> render
  ebiten --> window
  wgpu["backend/wgpu"] --> render
  wgpu --> window
  examples --> markup
  examples --> ebiten
  examples --> wgpu
```

The exact import rules, which tests enforce, are in `CLAUDE.md` and `.harness/architecture/toolkit.md`.
