status: todo
kind: feature
commit: feat(ebiten): window through the neutral window package
scope: renderer/ebiten/**,examples/**,.harness/architecture/toolkit.md,CLAUDE.md,.harness/overview.md
not_before: 2026-12-01
depends_on: 017-window-package

# Ebitengine renderer implements the neutral window

Goal: `ebitenrender.NewWindow(config window.Config, opts ...Option)` (user, 2026-12-02: the same shape as the wgpu window; `Option` is this module's own type, which may stay empty until a renderer-specific setting is asked for) replaces the Ebitengine global setters and `Run(host, *ebiten.RunGameOptions)` in the public API, so no `ebiten` type is exported by the start-up path. Renderer-specific tweaks become an option of this module that names no Ebitengine type. `NewCanvas(*ebiten.Image)` and the `KeyFromEbiten`/`KeyToEbiten` converters stay as documented adapter escape hatches (user, 2026-12-01: only wgpu embeds).

## Decisions (user, 2026-12-02)
- Scope widened by `CLAUDE.md` (layers line: `renderer/ebiten` imports `render` and `window`) and `.harness/overview.md` (edge `ebiten --> window`).
- The shell builds one `window.Config` for every renderer row; `Run` removes `*ebiten.RunGameOptions`. `Icon` is refused on darwin (`Check`), design in the loop's note: `featuresByOS` table, `Close` inside `Run` returns `ebiten.Termination`.

## Model
Model: unchanged

## Acceptance
- Test first: each option reaches the Ebitengine setting it maps to (through a fake port).
- The showcase starts on Ebitengine through `window`.
- The repo's check command passes (`make check`, temp HOME/XDG).
