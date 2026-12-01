status: todo
kind: feature
commit: feat(window): neutral window contract
scope: window/**,CLAUDE.md,.harness/architecture/toolkit.md,.harness/layers.txt,.harness/overview.md
not_before: 2026-12-01
depends_on: 016-wgpu-window

# A renderer-neutral window package

Goal: An application starts the same way on every renderer. Today ebiten has `Run(host, *ebiten.RunGameOptions)` plus Ebitengine's global setters, and the wgpu window has `window.New(opts).Run(host)`; the showcase hides the difference behind `shell.Backend`. A new root package `window` (imports only `render`) holds the contract: options per the API rules (`Title`, `Size`, `Resizable`, `Fullscreen`, `Icon`, `MinSize`; flags take no argument; later option wins) and a runner with `Run(host render.Host) error` and `Close()`. Renderers implement it (018, 019); `016z-wgpu-wayland` becomes a third implementation. Layer rows in `CLAUDE.md`, `toolkit.md` and `layers.txt`, plus an import-guard test.

## Decisions (user, 2026-12-01)
- A separate root package `window`, not part of `render`.
- No type of a renderer or OS library appears in it.

## Open
- An option a platform cannot honor: an error from `Run` or a documented no-op per option. Ask the user before building.

## Model
Model: options are a closed set of values folded into one config struct; the design settles the rest.

## Acceptance
- Test first: option folding (later wins, defaults), import guard.
- The repo's check command passes (`make check`, temp HOME/XDG).
