# Rules

Adds to the shared `common/rules.md`, `common/commit-style.md` and `common/code-style.md`.

- Approved deps: `github.com/hajimehoshi/ebiten/v2`, only in the `renderer/ebiten` and `examples` modules and never in the root module (GPU window, input, 2D drawing, `text/v2`) and its transitive requirements, `golang.org/x/image` (embedded Go fonts, SVG raster, `font/sfnt`, and the wgpu renderer's path coverage, with `golang.org/x/sys` as its indirect requirement), `github.com/go-text/typesetting` (shaping and metrics for `render/text`), `github.com/ebitengine/purego` as a direct dependency of `renderer/wgpu` and of `examples` (the binding of `examples/wgpu-embed`), and the wgpu-native shared library, pinned by version and sha256 in `renderer/wgpu/internal/install/wgpu-native.pin` (fetched into `.cache/` by `make wgpu-native`, a Go command of `renderer/wgpu/internal/install` that needs no curl, unzip or sha256sum, never committed). The wgpu renderer strokes paths with its own code (user, 2026-11-28). Anything else, including a new pin of wgpu-native, needs the user's approval first.
- The wgpu tests also use Mesa's software Vulkan driver on Linux (`mesa-vulkan-drivers`, `libvulkan1`).
- The wgpu window loads system libraries at run time: `libX11.so.6` on Linux (and `libXtst.so.6` in tests only); libobjc, AppKit, Foundation, QuartzCore and libSystem on macOS, through purego and its `purego/objc` package (user, 2026-11-29).
- cgo is allowed only in the Ebitengine renderer's dependencies (Ebitengine needs it for windowing on Linux). The toolkit (root) module itself stays free of cgo, and the wgpu renderer is built with `CGO_ENABLED=0`.
- Layers are in `CLAUDE.md` and `architecture/toolkit.md`. Drawing and layout stay separate: layout is pure (rects in, rects out) and unit-tested without a GPU. Draw code is thin.
- Persisted key names: shortcut strings users store in config come from `render.Key.String()`. Any key type change keeps them readable (task 002 freezes the table).

## Design
- Every design or plan (a task design note, a layout change, a new package) is made by an Opus agent (`model: opus`), read-only, before any code is written. Do not design on a smaller model.

## Tasks
- Finish a task completely before starting another. An item that cannot be done is written into the task file with the reason and what would unblock it; the user decides whether the task closes.

## Ambiguity
- When a request, task item or design can be read in more than one way, or a choice changes behavior the user would notice, ask before building: put the options, with a recommendation first, to the user and wait. A choice with a conventional default, or a fact in the code, is decided and mentioned in the report.
- Record the answer in the task file; when it matters after the task, also in the doc comment of the code it shapes.

## Untrusted input
- Anything from a file, clipboard or import is untrusted: parsers return an error, never panic, hang or grow without bound. A new parser gets a fuzz target (`FUZZ_TARGETS` in the Makefile).
