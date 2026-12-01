status: todo
kind: feature
commit: feat(ebiten): window through the neutral window package
scope: renderer/ebiten/**,examples/**,.harness/architecture/toolkit.md
not_before: 2026-12-01
depends_on: 017-window-package

# Ebitengine renderer implements the neutral window

Goal: `ebitenrender.NewWindow(opts ...window.Option)` replaces the Ebitengine global setters and `Run(host, *ebiten.RunGameOptions)` in the public API, so no `ebiten` type is exported by the start-up path. Renderer-specific tweaks become an option of this module that names no Ebitengine type. `NewCanvas(*ebiten.Image)` and the `KeyFromEbiten`/`KeyToEbiten` converters stay as documented adapter escape hatches (user, 2026-12-01: only wgpu embeds).

## Model
Model: unchanged

## Acceptance
- Test first: each option reaches the Ebitengine setting it maps to (through a fake port).
- The showcase starts on Ebitengine through `window`.
- The repo's check command passes (`make check`, temp HOME/XDG).
