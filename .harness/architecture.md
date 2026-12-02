# Architecture

Start with `overview.md`.

| File | Module | Covers |
|---|---|---|
| `architecture/toolkit.md` | whole repo | core, view, widgets, markup API and drawing |
| `architecture/toolkit.md` (backend/ebiten) | `github.com/gascoigne-ai/uitoolkit/backend/ebiten` | the Ebitengine renderer, package `ebitenrender`; own `go.mod`, tagged `backend/ebiten/vX.Y.Z` |
| `../docs/ui-guidelines.md` (public), `style.md` (contributors) | whole repo | the interface guidelines and how to build an app; the rules for changing the look |
| (none) | `github.com/gascoigne-ai/uitoolkit/examples` | the widget showcase (`examples/showcase`); own `go.mod`, never tagged |
