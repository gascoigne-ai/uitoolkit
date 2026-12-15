## render: the renderer contract

`render` says what the toolkit draws through and what a renderer runs: `Canvas`, `Image`,
`Offscreen`, `Path` and `Stroke`, `FontSource` and `Face`, `Device`, `InputState`, `Key`, `Cursor`
and `Host`. `core.Ctx`, `view` and `widget` draw through it and import no GPU library
(`TestCoreImportsNoEbiten`, `TestViewImportsNoEbiten`, `TestWidgetImportsNoEbiten`, and the same for
`engine` and `desktop/systeminfo`). Each guard also rejects any import under `backend/`. `render.Graphics` is the record a renderer fills for the
system report (name and version of the renderer, graphics library, GPU memory, monitor, window).

Invariants:

- **Standard library only.** `render` imports no GPU library and nothing of this module;
  `internal/rendertest` imports only `render` besides. `TestRenderImportsOnlyStandardLibrary` checks
  both.
- **Sub clips without translating.** `Sub(clip)` is the same surface with bounds
  `Bounds().Intersect(clip)` in the same coordinates, because widgets draw in absolute ones.
- **Device pixels, no snapping.** A canvas draws the coordinates it gets; snapping is the caller's.
  `Box` holds floats; `image.Rectangle` is for whole-pixel bounds and clips.
- **Premultiplied color.** Every `color.RGBA`, and what `ReadPixels` returns, is
  alpha-premultiplied.
- **Own images only.** A renderer panics on an `Image` it did not make.
- **Face is comparable.** It is `Source` and `Size`, written as a literal, and is a cache map key.
  `FontSource` implementations are pointer types, and it has no method that makes a face.
- **Offscreen is live, then released.** After `Release` no method may be called.
- **Stroke.** The zero cap is butt and the zero join is miter; a zero `MiterLimit` makes every join
  a bevel.
- **Keys.** `KeyUnknown` is 0 and its name is "". Every other key up to `KeyMax` has a unique name,
  its constant without `Key`, from one table (`keyNames`). Names are frozen because users store
  them in shortcut settings; numbers are not. Aggregate modifiers (`KeyControl`...) and the left and
  right ones both exist.
- **Host.Draw false keeps the previous frame.**
- **Input is states and durations.** `InputState.Down` lists the keys that are down with how many
  ticks each has been; 1 is the tick it goes down, a tap within one tick included, so "just
  pressed" is derived and not reported twice. An aggregate has 0 ticks: it is held, never pressed.
- **Fakes.** `rendertest.Canvas` and its Subs record one list of ops in paint order, each with the
  bounds it was drawn in. Its `Offscreen` panics on use after `Release`, but still answers
  `Bounds` and `Ops` so a test can read what was drawn. It holds no pixels.

## window: the window contract

`window` is what an application asks of a renderer's window and what a renderer runs: the options
`Title`, `Size`, `MinSize`, `Resizable`, `Fullscreen` and `Icon`, the `Config` they fold into
(`NewConfig`), `Feature`, `UnsupportedError` and `Runner`. It is separate from `render` because the
toolkit never opens a window. It imports only `render` and the standard library, held by
`TestWindowImportsOnlyRender` (there is no `layers.txt`; a repo-wide layer script is a later task).
No type of a renderer or OS library appears in it.

Invariants:

- **One source of defaults.** `NewConfig` is the only place: no title, 640x480, no minimum size, a
  fixed size, a window, no icon. `Config` has unexported fields and getters; later option wins and a
  flag cannot be turned off.
- **Sizes are logical pixels**, before the device scale. With `Fullscreen`, `Size` is the size when
  leaving full screen.
- **Asked is computed.** `Config.Asked` lists the features set away from their default
  (`Resizable`, `MinSize`, `Fullscreen`, `Icon`), in `Feature` order. `Title` and `Size` are not
  features.
- **An option a platform cannot honor is an error.** `Config.Check(platform, supported...)` first
  refuses a size no window can have (plain error: a side of `Size` below 1, of `MinSize` below 0, or
  a `MinSize` larger than `Size`), then returns `*UnsupportedError` (wraps `errors.ErrUnsupported`)
  for the first asked feature not supported.
- **Icon is the window's own.** A renderer that cannot show a title-bar or taskbar icon returns
  `UnsupportedError` from `Run`. macOS has none; its Dock icon is `desktop.SetDockIcon`.
- **Runner.** `Run(host)` runs once and calls `Check` before it shows anything; it returns nil when
  the window is asked to close and an error when the host, window or surface fails. `Close`
  releases everything, is safe twice and before or after `Run`, and ends a running `Run` with nil.
  Both renderers implement it: `ebitenrender.NewWindow` (see its section) and `wgpuwindow.New`
  ([the wgpu window](#the-window-package-wgpuwindow)).
  The runner is made and run on the main goroutine (macOS). A limit of one renderer (the wgpu
  maximum side) is that renderer's error.

| Collection | Access pattern | Structure | Rejected | Revisit when |
|---|---|---|---|---|
| options | folded once, in call order | variadic `[]Option` | a map by name (loses order, later-wins) | never needed more than a fold |
| `Config.icon` | read whole by a renderer | `[]image.Image`, copied in and out | the caller's slice (aliasing) | an icon needs a size key |
| `Asked` | read in a fixed order | `[]Feature` built on call, in `Feature` order | a stored set (a second source of truth) | features pass a dozen |
| feature names | index by `Feature` | array table `featureNames` | a switch | never |

## internal/rendertest: the golden suite

`RunSuite(t, device, tolerance, opts...)` is the picture half of the contract: every renderer draws
the same scenes and compares them with the same goldens. The other half of what a renderer is held
to, whole widgets, is the section goldens of `examples/showcase`, which share `Tolerance` and
`Compare` with the suite. Ebitengine draws them and is held to them exactly; the wgpu renderer to a
limit for each shot.

- **Scenes.** An ordered list in `scenes.go`, each a name and a draw func over a 128x96 surface that
  is cleared and filled with an opaque backdrop first. Together they draw every `Canvas` method and
  `Offscreen.Clear` (`TestScenesCoverEveryCanvasOp`, on fakes). A scene draws the same every time,
  builds its images in code and releases its offscreens.
- **Stages.** Apart from the backdrop and `Clear`, a scene uses the ops of one stage: geometry
  (rectangles, rounded shapes, lines), pictures and paths, or text; its doc comment names it. A
  renderer needs `NewFontSource`, `NewOffscreen`, `Clear`, `ReadPixels` and `FillRect` before any
  scene runs, and `Only` picks the scenes it is ready for. Rounded shapes through a `Sub` have a
  scene of their own, `sub-round-shapes`, apart from `sub-shapes`, so that a renderer can hold its
  rounded scenes to a tolerance of their own.
- **Passing.** A renderer declares a `Tolerance`: pixels whose channels differ by at most
  `NoiseFloor` are not counted; of the rest at most `MaxPixels` may differ, each channel by at most
  `MaxDelta`. A failing scene writes `<scene>.got.png` and `<scene>.diff.png` to its
  artifact directory; `go test -artifacts` keeps it.
- **Goldens.** `testdata/golden/<scene>.png`, one for each scene and no other, embedded with the font
  (Liberation Sans, licence beside it), so a renderer in any module runs the suite. They are what
  Ebitengine, the reference, draws at tolerance zero (`backend/ebiten/suite_test.go`) on Linux amd64
  in CI's image under Xvfb and Mesa; other machines, macOS included, do not match, and no test skips.
  A golden is opaque, so it reads back from its PNG byte for byte.
- **Regeneration.** In that environment, from the root: `xvfb-run -a go test -race
  ./backend/ebiten -update`, then look at every changed PNG. The goldens are embedded when the
  test binary is built, so the next run sees them. `WriteGoldens` refuses a tolerance, a picture that
  is not opaque and one that shows only the backdrop.
- **Atlas placement.** One run of the suite is exact, alone, with the package's other tests and in a
  shuffled order. Repeated runs in one process are not: from about the twelfth of `-count=20`,
  `draw-image` differs in 12 pixels by 1, because Ebitengine has by then moved the source picture on
  its atlas, which changes how linear sampling rounds. Keeping the offscreen off the atlas does not
  help; only images from `NewImage` kept off it did, which costs draw batching in every program, so
  the renderer keeps them on it.
- **API audit.** `CheckAPI(t, moduleRoot, banned, exceptions)` is the check a renderer module runs on
  its own exported API (`TestExportedAPINamesNoForeignType`, in `backend/ebiten` and `backend/wgpu`).
  It reads the source of the module (no type information, so only the types as written, not what a call
  returns), every non-test file of every directory but `internal` and `testdata`, whatever the build
  tags, and follows what a caller can name from each exported function, type (aliases and constraints
  too), constant, variable and method of an exported type: parameters, results, exported and
  embedded fields, exported and embedded interface members, and the types of the module these
  mention. It reports a type of a banned import path, any package under an `internal` directory, a
  `uintptr` and an `unsafe.Pointer`, and a constant or variable whose initializer uses a banned
  package. Unexported members are not followed, so a sealed interface passes. `exceptions` maps a
  root (`Device.NewCanvas`) to its reason; one that matches no leak fails as stale. The walker has a
  table test of its own over source snippets (`TestAuditFindsEveryLeak`). Revisit when a renderer
  needs a leak found through an untyped initializer, which would take `go/types`.
- **Where the reference breaks the contract.** `StrokeRoundRect` with a width that is not whole draws
  its corners with the width cut to a whole pixel and its sides in full (the toolkit itself passes
  whole widths, `Ctx.LineWidth`). The goldens pin this, so fixing it changes `stroke-round-rect`.
  The wgpu renderer keeps the width.

## internal/text: measuring and shaping without a GPU

`internal/text` implements `render.FontSource` over go-text/typesetting, so layout (wrap, ellipsis,
caret) gets the same widths on every renderer and in tests. Non-test code imports only `render`,
go-text/typesetting and `x/image/math/fixed` (`TestRenderTextImports`). `render.Face` stays
`{Source, Size}`: `text.FontSource` is just another pointer source.

- **Source.** `NewFontSource(data)` parses one font file; a collection or corrupt data is an error,
  never a panic (`FuzzNewFontSource`). Ascent and descent come from the horizontal extents.
- **Hostile fonts.** A file that parses can still make go-text panic later: `Measure` then gives 0,
  and `AppendGlyphs` and `AppendOutline` append nothing (`FuzzGlyphs`). A composite `glyf` glyph
  is expanded by go-text once for each component at each of 21 levels and blocks only a loop on
  the current path, so F components over 20 levels cost F^20 calls before the cap on segments can
  look (`TestExplodingCompositeOutlineIsAnsweredInBoundedTime`). `NewFontSource` therefore
  estimates the work of each glyph from the `glyf` table (`outlineCosts`, with the same table
  go-text loads) and `AppendOutline` gives nothing for a glyph over `maxOutlineWork` (2^18: a
  visit of a glyph or a component reference, or a point, is one unit; real composites visit under
  100 glyphs). The estimate is an upper bound that does not stop at a loop, so a glyph that
  refers to itself may be refused; `FuzzOutlineWork` holds it to go-text's real output.
- **Measure.** The widest line, lines split at `\n \v \f \r`, NEL, LS and PS (CRLF is one break).
  Widths are summed in 26.6 fixed point at a size truncated to 1/64 px, as Ebitengine's `text/v2`
  does, and bidi runs are not reordered, which cannot change a width.
- **Chunks.** A line is shaped in chunks, cut after a sentence terminator cluster (and its marks),
  at bidi level changes, and after 4 KiB at a space or tab, because that is where Ebitengine cuts and
  a cut drops kerning across it. `chunks.go` is our own code for the same rule; it is checked
  against Ebitengine's STerm and ATerm tables (two characters newer than Go's Unicode tables are
  added by hand). Each chunk keeps its bidi level.
- **Glyphs.** `AppendGlyphs` is for a renderer that draws its own glyphs. For each it gives the
  `GlyphID`, `Mask` (the pixels its coverage mask covers, from the top left of the line box) and
  `Pen` (the outline's origin inside the mask). They are what Ebitengine's `text/v2` draws for a
  string at the origin with no line spacing, so every line starts at x 0 on one baseline, the ascent
  below the top.
  - *Order.* Left to right as shown: the chunks of a line are reordered by their levels (UAX #9,
    L2), then the runs inside a chunk by theirs. A chunk is shaped on its own, so a space at the
    edge of a right-to-left chunk takes the line's left-to-right direction, as in `text/v2`.
  - *Sizes.* Shaping and glyph boxes use the size cut to 1/64 px; the baseline (cut to 1/64 px) and
    the subpixel bins come from the size as asked for.
  - *Subpixel.* The origin's x is cut toward zero to one of 8, 4, 2 or 1 places a pixel (line
    height below 20, below 40, below 80, 80 px and more); its y is cut downward to a whole pixel.
  - *Box.* The font's extents of the glyph, scaled in `float32` and cut to 1/64 px. The mask has a
    column and a row more. A glyph with an empty box, or a corner past 2^23 px, has no mask.
- **Outlines.** `AppendOutline` gives a glyph's outline in pixels from its origin, y down.
  `OutlineSegment` keeps quadratic curves, which `render.Segment` has none of, because raising one to
  a cubic changes its flattening. Past 65536 segments, with a point that is not finite or with a
  number above 16 bits (go-text would wrap it) nothing is appended. The cap bounds what is
  returned, not go-text's own work, which comes first. For a `glyf` glyph that work is bounded by
  a budget (`maxOutlineWork`, below). The subroutines of a CFF glyph are not bounded yet: a font
  can make go-text spend exponential time there (follow-up task 014x-cff-subroutine-bound).
- **Plain outlines only.** There is no fallback font. A color (COLR), bitmap or SVG glyph has the
  box and outline of its plain glyph, which may be empty, while `text/v2` draws it in color (a COLR
  glyph in the union of its layers' boxes). In a font with bitmap strikes the box is a strike's, and
  `text/v2` also picks a strike by the size, which `internal/text` does not: the two may differ there,
  and the mask may not hold the outline. No test font has these tables.
- **Concurrency.** One mutex guards the shaper, segmenter, buffers and go-text's extents cache.
- **Glyphs over the budget.** `FontSource.overBudget`:

  | collection | access | structure | rejected | revisit when |
  |---|---|---|---|---|
  | `overBudget`, the glyphs of the `glyf` table whose expansion costs over `maxOutlineWork` | built once in `NewFontSource`, never changed; one lookup for each `AppendOutline`; almost always empty | `map[font.GID]struct{}`, nil when empty (a lookup in a nil map costs nothing) | a `[]bool` of nGlyphs (65 KB a font for a set that is empty in every real font); the cost of every glyph kept (read once, so not kept); costs of one level only (an upper bound needs all 21); lazy on the first outline (a lock and a branch for each call, to save about 0.2 ms at load) | a font that loads in a time that matters (`BenchmarkNewFontSource`: about 0.4 ms against 0.2 ms before, Go Regular), or a table over 65535 glyphs |

## backend/ebiten: the Ebitengine renderer (own module)

`backend/ebiten` is the module `github.com/gascoigne-ai/uitoolkit/backend/ebiten`; its package is named
`ebitenrender` (a package named `ebiten` would clash with `hajimehoshi/ebiten/v2` in every caller). It
implements `render` over Ebitengine (`vector`, `text/v2`). Of the toolkit it imports only `render` and `window`
(`TestModuleImportsFollowThePerDirectoryTable`, a table per directory, tests included). The public package keeps every exported
type; the machinery sits in `internal/draw` (shape, path and image drawing, the corner-mask cache) and `internal/loop`
(the frame meter, the key tables), which import only `render` and Ebitengine. `ReadInput` reports
the tick as a `render.InputState` and drops a key with no render name; what it means is `core`'s.

- **Masks.** Rounded fills and outlines are quarters of cached anti-aliased corner masks, in one
  `DrawTriangles`. The cache lives in `internal/draw`; a `Device` owns it (64 entries, dropped whole when full). It is keyed in
  device pixels, so a change of scale or theme leaves it valid and drops nothing.
- **Faces.** A `FontSource` keeps the `text/v2` face of each size (16, then dropped whole), so
  measuring and drawing text allocate no face a call (`alloc_test.go`).
- **Shapes.** A rounded shape with a radius below one device pixel is square. A square box whose
  edges are between pixels is anti-aliased. A rounded one is not along its straight edges: a pixel
  is in it when its centre is; only its corner masks are anti-aliased.
- **Foreign images.** A bare `*ebiten.Image` satisfies `render.Image` by its `Bounds`, so it compiles
  where an image is wanted, but `DrawImage` and `DrawMask` panic with `render: image from another
  renderer`; `Device.NewImage` makes the image.
- **Graphics.** `ReadGraphics` fills a `render.Graphics` (renderer "Ebitengine", its module
  version from the build info, graphics library, GPU memory, FPS, monitor, window) and works only
  while the run loop runs. An app passes it as `systeminfo.Info{Graphics: ebitenrender.ReadGraphics}`.
- **Run-loop `TestMain`.** Ebitengine reads pixels only inside its run loop, so `main_test.go` runs
  the whole test binary inside the first `Update` (no `t.Parallel`), after it points `HOME` and the
  `XDG_*` dirs at a temp dir.
- **Pixel tests.** A byte comparison draws both sides from one source onto one destination: rounding follows atlas places.
- **Window.** `NewWindow(config window.Config, opts ...Option) *Window` is the `window.Runner`
  (`var _ window.Runner`); it calls nothing of Ebitengine and returns no error. `Option` is this
  renderer's own option type with no member yet and no Ebitengine type. `Run` first calls
  `Config.Check("the Ebitengine renderer on "+goos, featuresByOS[goos]...)`, then hands the
  `windowSettings` of `settingsOf(config)` to the `engine` port (production `ebitenGlobals`:
  `SetWindowTitle`, `SetWindowSize`, `SetWindowSizeLimits(minW, minH, -1, -1)` where an unset
  minimum is -1, `SetWindowResizingMode` always set to Enabled or Disabled, `SetFullscreen`,
  `SetWindowIcon` only for a non-empty icon, `SetScreenClearedEveryFrame(false)`) and runs the game
  with `ebiten.RunGame`. Tests use a fake engine that records the settings and plays `Update` to
  its end, so no option test needs a window. `Icon` is strict on darwin (Ebitengine has no window
  icon there): `Run` returns `*window.UnsupportedError`. `Check` cannot see a desktop that ignores
  the icon (GNOME): the window opens without it. `Close` inside `Run` makes the next `Update`
  return `ebiten.Termination`, which `RunGame` turns into nil, after the host's own `Update`; a
  host error comes out of `Run`. Phases `new`, `running`, `closing`, `ran`, `closed`: `Run` works
  once and only from `new` (a failed `Check` leaves it `new`); `Close` goes `new` to `closed`,
  `running` to `closing` and is a no-op elsewhere.

| collection | access | chosen | rejected | revisit when |
|---|---|---|---|---|
| `featuresByOS` | read once in `Run`, by `runtime.GOOS` | map of GOOS to features; a missing GOOS has none | a switch: not a table | a feature that differs by more than the OS |

- **Skip-clear.** `Window.Run` turns off the clearing of the screen before each frame, so a frame the host
  does not draw (`Host.Draw` false) keeps the previous one. A program with its own `ebiten.Game`
  uses `Device.NewCanvas` and handles this itself.
- **Conformance.** `TestMeasureAndMetricsMatchEbitenText` (`textconformance_test.go`, it needs the run loop, so xvfb) compares `internal/text` with `text.Measure` within
  0.01 px over a corpus, three Go fonts and `backend/ebiten/testdata/LiberationSans-Regular.ttf`. The Go fonts have
  no kerning, so the cut cases only show on Liberation Sans (SIL OFL 1.1, licence in
  `backend/ebiten/testdata/LiberationSans-LICENSE.txt`); a guard fails the test if either side stops kerning "AV".
  `TestGlyphsMatchEbitenText` holds `AppendGlyphs` to `text.AppendLazyGlyphs` over the same fonts
  and corpus: the same glyph IDs in order, `Mask` equal to each `ImageBounds` and the same cut
  origin, at sizes that use 8, 4, 2 and 1 subpixel places. It compares no coverage bytes.
- **API audit.** `TestExportedAPINamesNoForeignType` (`apiaudit_test.go`) holds the exported API to
  the toolkit's types: no Ebitengine, purego or internal type, no `uintptr`, except the three
  [exceptions](#exceptions-to-the-toolkit-api-rules) `Device.NewCanvas`, `KeyFromEbiten` and
  `KeyToEbiten`, which are what the module is a bridge for.
- **Key tables.** `KeyFromEbiten` and `KeyToEbiten` read tables built once at start by matching the
  `String()` names of `ebiten.Key` and `render.Key`, because users store shortcuts by name.
  `TestKeyNamesRoundTripEveryEbitenKey` fails when either side gains a name the other lacks.

## backend/wgpu: wgpu-native without cgo (own module)

`backend/wgpu` is the module `github.com/gascoigne-ai/uitoolkit/backend/wgpu` (package
`wgpurender`) and builds with `CGO_ENABLED=0`. It draws solid and gradient rects, rounded fills,
rect and rounded outlines, lines, filled and stroked paths, images, masks, text, offscreens and
clips on offscreens and on the UI of a program that embeds it. Its package `wgpuwindow` (directory `window`) opens a window
of its own on X11 and macOS ([the window](#the-window-package-wgpuwindow)). What each directory may import beside the standard library is a table,
`TestModuleImportsFollowThePerDirectoryTable`:

| directory | may import |
|---|---|
| the root package (the public API: `Device` forwards to `internal/draw`) | `internal/install`, `internal/draw`, `internal/webgpu`, `render`, `internal/text` (its tests also `internal/rendertest`) |
| `internal/draw` (the machinery: plan, frame, atlas, pipelines, paths, `gpu` port) | `internal/install`, `internal/webgpu`, `internal/pathmask`, `internal/glyphmask`, `render`, `internal/text`, `golang.org/x/image/math/fixed` (its tests also `internal/rendertest`, `internal/webgputest`, Go Mono) |
| `internal/glyphmask` | `internal/text`, `golang.org/x/image/math/fixed`, `golang.org/x/image/vector` (its tests also Go Mono and Go Regular) |
| `internal/install` | the standard library only (the pin file is embedded) |
| `internal/install/cmd/fetch` | the standard library and `internal/install` |
| `internal/pathmask` | `render`, `golang.org/x/image/vector` |
| `internal/webgpu` | purego (its tests also `purego/objc`) |
| `internal/webgputest` | `internal/webgpu` |
| `window` (the public API: `Window` forwards to `window/internal/host`) | `render`, the toolkit's `window`, the root package, `internal/webgpu`, `window/internal/host` |
| `window/internal/host` (the loop, surface, input and platform code) | `render`, the toolkit's `window`, the root package, `internal/install`, `internal/webgpu`, `window/internal/x11`, `window/internal/cocoa` (its tests also `internal/webgputest`, `window/internal/x11test`, `window/internal/cocoatest`) |
| `window/internal/x11` | purego (its tests also `window/internal/x11test`) |
| `window/internal/x11test` | purego |
| `window/internal/cocoa` | purego, `purego/objc` (its tests also `window/internal/cocoatest`) |
| `window/internal/cocoatest` | purego, `purego/objc` |

`golang.org/x/image/vector` uses `golang.org/x/sys/cpu` on amd64, so `go.mod` requires that
indirectly. Until the toolkit has a tag, `go.mod` replaces its zero pseudo-version with `../..`.

### The renderer

- **Frame.** A canvas records instances in a command list on the CPU. A submit encodes the offscreen
  passes (and the copies among them) in record order and then at most one main pass (on the view a frame ends on), whatever
  order the calls came in. Consecutive calls on one offscreen share a pass; another offscreen or
  `Clear` starts one. A pass is a list of runs: consecutive instances with one program (geometry or
  picture) and one texture, so paint order is kept. `ReadPixels` submits the offscreen passes alone
  and leaves the main pass pending. The main target of an embedded frame is the UI layer (below).
  The unexported `beginFrame` and `endFrame`, a frame straight on a view that the renderer submits,
  are used by tests alone.
- **Buffer.** One instance buffer, written once an encode (a submit, or `End`). From `Begin` until
  the next `Begin` each write is appended, and so it is in a frame of `beginFrame`; otherwise it
  starts at zero. When it is too small a new one of the next power of two takes its place. It never
  shrinks.
- **Release.** What `Release` of an offscreen lets go, a replaced buffer and an old layer are
  released after a submit made with nothing pending (no frame open, no frame in an encoder of the
  host's), after the one that ends a frame of `beginFrame`, by the next `Begin`, or by the device's
  `Release`: neither a recorded pass nor an unsubmitted encoder names a view that is gone. Using a
  released offscreen, or the canvas of an ended frame, panics, as does every use of a released
  `Device` but `NewFontSource`.
- **Errors.** The adapter makes every call on the device under error scopes, since a host's device
  has the host's handlers, and wgpu-native's default ones end the process. The scopes are Validation
  and OutOfMemory: the pinned release ends the process when an Internal one is pushed, so an
  internal error goes to the handler. They, and the log of a device the package made itself, are
  read before every `Submit`, since wgpu-native aborts on commands that failed to encode. A texture
  write returns no error; the next call that does returns it. `ReadPixels` panics with them; ending a
  frame returns them.
- **Targets.** No target is sRGB (`Format` has no sRGB member and `beginFrame` refuses the format; offscreens and the
  layer are `RGBA8Unorm`), because
  the reference blends in gamma space. Pipelines are keyed by program, color format, sample count
  and depth format (a texture target of the other host format adds a key). Each instance is a quad; blending is premultiplied source-over.
- **Clipping.** There is no scissor: each quad is a rectangle of whole pixels cut to the canvas's
  clip on the CPU, so a `Sub` never ends a batch.
- **Textures.** `NewImage` copies its source into a premultiplied RGBA8 texture of its own, at most
  8192 a side. `render.Image` has no `Release`, so a cleanup of the garbage collector hands the
  texture to the next submit; a recorded run keeps its picture alive. An image of another renderer
  or `Device` panics, as does an offscreen drawn on itself.
- **Snapshots.** The main pass runs after every offscreen pass. An offscreen the open frame's main
  target has sampled is therefore copied aside before it is drawn into or cleared again, and the
  recorded main runs sample the copy. One is made for each such write after a sample, and released
  after the frame. Splitting the main pass was rejected (it is the one pass of the main target, in an
  embedded frame the layer's), and so was a panic (the program is valid).
- **Device loss.** One `Device` draws on one GPU device. When a call reports its loss, the path cache
  and the glyph atlas, with their bind groups, the UI layer and the pipelines are dropped, draws
  record nothing, and every later submit, `Begin`, `End` and `endFrame` fails with `errDeviceLost`.
  The loss of a host's device is reported to the host's handler: the host calls `Release` and makes
  another `Device`. The pinned release was never seen to report a loss, so only the fake port tries
  this.
- **Boundary.** `gpu` (`internal/draw/gpu.go`) is the port to wgpu-native; `internal/draw/gpu_webgpu.go` is its adapter. The
  tests have two more implementations: a recording fake for the frame, and `model_test.go`, which
  shades the instances in Go (it has no encoder of a host).

| collection | access | chosen | rejected | revisit when |
|---|---|---|---|---|
| `wgpuFormats` | index by `Format`, once in `NewDevice` and once for each `Begin` onto a texture | array indexed by the constants, with a range check | a switch; a map (neither fails to compile for a missing constant, and the map costs a lookup a frame) | a third format |
| offscreen passes | appended in record order, scanned once a submit | slice | map by target: loses the order | over about 100 passes a frame |
| instances | appended per call, uploaded whole | a slice of offscreen ones and one of main ones | a slice per pass; one mixed list (the main range would not be contiguous) | over 1M instances, or an upload over 1 ms |
| runs of a pass | appended in record order | slice | sorting by texture: changes the paint order | over about 500 bind switches a frame (then path masks in the glyph atlas) |
| pipelines | looked up per run; a few keys (a texture target of the other host format adds one) | map, no eviction | slice scan | a host that keeps changing formats |
| bind groups | one for each texture | a field of what owns the texture | a map by view | never |
| glyph slots | looked up per glyph of each `DrawText` (thousands a frame), added on a miss, deleted by page | map by font, size, glyph and place in the mask | an order of use over single glyphs: a shelf packer cannot use one free hole again without a skyline or guillotine packer | a steady state evicts a page more than once a minute (then plots of 256 texels in a page) |
| atlas pages | searched on a miss; at most 4 kept, and one epoch's overflow | slice, whole pages evicted by the epoch of their last use | growing one texture by copying (a copy in mid-frame); emptying the whole atlas when full (a frame that needs more would do it over and over) | a steady state makes any overflow page |
| shelves of a page | searched on a miss, appended | slice, first fit among those of the glyph's height rounded up to 4 | a skyline packer: more code, no waste measured | a page under 60% used when it is evicted |
| shaped lines | looked up per `DrawText`, added on a miss | map by font, size and text, dropped whole at 1024 lines or 64 Ki glyphs; a text over 4 KiB is not kept | shaping each call (each label twice a frame; the reference keeps its own); an order of use: no thrash measured | dropped more than once a second in a steady state |
| path masks | looked up per path call, added on a miss | map by the bytes of what a mask is made of, dropped whole at 256 entries or 8 Mi texels | LRU: more code, and no thrash measured | a steady state drops it more than once a minute, or hits fall under 90% |
| snapshots | made at a write after a main sample, gone with the frame | copy entries among the offscreen passes, and deferred releases | splitting the main pass; a panic | over about 8 a frame |
| collected images | appended by cleanups, taken by each submit | slice under a mutex | releasing in the cleanup: another goroutine, and a recorded pass may name it | it grows past a frame's worth |
| deferred releases | appended, old layers included; drained by the next `Begin`, by `Release`, or after a submit with nothing pending | slice | releasing at `End` or `Resize` (the host has not submitted) | it grows past a frame's releases |
| adopted devices (`webgpu.Library.devices`) | one insert for a host's device, a lookup for each wait and scope | the map of the requested ones; a record with no instance and no log | a second map | more than one kind of record |
| error scopes | pushed and popped around each call | a fixed list, Validation and OutOfMemory | Validation alone (misses out of memory); Internal (the pinned release aborts) | a release that takes Internal |

The UI layer is one field of the `Device`, not a collection.

### Embedding

`embed.go` is the exported API (its machinery is `internal/draw/embed.go`), for a program that draws with wgpu-native itself.
`NewDevice(device, queue, format, LibraryPath(path))` takes the host's handles (`NativeDevice`, `NativeQueue`, made with `NewNative`) and a `Format`, `Resize(width,
height)` the size of its UI, 1 to 8192 a side, and each frame `Begin(encoder, onto)` returns the
canvas of the UI and `End(drew)` encodes the frame into the host's encoder. The host finishes,
submits and presents; the renderer submits what offscreens need and, in `End`, the trial of the view
(below). Each frame:

1. After a change of size: `w, h := program.Layout(viewW, viewH, scale)`, then `Resize(w, h)`.
2. The host draws its own passes on the view.
3. `canvas, err := Begin(NewNative[NativeEncoder](uintptr(encoder)), ViewTarget{View: NewNative[NativeView](uintptr(view))})`,
   or the same with a `TextureTarget{View: ..., Format: format}`.
4. `drew := program.Draw(canvas)`.
5. `End(drew)`, then finish, submit, present.

- **Library.** The handles mean something only to the copy of wgpu-native that made them, so
  `NewDevice` loads none: it opens the one already loaded (`RTLD_NOLOAD`), by the path of
  `LibraryPath`, else by the platform's name, which need not find a library the host loaded by a
  path. It refuses a library without `wgpuGetVersion` and `wgpuDevicePoll` (Dawn is not supported)
  and any release but the pinned one, whose structs the bindings mirror. A statically linked
  wgpu-native is not supported. The handles are opaque structs (`handle.go`) that only `NewNative`
  makes, from the raw pointer, which is the one unsafe boundary of the API and an exception to the API
  rules; zero is none and is refused, and that is all that is checked: a wrong one crashes in C. The
  renderer converts a handle to the binding's type only in `NewDevice` (`checkHost`) and `Begin`
  (`hostFrameOf`), and there is no way back to the integer.
- **Ownership.** The `Device` references the host's device and queue until `Release`. The encoder and
  the target's view are borrowed from `Begin` to `End`, and only `End` encodes into the encoder,
  passes of its own that it begins, ends and releases. A `TextureTarget`'s texture is the host's, who
  samples it after submitting. Everything else is the renderer's.
- **Targets.** `Target` is sealed: `ViewTarget{View, Viewport}` or `TextureTarget{View, Format}`. A
  view keeps what it holds and the UI lies in `Viewport`, in pixels of the view (the zero rectangle
  is all of it); the canvas origin is `Viewport.Min`, so the pointer the UI is given is the host's
  minus `Viewport.Min` (`examples/wgpu-embed` `uiInput`), and that is all the host translates. `Begin`
  refuses a non-zero `Viewport` that is empty, negative, past 8192 or not of the size of the last
  `Resize` (the UI is laid out for that size; a UI shown scaled is the host's to ask for with another
  `Resize`). One that reaches past the view is no error and is cut at its edge. A `TextureTarget` is
  replaced whole: `End` clears it to transparent and composites the layer over that, a blank one
  included, so a texture of a frame that has not drawn is transparent (a view of that frame is left
  alone). Its format is `FormatRGBA8Unorm` or `FormatBGRA8Unorm` (`Format.textureFormat`, shared with `NewDevice`), its
  size that of `Resize`, and it has the usage render attachment. No viewport: a host that wants a part
  of a texture uses a view target on it. Drawing into the host's open render pass is out of scope.
- **Formats.** `Format` is the toolkit's own enum, `FormatRGBA8Unorm` and `FormatBGRA8Unorm`, those of
  the host's views; its zero value is none and is refused, as is a number past the last. It reaches
  wgpu-native only through `wgpuFormats` (`Format.textureFormat`): no cast from a `Format` to a
  `webgpu.TextureFormat` exists, for the constants are 1 and 2, not the headers' numbers
  (`TestEachFormatReachesWgpuAsItsOwnValue`). The advice for a host with an sRGB texture, to make a
  view that is not (`viewFormats`), is in the doc comment of `Format`; the renderer does not tell an sRGB
  number from another one. The format matters to the composite pipeline alone.
- **The UI layer.** An `RGBA8Unorm` texture of the size of `Resize`, 4 bytes a pixel, kept from frame
  to frame (`layerNone`, `layerBlank`, `layerDrawn`). `End(true)` encodes the offscreen passes, the
  layer's pass, which clears it first, and the composite: a pass that keeps what the view holds and
  draws the layer over it, texel for texel, premultiplied source-over. `End(false)` drops what was
  drawn on the canvas and composites the layer as it is; a blank layer is not composited on a view,
  and on a texture it is, as a clear. The viewport is no `SetViewport`: the composite's quad covers
  the whole view and its instance's box is the layer's, moved by `Viewport.Min`, and the shader
  draws the fragments of the box, which it reads in pixels of the view. So what
  `render.Host`'s `Draw` returns goes to `End`: a false one leaves the last UI over whatever the host
  drew this frame. A true one repaints all of the UI; partial repaints, which the Ebitengine
  renderer's window allows, are not supported. `Resize` only records the size: `Begin` makes a new,
  blank layer when it differs. Over an opaque UI the composite is a copy
  (`TestEmbeddedSuite` holds the host's texture to the layer byte for byte, and both formats to the
  limits of the offscreen suite); only translucent UI rounds a second time.
- **Phases** (`framePhase`): idle, open (between `Begin` and `End`), encoded (after `End`),
  released. `Resize` is valid in all but released and never changes the phase. `Begin` fails while
  open, before the first `Resize` and on a lost device. `End` fails unless a frame of `Begin` is
  open. `TestFrameTransitions` is the table.
- **Epochs.** Writes to the queue land before its next submit, and the renderer does not know when
  the host submits. So after `End` nothing that the encoder reads is written over or released until
  the next `Begin`, by when the host has submitted or released it (one frame in flight): the atlas
  epoch runs from one `Begin` to the next, and the cursor of the instance buffer only advances.
  Offscreen drawing and `ReadPixels` stay allowed in between, with submits of the renderer's own; a
  `ReadPixels` before the host's submit does not see what the frame drew on that offscreen. What was
  drawn since `End` and not read is still recorded at the next `Begin`, which submits it before it
  ends the epoch and releases what is deferred.
- **The trial.** wgpu-native keeps what is wrong with a view (another format, more than one sample,
  no render attachment usage) in the encoder until it is finished, which only the host does to its
  own, and a host without an error scope is then ended by its handler. So on every frame that
  composites, before it touches the host's encoder, `End` records in an encoder of the renderer's
  own a pass on the same view that loads and stores it, sets the composite's pipeline and draws
  nothing, and finishes it under error scopes (`gpu.tryOut`). A frame with no composite is not tried
  out. A view of another size than `Resize` was given is not an error to wgpu-native.
- **The extra submit.** A trial that passes is submitted (`gpu.submitTrial`), one submit a
  composited frame ahead of the host's. It cannot be dropped: the pinned wgpu-native does not take
  back a command buffer that is finished and released unsubmitted. On Metal the device is lost at
  the 2047th (`TestEndGoesOnAfterThousandsOfCompositedFrames`); on lavapipe each keeps about
  100 KiB. An encoder released unfinished is taken back. A refused trial is released unsubmitted and
  the release keeps about 1 KiB for each, which was accepted: a host does not try a refused view
  again every frame.
  - It changes no pixel (`TestTheTrialLeavesTheViewAsItWas`: with no draw, load and store).
  - Queue writes waiting at that moment (the frame's glyph, path and picture texels, and the host's
    own writes) now land with it, not with the host's submit. A write lands before the commands of
    whichever submit comes next, so they still land before everything the host submits afterwards.
  - The epoch rule holds. The trial reads no instance, layer, atlas page, mask or offscreen and
    writes no texture but the view, with what it held. It is no end of an epoch: the cursor and the
    deferred releases stay. The writes it carries were made so as not to overwrite what pending work
    reads, the frame before's encoder is submitted or released by `Begin`, and this frame's passes,
    which read them, enter the host's encoder after the trial. The instances of `End` are written
    after it, and land with the host's submit or an earlier one of the renderer's, as before.
- **`End` errors.** The frame is over (phase encoded), none of its work is encoded or submitted for
  the GPU to run, the layer holds what it did, the record is dropped (so what was drawn on
  offscreens and not yet submitted is lost) and nothing is released before the next `Begin`. The
  error says which of two things the host's encoder is. "The encoder was not touched" (a refused
  view, and whatever else fails before the encoding: a pipeline, the instance buffer, the trial's
  submit, a loss): it is as the host left it, and the host may finish and submit its own commands.
  "Release the encoder unsubmitted" (wgpu-native refused the encoding, as into an encoder with a
  pass open): a submit of it would end the process. Releasing it, unfinished, is right after either.
  The two differ in the text alone; there is no exported error to test for.

### Images and masks

`shaders/pictures.wgsl` has no sampler: it loads texels and blends them itself, so Metal, lavapipe
and the Go model sample alike (the GPU stays within 1 of the model where one call covers a pixel).
A call covers the pixels whose
centres its box holds. `FilterNearest` takes the texel under the centre, in the box as it lies; an
edge exactly on a centre is taken as just past it, on both axes, so that the left or top centre is
out, the right or bottom one in, and a pixel takes the texel before a boundary it lies on. That
matches the goldens; a probe suggests that at scales such as 1.3 the reference picks other texels at
some positions, which was not looked into.
`DrawMask` is the color times the mask's alpha, sampled the same way. A `DrawImage` whose scale is
not a positive finite number draws nothing (the reference mirrors at a negative one; the toolkit
passes none).

`FilterLinear` is bilinear, transparent beyond the picture, so edges fade; but over a box whose
edges are each moved to 0, 5, 11 or 16 sixteenths of their pixel (`linearEdge`; the steps change at
3, 8 and 13 sixteenths), the texels spread evenly over it. That is how the reference draws, measured
under Xvfb and Mesa at every 64th of a pixel: at scales 1 to 3.125 no probed pixel is more than 2
from it, at scale 5 12 of 512 draws have one; why was not looked into. It is copied so that a change
of renderer changes no picture: with true positions `draw-image` has 298 pixels beyond the floor,
worst 39. Both rules are the reference's on its goldens' platform only.

### Paths

- **Mask.** `internal/pathmask` makes the coverage of a fill or stroke, one byte a pixel, over the
  pixels the outline touches inside the clip. The renderer uploads it to an R8 texture and the shader
  multiplies the color by it, so a translucent stroke is blended once. The path is first moved by the
  whole pixel at the top left of its bounds.
- **Outline.** Cubics are halved until their control points lie within 1/16 px of the chord (the
  segment, not its line), at most 16 times. The stroker is our own: one polygon out and back for an
  open contour with its caps, two rings for a closed one. The inner side of a corner goes through the
  vertex, so every piece winds one way: no seams and no holes. A miter is compared with
  `MiterLimit` in float32. A turn right back is flat for miter and bevel and a half circle for round.
  Arcs are within 1/16 px. A contour of one point draws nothing.
- **Rasteriser.** `golang.org/x/image/vector`, which closes no contour by itself and fills
  `min(|signed area|, 1)`: non-zero inside, but an edge pixel where two pieces overlap (inner
  corners, segments shorter than the width, a path that crosses or turns back on itself) is covered
  too much. Two things are worked around:
  - It is always given a side past 512 px, the longer of the window's. Up to there it takes a fixed
    point whose error in x adds up row by row: 11/255 over 24 rows, 44 over 96, 212 over 500
    (`TestLongSlopedEdgesStayWhereTheyAre`). The buffer so has 513 times the shorter side.
  - It gets lines only, each cut to the window. It walks every row and column an edge spans, in or
    out of its bounds, and `CubeTo` has no bound on its chords, so far coordinates would hang it.
- **Untrusted paths.** More than 2^18 segments, or flattened and outline points, draw nothing; a
  contour that is not finite is dropped. `FuzzStrokeAndMask` holds this.
- **Cache.** The key is the moved segments, the stroke and the window (the bounds of the control
  points grown by the stroke's reach, cut to the clip), not the color. So a path drawn again, in
  another color or moved by whole pixels (when its float32 coordinates move exactly) is a hit, which
  allocates nothing. A mask over 2048 a side or 1 Mi texels, or with a key over 64 KiB, is made for
  one call.
- **Not done.** One texture a mask (the glyph atlas holds glyphs alone), and the overlap excess
  above.

### Text

`DrawText` draws what the reference draws, so that `draw-text` differs by rounding alone.

- **Layout.** `internal/text` gives the glyphs (its section above): each has a mask rectangle from the
  top left of the text and the place of its outline in it, the subpixel bin included. The shaped
  lines are kept. Tabs are drawn as the font has them; `core` expands them before it draws.
- **Mask.** `internal/glyphmask` fills the outline in float32 with `golang.org/x/image/vector` in a
  rasteriser of the mask's own size: under 513 px that is its fixed point, whose drift is in the
  goldens, so the padding `internal/pathmask` uses is not used here. It fills an RGBA picture and
  takes the alpha, closes once at the end, and passes quadratic curves as they are. No gamma or stem
  boost is applied: `core.Ctx.Text` draws two passes.
- **Fit.** The box comes from the font's extents, which need not hold the outline. A mask is made
  only when every point, control points included, lies in the box or at most 1/32 px outside it (a
  box is cut to 1/64 px toward zero); every glyph of Liberation Sans, Go Regular and Go Mono does
  at the sizes tried. This also bounds the work on a hostile outline (`FuzzGlyphMask`).
- **Atlas.** Pages are 1024 by 1024 R8, at most 4 kept (4 MiB). An instance of `shapeGlyph` samples
  its slot a texel a pixel, cut to the slot, so slots need no padding. It is placed as `DrawMask`
  places a mask. A glyph is keyed by font, size, glyph number and place in the mask; color and
  position are not part of it, and the size is in device pixels, so there is no scale. A glyph
  with a box and no outline is remembered (these and the path glyphs are bounded at 4096).
- **Epochs.** A texture write lands before the next submit, so a page drawn with since the last
  submit that left nothing pending is never emptied or released. A miss takes room on a page that
  has it, then a new kept page, then the kept page idle the longest, emptied, and else an overflow
  page, released when the epoch ends. An epoch may have 16 MiB of overflow; a glyph past that is not
  drawn, and logged at debug. An epoch that needed overflow also empties the kept page emptied the
  longest ago: when each frame draws a glyph of every page, none is ever idle, and without this a
  glyph with no room would be made again, with a page for it, in every frame.
- **Culling.** A glyph whose mask box misses the clip is neither looked up nor rasterised.
- **Paths.** A glyph whose mask would be over 512 px a side, or whose outline does not fit its box,
  is filled as a path (quadratic curves raised to the same cubics) and cut to the clip, not to the
  box. It is covered by area and placed to 1/64 px, unlike the reference; no golden covers it. The
  second case is for fonts with bitmap strikes, whose box need not be the one the reference takes;
  no test font has them, so a made box tests it. Such a glyph is not drawn when its box misses the
  clip, even if its outline would reach in.
- **Outline only.** A color, bitmap or SVG glyph is drawn as its plain outline in the color of the
  call, which may be nothing; the reference draws it in color. There is no fallback font. Task 014z
  is the backlog entry.
- **Across machines.** `glyphmask` has no fused multiply and add on arm64, but `x/image/vector` has
  some where it flattens curves: of 10998 masks of the three fonts at 10 sizes from 12 to 480 px,
  119 differ between arm64 and amd64, no texel by more than 3. The model on arm64 draws `draw-text`
  within 1 of its golden.

### Coverage: the reference's sampling, and a distance for rounded shapes

The goldens hold what Ebitengine samples, not ideal coverage, so for square shapes and lines
`shaders/geometry.wgsl` tests at Ebitengine's sample points with its 8-bit steps. Rounded fills and
outlines are instead a signed distance field in the shader. `model_test.go` says both in Go.

| call | coverage |
|---|---|
| `FillRect` and `FillRectGradient` on whole pixels, `StrokeRect` also with a whole width | the pixel centre |
| other `FillRect` and `StrokeRect`, every `StrokeLine` | D3D11's eight samples; color times covered eighths |
| other `FillRectGradient` | four samples a quarter pixel off the centre, each color stored in 8 bits, then averaged |
| `FillRoundRect`, `StrokeRoundRect` | half a pixel less the distance of the pixel centre from the outline, from 0 to 1; times the color at the centre's height, with no 8-bit step before the blend |

- **Lines** reach the shader as the four corners of Ebitengine's stroke, computed in float32 and
  snapped to 1/256 pixel, and are tested edge by edge with integers, top and left edges inside.
- **Rounded shapes** keep the reference's branches: a radius below 1 or not a number, no corner, or a
  box too small to round is a square call. Else the radius is rounded to whole pixels, at least 1 and
  at most half the shorter side cut to whole pixels. A pixel takes the radius of the corner of its
  quarter of the box, zero for a square corner. An outline is the coverage of the box less that of
  the box inset by the width, whose radius is the outer one less the width, at least zero; with no
  inside left it is the fill. The coverages are subtracted: taking the larger of the two distances
  (outer, and inner negated) is the same from a width of 1 and covers too much below it. An inside
  thinner than a pixel is itself covered too much.
- **Cost.** One instance of 64 bytes a call, rounded or not, and no state on the CPU: nothing is
  built or cached per radius, and the radius has no limit but the box. The fragment shader runs for
  every pixel of the box grown by one, the empty inside of an outline included.
- **Differences from the reference**, all deliberate, in rounded shapes only:
  - Corners are covered by distance; the reference samples a flattened outline into a mask of whole
    radius, laid on whole pixels.
  - A straight edge between pixels is anti-aliased; the reference decides it by the pixel centre.
  - An outline has one width all round, cut only to half the shorter side. The reference cuts it to
    the radius, and in the corners to whole pixels, which leaves them empty below a width of 1.
- **Tolerance** (`suite_test.go`, whose doc comment has the numbers by scene and platform), always
  with a noise floor of 2 for how blends round. The square scenes (`fill-rect`,
  `fill-rect-gradient`, `stroke-rect`, `stroke-line`, `sub-shapes`) have no pixel beyond it. Each
  rounded scene allows the most measured for it on Metal and lavapipe, with no margin, as the user
  approved:

  | scene | pixels beyond the floor | worst step |
  |---|---|---|
  | `fill-round-rect` | 499 | 85 |
  | `stroke-round-rect` | 1054 | 200 |
  | `sub-round-shapes` | 104 | 23 |

  All of them lie on rounded corners or straight edges between pixels. That is loose, so
  `round_test.go` holds rounded shapes to an analytic model pixel by pixel and by area.

  `draw-image`, `draw-mask` and `draw-text` have no pixel beyond the floor either. The other scenes of pictures
  and paths are held to the most measured on either platform, with no margin (approved by the user).
  Their pixels beyond the floor are anti-aliased edges of paths, but for 7 and 9 pixels (Metal,
  lavapipe; worst 10) of `offscreen`, on shape edges inside its linear draw at half size, which the
  renderer does not sample as the reference does:

  | scene | pixels beyond the floor | worst step |
  |---|---|---|
  | `fill-path` | 458 | 36 |
  | `stroke-path-caps` | 752 | 34 |
  | `stroke-path-joins` | 744 | 28 |
  | `offscreen` | 120 | 32 |
  | `sub-pictures` | 266 | 33 |

  `TestPicturesDifferOnlyOnTheEdgesOfPaths` holds every other pixel to the floor, the insides of
  paths included. The coverage of paths is carried by the analytic tests of `internal/pathmask`.
  `go test -v -run SuiteDifferences` logs each scene; with `-artifacts` it keeps the pictures and
  their differences.

### The bindings: `internal/webgpu`

Code that calls the library builds on darwin and linux, amd64 and arm64; elsewhere `Load` returns
`errors.ErrUnsupported`.

- **Pin.** `internal/install/wgpu-native.pin` names the release, the webgpu-headers commit and
  the sha256 of each archive; `internal/install` embeds it (`go:embed`, parsed by `ParsePin`), and the
  Makefile, the fetch command and the tests read the same file. `make wgpu-native`
  (`go run ./internal/install/cmd/fetch`, standard library only, with the download, hash and
  entry checks of the run-time install) downloads the host's archive, refuses another hash and unpacks the headers
  and the shared library into `.cache/wgpu-native/<version>/<os>-<arch>/`. Nothing is vendored.
- **Install at run time (`internal/install`).** The window (and `wgpurender.ResolveLibrary`, for a
  host that loads the library itself) asks `install.Resolve` which library to load, in this order:
  the path given (`LibraryPath`); `UITOOLKIT_WGPU_LIB`; the pinned release already installed; with
  downloads off (`NoDownload()` or `UITOOLKIT_WGPU_NO_DOWNLOAD=1`) the platform's search path, by
  name; else the pinned release, downloaded now. The install is
  `<data>/uitoolkit/wgpu-native/<version>/<os>-<arch>/lib/<library>`, where `<data>` is an absolute
  `$XDG_DATA_HOME`, else `~/.local/share` (Linux), and `~/Library/Application Support` (macOS); code
  never deletes an old version. The access pattern is a lookup by (version, os, arch), so a directory
  tree is enough; revisit it if more than one library per platform is ever installed. The archive
  comes from the GitHub release, is streamed through sha256 into a temporary file, is refused unless
  it equals the pin (nothing is installed then), and only the entry `lib/<library>` is taken out of
  it, by exact name and never as a path, through a size cap, into a temporary file renamed into
  place. Archive and library are capped at 256 MiB. Progress is whole lines on standard output. A
  platform with no pinned release (darwin-amd64, windows) is an `errors.ErrUnsupported`, with no
  request; a failed download is an error, never a silent fallback. macOS may quarantine or refuse an
  unsigned library the program did not ship; that is not checked here. Tests set
  `UITOOLKIT_WGPU_NO_DOWNLOAD=1` in every sandbox and serve the archive from `httptest`.
- **Layout.** `mirrors.go` repeats the C structs by hand. `testdata/layout.c` prints their sizes,
  alignments, offsets and the copied constants from the pinned headers; `make wgpu-layout` writes
  `testdata/layout.txt`, one table for all 64-bit targets, and CI fails when it changes.
  `layout_test.go` compares it with the Go types in both directions. A new struct or constant is a
  line in `layout.c`, a Go declaration and a row in the test. To move the pin: edit the pin file,
  `make wgpu-native wgpu-layout`, then the tests.
- **Handles** are `uintptr` newtypes, C addresses never dereferenced, zero meaning none. They are valid
  only in the loaded copy of wgpu-native that made them, whichever `Library` of it is asked, and are
  released by the `Release<Kind>` methods; releasing twice is the caller's bug. A library is never
  unloaded.
- **No Go pointer is kept by C** after a call returns. A descriptor is a Go struct with real pointer
  fields, used for one call; a `callFrame` pins it and everything it points to. Userdata carries an
  ID, never a pointer. Memory C hands out (string views, mapped ranges) is typed `unsafe.Pointer`
  where it crosses purego and copied into Go inside the call or callback, strings up to 64 KiB. No
  `uintptr` becomes an `unsafe.Pointer`.
- **Callbacks.** purego has 2000 callback slots and frees none, so each kind of callback has one
  trampoline per process; no function signature has a Go `func` parameter. A `registry` per kind
  matches a callback with its call by an ID that never repeats. The error and lost callbacks of a
  device fire any number of times and go to a bounded log per device (`DeviceErrors`). Each
  trampoline recovers a panic and makes it an error. That state is global because the trampolines are.
- **A host's library and device.** `LoadLoaded` is `Load` for a library the process already has
  (`RTLD_NOLOAD`, which purego does not name: 0x10 on darwin, 0x4 on Linux); it checks that the
  library is wgpu-native and that `wgpuGetVersion` is `PinnedVersion` (a test holds that to the pin
  file). `Adopt` records a device another `Library` made, with no instance and no event log;
  `AddRefDevice` and `AddRefQueue` take references, and `ReleaseDevice` gives the device's back.
  `Scoped` runs calls under error scopes and returns what they caught.
- **Waiting.** Asynchronous calls, the pop of an error scope among them, use the mode
  `AllowProcessEvents` and `await` drives `wgpuInstanceProcessEvents`, where there is an instance,
  and a non-blocking `wgpuDevicePoll` until the callback or the end of the context, so a timeout is
  an error and nothing hangs. A result that is already there takes no poll. Polls of the device
  alone fire the callbacks of an adopted one (`TestMapReadOnAnAdoptedDevice`). The pinned release runs the callbacks on
  the calling thread (`TestCallbacksFireOnTheCallingThread`); a callback on a thread that Go did not
  make works too (`TestCallbackRunsOnAThreadGoDidNotMake`).
- **What the pinned release does not do.** It was not seen to call the device-lost callback, after
  a release or after `wgpuDeviceDestroy` and a poll. It aborts the process on a submit of commands
  that failed to encode, or to a destroyed device, so errors are read before `Submit`.
- **Surfaces** (`surface.go`, `present.go`). `CreateSurface` takes a `SurfaceSource`, an `XlibWindow`
  (Linux) or a `MetalLayer` (macOS), whose C pointers stay `uintptr`; `AdapterOptions.CompatibleSurface`
  asks for an adapter that presents to it. `SurfaceCapabilities` copies the lists (at most 256 entries)
  and frees wgpu-native's. `ConfigureSurface` always presents first in, first out, and lists a view
  format only when it differs from the surface's; `CreateViewAs` views a texture in it. The statuses of
  `CurrentTexture` map to a `SurfaceAction` through one table, and a texture the frame does not draw
  into is released there.
- **Surface misuse ends the process**, with the pinned release on Metal and on Vulkan over X11. The
  bindings return an error in these cases: a source that is nil, zero or of another platform, and a
  configuration with a zero format or a side that is 0 or over 8192 (the default limit).
  `CreateViewAs` never sends a zero count of levels. The caller holds to the rest:
  - configure only with a format, alpha mode (or `Auto`) and view format (the format's sRGB or
    non-sRGB twin) the surface takes, and never a surface that lists no format. A destroyed X window
    leaves such a surface: it may still give textures or `SurfaceReconfigureThenSkip` (Lost), and
    configuring it then ends the process, so the capabilities are read before a configure;
  - acquire only from a configured surface, and not while a texture is neither presented nor released;
  - present, then release the texture, then configure again or release the surface. Configuring while
    an unpresented texture is held ends the process, and so does releasing a presented one after the
    surface was configured again;
  - a texture released without a present keeps its image on Vulkan until the next configure: after
    three on lavapipe, every acquire times out.

  A present with nothing acquired is only an error, unconfiguring twice does nothing, and a view in a
  format the texture does not list is a validation error of the device.
- **Surfaces are tested live through the window** (`window/live_linux_test.go`, Vulkan on Xvfb;
  `window/live_darwin_test.go`, Metal). The bindings' own tests cover the pure parts and
  `CreateViewAs`, and on macOS a surface of a `CAMetalLayer` on no window, which also shows that a
  configure sets the layer's `drawableSize`.
- **Tests.** `make wgpu-test` (part of `make check`) runs them with `CGO_ENABLED=0`, so without the
  race detector, which needs cgo on Linux. Without the library the native tests skip; once
  `make wgpu-native` has run, the Makefile sets `UITOOLKIT_WGPU_LIB` and `UITOOLKIT_WGPU_REQUIRED=1`,
  and they fail instead. Required mode also fails on a cgo build and, on Linux, on any adapter that
  is not a software one (Mesa's lavapipe, from `mesa-vulkan-drivers` and `libvulkan1`). On macOS
  they run on Metal.

### The window: package `wgpuwindow`

`backend/wgpu/window` (package `wgpuwindow`) runs a `render.Host` in a window of its own, without cgo. Its loop, surface, input and platform code are in `window/internal/host`; the package keeps the exported `Window`, `Adapter` and options and forwards to it. It is a
`window.Runner` (`var _ window.Runner`). `New(config window.Config, opts ...Option)` takes the window the
application asks for (title, size in logical pixels, minimum size, `Resizable`); the `Option`s left are
`LibraryPath`, `NoDownload` (no download of wgpu-native; see the install above) and the capture of the tests.
`New` resolves the library (`install.Resolve`) and hands the resolved path on to `wgpurender.LibraryPath`. `New` makes the window and its
`Device`, which is there before `Run(host)` shows it; `ReadInput` is called from `Host.Update`;
`Run` returns nil when the window is asked to close and an error when the host, the window, the
surface or the device fails; `Close` releases all of it. Called inside `Run`, as by the host, it
ends `Run` with nil as a request to close does and releases as `Run` returns
(`TestCloseInsideRunReleasesAfterRunEnds`). One goroutine uses a `Window`. It is an
X11 window on Linux (Wayland through XWayland) and an AppKit window ([macOS](#the-window-on-macos))
on macOS, where that goroutine is the main one; elsewhere `New` returns an error that wraps
`errors.ErrUnsupported`.

`config.Check` runs in `New`, before anything opens (so `New` refuses everything `Check` refuses), and again in
`Run`, before the window is shown; a refused `Run` leaves the window new, so `Close` still releases it. The platform
string is "the wgpu renderer on X11" (or "macOS", or `runtime.GOOS`). `Resizable` and `MinSize` are supported:
on X11 `MinSize` is `PMinSize` of `WM_NORMAL_HINTS` in physical pixels (scaled by the Xft.dpi factor, a side of 0
left 0), on Cocoa `contentMinSize` in points; a window that is not resizable ignores it, its size is the only one.
`Fullscreen` is supported (below). `Icon` is honored on X11 and refused on macOS for good with a
`*window.UnsupportedError` (its windows have none of their own; the Dock icon is `desktop.SetDockIcon`): which
system honors which feature is the table `featuresBySystem`, read by name in `New` and `Run`, and a system outside
it honors none. On X11 the icon is `_NET_WM_ICON`, set before the window is mapped, as the window manager reads it
then: a property of type CARDINAL and format 32, so C longs, and for each image, in the order given, the width, the
height and the pixels row by row from the top, each `0xAARRGGBB` with a straight (not premultiplied) alpha
(`iconProperty`, pure and tested without a server). An icon X cannot hold (a nil image, a side outside 1 to 1024,
more than 2 Mi longs in all) is a plain error from `New`, after the connection opens and before the window is made.
A side of `Size` past 8192 is a plain error of this renderer (its texture size).

`Fullscreen` is a fact of `x11.Spec` and `cocoa.Spec` (`Spec.Fullscreen`, independent of `Resizable`) that the
window manager or AppKit holds: the phase table has no state for it, and the Go side never stores whether the
window is full screen (tests read `_NET_WM_STATE` and the style mask). On X11 the window is created at `Size` with
`_NET_WM_STATE` set to `_NET_WM_STATE_FULLSCREEN` before it is mapped, which is where a window manager reads it
(no `ClientMessage`), and with no `WM_NORMAL_HINTS`: a user who leaves full screen with a shortcut of the manager
then has a window with no size limits. Where no window manager runs (Xvfb), the property is all there is: the
window opens, and is drawn, at `Size`. On macOS the window opens at `Size` and asks AppKit for full screen once,
after the first presented frame (`toggleFullScreen:`, below); a window the user takes out of full screen stays
out.

It has a pure core, built and tested on every system, between two ports:

- `platform` (poll, show, setCursor, close): over `window/internal/x11`, which is Xlib through
  purego, or `window/internal/cocoa`, which is AppKit through purego and `purego/objc`. Both give
  wire records; `x11Translator` and `cocoaTranslator` say what they mean. A platform whose poll does
  not return while the window is resized, as AppKit's, is also a `liveResizer`.
- `presenter` (configure, acquire, present, describe, close): the surface of wgpu-native. The window makes
  the instance, adapter and device itself and hands the device to `wgpurender.NewDevice`. `describe`
  gives the adapter, converted once from the internal `webgpu.AdapterInfo` into the exported
  `Adapter` (name, `Backend`, `AdapterType`, each with a `String`), and the wgpu-native version.
  `Window.Adapter` and `Window.ReadGraphics` (renderer "wgpu", Library = the adapter's API, Vsync
  on, FPS counted from the presents over one second of the window's clock, logical size, no
  monitor) are the System page's source; call them from the goroutine of the window.

**One turn of the loop.** Poll (waiting for the next tick unless the last turn presented); phase
events go through the table below, input events into `inputs`; `Host.Layout` with the logical size
(pixels / scale, rounded up); then `Host.Update` and `Host.Cursor` for each tick owed, 60 a second
(`pacer`; after a lag over 100ms the debt is dropped); then, while shown, a frame: configure when
the configured size differs from the window's, acquire, and do what the surface says. A platform that is also a
`presentWatcher` hears `presented()` inside the turn after each frame that was presented (not after a skip, nor
after a failed one), which is how AppKit learns that a first frame is on its way; a change of size it delivers
from there is taken in, not drawn, like any from inside a turn.

**Idle hosts (`render.Scheduler`).** A host that is no `Scheduler` has a turn at every poll, as above.
One that is has a turn only on a tick, and then only when a turn is owed (`owed`: an event that
changed something, a wake, a resize, a map, or a frame the surface did not take, which a present or
a window not shown clears), a key or a button is held (`inputs.held`: its duration counts ticks),
or the time it asked for (`NextFrame`, asked again after each turn) has come. `nextTurn` is the
deadline of the next poll: the next tick when something is owed or held, the host's time when later, and
none otherwise: the poll then sleeps until the window system reports something or `Wake` is called
(`Window` is the `render.Waker`; calls coalesce into one `platform.wake`, and after `Run` returns do
nothing). `inputs.apply` says whether an event changed anything: a pointer that stayed, a repeat of a
key that is down, a release of a key that is up, and text no tick takes are no events, as an idle
window polls them all the time. The platforms sleep in slices of `idleSlice` (10ms; `napTime`) and
take a wake from a channel, as neither libX11 nor the Cocoa binding here has a way to end a sleep
from another goroutine: an idle window wakes a hundred times a second and does no work, and a wake is
taken within one slice. `ReadGraphics` reports 0 frames a second once a second has passed with no present.

| surface action | frame |
|---|---|
| draw | clear to opaque black, `Begin`, `Host.Draw`, `End(drew)`, submit, present, release |
| draw, then reconfigure (Suboptimal) | the same, then configure |
| skip (Timeout, Occluded) | nothing; `Draw` is not called |
| reconfigure, then skip (Outdated, Lost) | configure; `Draw` is not called |
| fail | `Run` returns the error |

`Draw` false is still presented: `End(false)` lays the last UI over the cleared texture. The
renderer is sized to the surface, not to the canvas `Layout` returns; the canvas is not scaled.
Presentation is first in, first out. Before every configure the surface's capabilities are read:
one whose window is gone lists no format, and configuring it ends the process
(`TestDestroyedWindowEndsRunWithAnError`). So does making a surface on an instance with no driver
behind it, so the instance is first asked for any adapter, and `New` fails where there is none
(`TestNewWithoutAVulkanDriverFails`, which skips where the Vulkan loader cannot be told to load no
driver). On lavapipe a window resized behind the surface's back
gives one or two more textures and then Outdated (`TestResizeWithoutReconfigureRecovers`).

| phase \ event | mapped | unmapped | closeRequested | failed |
|---|---|---|---|---|
| opening | shown | opening | closed | failed |
| shown | shown | hidden | closed | failed |
| hidden | shown | hidden | closed | failed |
| closed | closed | closed | closed | closed |
| failed | failed | failed | failed | failed |

Ticks run in opening, shown and hidden; only shown draws.

| data | structure, by access | rejected | look again when |
|---|---|---|---|
| key holds | array by `render.Key`, scanned in order each tick | map (`Down` would need a sort) | `render.Key` outgrows `uint8` |
| typed characters | one slice, at most 4096 a tick | channel (one goroutine) | commits of over a few KiB a tick |
| events of a turn | one slice, reused | channel | a platform delivering on another thread |
| X keycodes, press times | arrays of 256 | maps | a server that is not evdev's |
| keys by platform code (`physicalKeys`: key, evdev code, macOS virtual key code), read once at start | slice of rows, filling the two arrays below | a map by key (a key has several codes: AltGr, Print and the keypad's point); a test-only table beside literal arrays (two sources of one fact) | a third platform with its own number of codes per key |
| keys by X keycode (`x11Keys`), read at each key event | array of 256, built from `physicalKeys` | a map | a server that is not evdev's |
| cursor glyphs, cursor handles | arrays by `render.Cursor` and by glyph | a map; a new cursor each change (leaks in the server) | a new `render.Cursor` |
| macOS virtual keys (`cocoaKeys`), built from `physicalKeys` | array of 128 | map | never |
| macOS cursors | array by `render.Cursor` of what AppKit calls them; the objects made, in a map by that, per window | a new object each change | a new `render.Cursor` |
| the window of an Objective-C method | map by the object's address, under a mutex | a Go pointer in an ivar | never |
| phase transitions | 2D array of enums | map of pairs | a sixth phase |
| `featuresBySystem` (the features `Check` accepts, by system name), read in `New` and `Run` | map from the system's name to its features; a name outside it has none (as Ebitengine's `featuresByOS`) | one slice for every system; a variable per build tag (a test sees only its own host); an array by an enum of systems | a feature that differs by more than the system (the window manager, the desktop) |
| `x11.Spec.Icon`, read once whole, in order | `[]image.Image` as `Config.Icon()` gives it | encoded bytes in the `Spec` (the encoding is X11's, and a fake would carry it); a map by size (the order is the window manager's choice of the first fit) | an icon that is not a list of images |
| the value of `_NET_WM_ICON` (`iconProperty`), built once and handed whole to `XChangeProperty` | one contiguous `[]byte` of little endian 8-byte longs, as `setStates` builds its atoms | a `[]uint64` handed over with `unsafe`; `PropModeAppend` once per image (a window manager may read between) | a 32-bit `long` (not a system this supports) |
| `_NET_WM_STATE` of a new window (`wmStates`) | slice of atom names, empty for none, which sets no property | a bool for the one state there is | a second state (maximized, above) |
| `WM_NORMAL_HINTS` (`normalHints`) | bytes, nil when there is nothing to tell: for a resizable window with no minimum and for every fullscreen one | hints that match the screen | a manager that refuses a fullscreen window with none |
| surface formats (`surfaceFormats`: the surface's format, the view's, and the renderer's `Format` of the view) | ordered slice, scanned once | none | never; the renderer's column stays beside the other two because no conversion from the view format may exist |

**Input on X11 is Ebitengine's**, as read from the source of Ebitengine 2.10.5 and its GLFW, and
held to it by `TestWindowInputMatchesEbiten` ([the showcase](#examplesshowcase-every-widget-in-one-window))
for what XTEST can play into a US keyboard with no window manager: keys, taps, holds, modifiers,
typed text, buttons, wheel steps, the pointer and lost focus. No test compares the two on the
system's key repeat, the wheel steps that are dropped, input methods and dead keys, keyboard grabs
or a scale other than 1:

- A tick reports a key's held ticks; a tap within a tick is 1 tick. The system's repeat, a press of
  a key that is down, changes no hold, but its characters are typed; core repeats held keys.
- A modifier let go since the last tick is still reported on the next, so Control let go in the
  tick of C still makes Control+C. Aggregates have 0 ticks.
- Losing the focus releases every key and button, by the same rules. Focus events of a keyboard
  grab are ignored.
- Typed text is what `unicode.IsPrint` takes. A press with Control or Alt (`Mod1`) types nothing.
- The pointer is asked for each turn (`XQueryPointer`), so it is known outside the window.
- Buttons 4 to 7 are wheel steps (+y, -y, +x, -x). Within 100ms of the step before, a reversal at
  least 0.75 of its size, or a step 50 times it, is dropped.
- A press an input method sends again (same keycode, no later time) is one press.
- A keycode is a place on the keyboard: one static table (`physicalKeys`, with the macOS codes of
  the same keys) gives the key of each, and the keyboard mapping of the server is not read. A
  keycode with no row is no key, whatever keysym the server binds there: 93 is F24 under
  xkeyboard-config 2.49 in Ebitengine and no key here (`TestAKeycodeWithNoRowIsNoKey`). Typed text
  still comes from the input method or the keysym of the press.
- If the C locale is in force when Xlib is loaded, `LC_CTYPE` is set from the environment, for the
  process: without it a dead key composes only Latin-1 (acute then c gives ç, not ć).

**Where the X11 window differs from Ebitengine:** the icon is bounded (a side of 1024, 2 Mi longs in all) where GLFW sets no limit, because a request past what the server takes fails with `BadLength`, which the error handler ignores; and `Check` cannot see a desktop that ignores the icon (GNOME takes it from the `.desktop` file of the application). `Fullscreen` sets `_NET_WM_STATE_FULLSCREEN` before the window is
mapped, where Ebitengine (GLFW) sends the `ClientMessage` after the map; without a window manager (Xvfb) it only
sets the property, so the window opens at `Size`, where GLFW falls back to an override-redirect window that covers
the screen; and `_NET_WM_BYPASS_COMPOSITOR` is not set. Cursors are the glyphs of the X cursor font (Ebitengine uses
the theme's through libXcursor); the scale is `Xft.dpi`/96 read once (1 when absent or outside 0.25
to 10; patterns such as `*dpi` are not matched); `Layout` rounds the logical size up, where
Ebitengine truncates; the canvas is not scaled to the window; the input method shows no preedit
(`XIMPreeditNothing` only); without an input method, keysyms of the older per-script ranges type
nothing; XF86 and other keysyms with no `render.Key` name no key, and a server whose keycodes are
not evdev's is not supported; when an input method's server exits, the window forgets it and types from the keysyms, as
Ebitengine does, and does not look for another. Xlib errors of requests are ignored; a lost
connection ends `Run` (libX11 1.7 or later; older Xlib ends the process). After one, `Close` calls
nothing of Xlib, whose lock may be left held. A server that dies can still end the process by
`SIGPIPE`, as it would any X program, or leave `Close` blocked in wgpu-native's release of the
surface (2 of about 210 killed servers hung or ended that way, under x86 emulation).

**A loss xcb reads first.** Xlib shares the connection with xcb, which Mesa's presentation threads
use. When xcb reads the end of it first, an Xlib call that does not check what its allocator gives
(`XCreateGlyphCursor`, `XDefineCursor`) writes through NULL and ends the process. So `SetCursor`
has Xlib notice a loss before it asks anything, with `XFlush`, which was measured to do it also
with events queued, where `XPending` does not (`TestALossXcbNoticesFirstDoesNotCrash` forces the
order). The process can still end when, between that and the request, another user of xcb takes the
socket back and reads the loss. An external input method server's focus and filter calls make
requests too; a crash there is not reproduced.

**What it changes for the whole process,** when Xlib is first loaded, and does not put back:
`XInitThreads`, called ahead of every other call into Xlib; the locale (`LC_CTYPE`, only when it
is "C"); and both Xlib error handlers, that of errors of requests (`XSetErrorHandler`) and that of
I/O errors (`XSetIOErrorHandler`, where libX11 has exit handlers, which are per connection). A
program that uses Xlib itself gets them too, and one of its connections without an exit handler
still ends the process when it is lost.

**Tests.** The core and the decoding of events recorded from Xvfb
(`internal/x11/testdata/xevents.txt`), and of its `xkbcomp` keycodes run everywhere.
`internal/x11/testdata/x11-layout.c` holds the offsets to the headers (`make x11-layout`, Linux;
CI fails when the table changes). The live tests open windows on `DISPLAY` (Xvfb, with no window
manager) and drive them through `internal/x11test` (XTEST, `libXtst.so.6`); they skip without the
library, a display or libXtst, and fail instead in required mode. They set `LC_ALL=C.UTF-8`. The
test against a real input method server (`TestTypingGoesOnAfterTheInputMethodServerExits`) is run
by hand with `UITOOLKIT_XIM_SERVER=uim-xim` and skips otherwise; `make check` covers what the
callback does.

#### The window on macOS

`window/internal/cocoa` is written from Apple's documentation, over libobjc, AppKit, Foundation,
QuartzCore and `pthread_main_np` of libSystem. The package's `init` locks the main goroutine to the
main thread; `New` fails on another thread. It makes an `NSWindow` with a view (`UITKView`, an
`NSTextInputClient`) that hosts a `CAMetalLayer`, and a window delegate. The classes are made once a
process. The first `Show` makes the process a regular application (Dock icon), gives it a menu bar
and, when it has none, an application delegate; a program's own delegate or menu is kept.

- **The loop drives AppKit:** each poll takes events with `nextEventMatchingMask:` (waiting for the
  first one when the loop is waiting) and sends them on. A poll drains the autorelease pool of the
  poll before and starts one that lasts a turn (`TestEachPollDrainsThePoolOfTheOneBefore`).
  Draining a pool drains the newer ones too, so besides a poll only the `Close` of the window
  whose poll started it ends it (`TestAFailedNewLeavesThePoolOfAnotherWindow`). A second window's
  `Run` called from inside the first one's host is not supported: its polls drain the first one's
  pool, and from a live resize turn also pools still in use, which ends the process.
- **Live resize.** AppKit runs a loop of its own inside a poll while an edge is dragged. The view's
  size changes then call the loop's live turn: events are taken in and a turn runs from inside the
  callback. A change made from inside a turn, as by the host, is only taken in. While the title bar
  is dragged, a menu is open, or an edge is held still, no turn runs, so the host gets no ticks; the
  pacer then drops what it owes.
- **Surface.** Metal, over the layer, whose `contentsScale` follows the backing scale factor.
  `Layout` gets the size in points and that factor. A window resized behind the surface's back
  keeps giving textures (neither Outdated nor Lost was seen); nothing outside the process can
  destroy the window. The first frames after `show` are skipped (Occluded or Timeout), as are those
  of a window ordered out; neither blocks the loop. A window in the Dock is hidden: ticks, no frame.
  A fully covered one stays shown, and its frames are skipped. Measured on Metal over 8s each,
  fully covered by an opaque window of the process (`occlusionState` without Visible) and
  miniaturized: 59.9 updates a second, 3.6% of one core, no acquire blocked. A window in full screen
  (a Space of its own) is drawn at the size of the screen and its frames are presented
  (`TestFullscreenEntersAfterTheFirstFrame`); a window in a Space that is not the active one is not
  measured.
- **Full screen.** `Fullscreen` enters once, after the first presented frame (`presentWatcher`, which the
  loop calls inside the turn, so a resize AppKit delivers from the call is taken in and never starts a nested
  turn): AppKit enters only after one buffer swap of the layer, and asked sooner the window goes black
  (Ebitengine issue 2599). `toggleFullScreen:` works for a window whose collection behaviour has
  FullScreenPrimary, so a fixed window has the behaviour of a resizable one for the length of the call and
  its own again after, as in Ebitengine. A window that is not resizable also needs the resizable bit while it
  changes: the delegate adds it at `windowWillEnterFullScreen:` and `windowWillExitFullScreen:` and takes it
  back at the `Did` ones. The call is asynchronous: the window grows into its Space over about a second, and
  each step arrives as `windowDidResize:`, which the live resize path already handles. `MinSize` does not
  block it, and a window closed in full screen needs nothing.
- **Close.** The close button, Command+Q and a request to quit make `Run` return nil: the delegate
  answers the application `NSTerminateCancel`.
- **Menu bar.** Ebitengine's: About, Services, Hide, Hide Others, Show All and Quit, and a Window
  menu with Minimize, Zoom, Bring All to Front and Enter Full Screen, told to AppKit as the apple,
  services and windows menus. Its key equivalents (Command+H, Option+Command+H, Command+Q,
  Command+M, Control+Command+F) are Ebitengine's, so those chords do not reach the host as keys
  either; the other items have none. AppKit adds items of its own, as Enter Full Screen with Fn+F.
  A program that has a menu keeps it (`TestAProgramsOwnMenuIsLeftAlone`,
  `TestTheMenuBarIsEbitengines`). A resizable window can go full screen from the green button (collection behaviour
  Managed and FullScreenPrimary, a fixed one FullScreenNone, as in Ebitengine); `Fullscreen` is the one
  way a fixed window does.

**Input is Ebitengine's**, as read from the source of Ebitengine 2.10.5 on macOS (no test compares
the two). What the X11 list above says of ticks, taps, releases at lost focus, the wheel filter and
`unicode.IsPrint` holds here too.

- Keys are the view's `keyDown:`, `keyUp:` and `flagsChanged:`, not the events of the pump, so what
  the menu takes is not reported. `performKeyEquivalent:` reports Control+Tab, Control+Escape and
  Command+Period. A keyUp with Command held is handed to the key window by the pump, as AppKit
  sends it to no view.
- Virtual key codes are places on the keyboard (`cocoakeys.go`). As in Ebitengine, F13 is
  `PrintScreen`, Help is `Insert`, the keypad's Clear is `NumLock`; no key is F13, F21 to F24,
  Pause or ScrollLock.
- Holding a letter repeats it: as Ebitengine by default, the window registers
  `ApplePressAndHoldEnabled` as false, which stores nothing and ranks below what the user or the
  program has stored.
- `flagsChanged:` does not say which way a key went: while its modifier's flag is set it goes the
  other way than last, else up. So `CapsLock` is held while the lock is on.
- The sides of Control, Shift, Option and Command are held to the flags of every key event
  (Ebitengine: of a press; a release's are caught by the poll's) and, after every poll, to
  `+[NSEvent modifierFlags]`: flag set and no side down presses the side pressed last
  (the left at first); flag clear releases both. So Command held through Command+Tab goes down again.
- Text is what `insertText:` gives (dead keys, Option characters, input method commits; no preedit
  is shown). Nothing is typed while Command is held; Control and Option do not stop typing.
- Buttons are `buttonNumber` 0 left, 1 right, 2 middle; a click that brings the window forward
  counts. Wheel steps are `scrollingDelta`, times 0.1 when precise. The pointer is asked for each
  poll (`mouseLocationOutsideOfEventStream`), in points from the bottom, then flipped, scaled and
  cut toward zero.
- Cursors are Ebitengine's: AppKit's unnamed window resize cursors where `NSCursor` still has them
  (else `resizeLeftRightCursor`, `resizeUpDownCursor`, and the arrow for the diagonals), and the
  `move` picture of HIServices (else the closed hand). The view sets its cursor again at every
  `cursorUpdate:`.

**Where it differs from Ebitengine:** `Layout` rounds the logical size up; the canvas is not scaled
to the window. When the focus goes,
every key goes up, where Ebitengine lets go the keys an event had down: a modifier only the flags
had down, and still held, then starts its ticks again.

**Tests.** The key table is held to the SDK's `Events.h` (`testdata/virtual-keycodes.txt`), and the
translator and the live turn are tested everywhere. `window/live_darwin_test.go` opens small windows
on the screen and drives them from inside the process through `window/internal/cocoatest`, which
posts `NSEvent`s to the process's own queue; the tests run on goroutines while the main one serves
the calls to AppKit. Posted key events need the window to have the keyboard, and a modifier held on
the real keyboard while they run is reported. Not tested live: a drag of an edge by hand, the wheel,
the middle button, a real input method. `make vet` also builds the module for darwin on amd64 and
arm64 from any host; Intel Macs are built and not tested in CI.

## core: the toolkit

`core` holds the primitives (`rules.md`, Toolkit API rule 10). It is tested without reading pixels:
the draw calls are checked against `rendertest.Canvas`.

- **Logical pixels.** Widgets, layout and hit tests work in logical pixels. `Ctx` drawing calls
  multiply by `Scale`, text measures divide by it, and `Input.Scaled` maps the pointer back.
  This keeps HiDPI sharp.
- **Drawing.** `NewCtx` takes a `render.Device`, which loads the fonts; a `Face` is a loaded font
  and a size, so `SetScale` and `SetTheme` only resize and `SetFonts` alone loads. `Ctx` draw calls
  turn logical rects into device pixels and call a `render.Canvas`. `Text` is two `DrawText`
  passes, the second in the color scaled by `StemBoost`. A square gradient is not snapped, so on a
  box between pixels its edges are anti-aliased.
- **No GPU library.** The `Ctx` draw calls take a `render.Canvas`; `Clip` returns a canvas limited
  to a logical rect (device pixels, cut to the canvas). No file of `core`, a test included, imports
  Ebitengine or `ebitenrender` (`TestCoreImportsNoEbiten`); its tests use a `testDevice` built on
  `internal/text` and `rendertest`.
- **Theme and tokens**: the look, the tokens and the theme pipeline are in `docs/ui-guidelines.md`
  (Sizes, Color roles, Theming pipeline); the contributor rules for changing them in `style.md`.
- **Sizes and theme metrics.** `Theme.Metrics` holds what a theme says about sizes: three knobs
  (unit, extra leading, spacing steps) and pins of named sizes. A zero value is the default, so a
  `Theme` literal has the default sizes. `Sizes` is a comparable struct of named pixels, resolved by
  `SizesFor(line, small, metrics)` over one table, `sizeRules`: the name (theme
  key), the field, the rule and the bounds of a pin. The table is in dependency order (a rule reads
  only the knobs and the rows above it), so a pin moves what is derived from it, and `Named` and
  `Metrics.Pin` read their names from it. Chosen for the access pattern (a scan per resolve, a name
  lookup only at parse); rejected a map by name, which loses the order. Revisit past 150 rows.
  A compact control is a click target: `compactH` is at least `minTarget` (24), grown by two so
  its padding stays even (`hitTarget`), and `rowH` stays 2 over it (`aboveCompact`), which is why
  `compactH` comes first in the table.
  `Sizes` stays flat although it passed the first trigger of about 80 fields: layout reads it by
  field every frame, it must stay comparable, and a size has one
  flat name in Go and theme files. Rejected nested groups (`Sizes.Menu.MinW`), which
  break that name and buy nothing at this size. New trigger: more than 150 fields, or sizes per
  face.
  Pins are a `map` that only `Pin` writes, into a clone, so copies of a `Theme` never share a
  change; revisit if `Metrics` has to be comparable. Knobs out of range are clamped in Go and are
  errors in a theme file (`theming`, the `metrics` block, the wire types in `theming/metrics.go`).
  A child theme inherits the base's metrics. `MinLine`, `MaxLine` and the knob bounds are fixed:
  a theme file is untrusted.
- **Widgets' own sizes** are rows of the same table, so drawing and hit-testing read one value:
  scrollbars, `HScroll` arrows, menus, tooltips, toasts, buttons, fields, sliders, split and column
  dividers, resizable edges, tables, `Code` and `Area` rows, and switches. The theme's leading
  reaches `Code` and `Area` rows through `monoLinePad`. An element option takes the role
  (`HOf(core.ToastHOf)`), `Draw`, `Update` and `Measure` code reads `ctx.Sizes`, and a pure helper
  takes the value as a parameter (`thumb`, `layoutBars`). A behavior's helpers that get no `Ctx`
  read a field its `Layout` sets (`scrollB.barW`, `hscrollB.arrowW`, `monoGrid.barW`). A pin's
  bounds hold one size alone and cannot stop two from crossing, so a subtraction of themed sizes
  is clamped, and `drawScrollbar` is told the track's direction: a themed width can be more than
  the length of a short track.
- **Feel.** `Theme.Feel` (`core.Feel`) holds the timings and pointer distances, a sibling of
  `Metrics`: not sizes, so not in `Sizes` or its names. A zero field is the
  built-in. `feelRules` (`core/feel.go`) is the one table of names, built-ins and bounds, read by
  `Resolved` (a scan; Go values are clamped) and `Feel.Set` (name lookup at parse only; out of range
  is an error); `theming/feel.go` is the wire type (the `feel` block, merged key by key over a base).
  Revisit past about 40 rows, or if a name is looked up every frame. `Ctx.Feel()` resolves `Th` on
  each call rather than keeping a field that a plain `ctx.Th =` would leave stale; code with no
  `Ctx` (`Sampler.Sample`, `Click`, `ToastStack.Show`) takes it as an argument. Delays counted in
  ticks go through `Input.TPS` (`Input.Ticks`, `Repeat.Due`), not the clock, so a run of ticks with
  a frozen clock stays deterministic. The caret, multi-click and toasts use a clock. The bounds
  are fixed, as a theme file is untrusted.
- **Input.** `Sampler.Sample` turns a `render.InputState` into the frame's `Input` and counts
  clicks (a renderer's input, `ebitenrender.ReadInput`, goes in as the `render.InputState`). The pure `inputFrom` derives
  presses, shortcuts and edit keys with their repeat; `modifiedEdit` is the per-platform table that
  turns modifiers into word and line edits. `Input.Keys` holds `render.Key`. Key repeat: the
  desktop's (`Sampler.Repeat`, both values above zero) wins, else the theme's pair, never a mix.
- **Clipboard.** Ebitengine has no clipboard API, and no dependency is added for it.
  `SystemClipboard` calls the Win32 API through stdlib `syscall` on Windows and runs the platform's
  clipboard tools elsewhere. The choice is one branch on the OS in `pickClipboard`, as only one has a
  native API; revisit, with a typed table, when a second one does. Only the calls are behind
  `//go:build windows` (`clipboard_windows.go`). The retries, the open and close pairing and the
  UTF-16 codec build everywhere behind the `win32API` port and are tested with a fake. What another
  program put on the clipboard is untrusted (`FuzzDecodeClipboardText`).
- **Text editors live in `widget`** (`doc.go`): `TextField` (one line, undo), `TextArea` (a
  `TextField` in multiline mode plus view state) and `CodeView` (read-only spans, folds, selection).
  They share the word rule (`isWordRune`), the scrollbar math and drag (`widget/scrollbar.go`,
  `barDrag`) and the monospace geometry (`monoGrid`), so the three agree on words, caret and clicks.

## desktop: the OS the window runs on

`desktop` holds what a window needs from the OS and Ebitengine does not give: the Dock
icon (`SetDockIcon`), the display scale (`displayscale`), the key repeat timing (`keyrepeat`) and the
system file chooser (`filedialog`) and the system report the settings show (`systeminfo`) and the installed fonts (`fonts`). Each is split per OS (build tags or a table keyed by OS) and its
parsing is pure and tested without a display. It imports nothing of the toolkit or the app, except `systeminfo`, which imports `render` for `render.Graphics` (`systeminfo.Graphics` is an alias of it) and shows the renderer in the first row of the Rendering section.

- **Why in the toolkit.** Every program with a window needs the same few things, and they are about the
  window and the desktop, not about requests. An `internal/platform` layer once held them
  behind ports owned by `settings` and `workspace`, but no feature code used those ports: only
  `app` and a view did, so the layer is gone. The ports live where they are used: `internal/app/ports.go`
  and `ui/overlays/settingsdialog/formpage/fontlist` (fonts), next to the fakes of the tests.
- **Sub-packages.** `displayscale`, `keyrepeat`, `filedialog`, `systeminfo` and `fonts` each have their own `source`,
  `System` and `run`; one flat package would need prefixes on all of them.
- **Rejected.** A D-Bus file chooser portal (see the `filedialog` package doc). Revisit when a
  client library is already a dependency.

## view: the view DSL

A view is a Go function from state to a tree of elements, so the tree is a pure function of the
state: no diffing and no reactive system. Elements and options are indexed in the `view` and
`widget` package docs; naming is `rules.md` (Toolkit API rules). State a widget edits
(`ScrollState`, `SplitState`, `TextField`...) is owned by the app, so it survives a rebuild.

### The frame builds once

- `Component.endFrame` builds the tree, lays it out, runs `view.Update` and keeps it (`drawTree`).
  `Draw` lays it out again (drags and scrolls move) and paints it. It builds again only when
  `treeStale` is set; `setSize` drops `drawTree`.
- `treeStale` comes from explicit signals, not a revision counter, because one missed bump would
  show old content. `Ctx.Fired` counts the handlers that ran: `view` for its `On*` options, a
  widget where it calls a handler or changes state the app reads at build (a column width). Each
  step after `Update` that changes what the view shows sets the flag itself (listed in `endFrame`).
- A view that builds only the rows in view (the sidebar tree) reports from its `Tick` that a wheel
  step or a thumb drag moved the row range, since `Update` moved the scroll after the build.
  `endFrame` runs that `Tick` after `Update`, so `Draw` builds again in the same frame and never
  paints rows of the old position.
- `frametree_test.go` (app) runs a script of frames and asserts after each that the painted tree
  dumps the same as a fresh build. A path that fails it must set the flag; the test is never
  relaxed.

### Runtime rules

- **Events** (`view_test.go`): a left click reaches every `OnClick` under the pointer, innermost
  first, up through its ancestors; a right click only the innermost `OnRightClick`; the wheel the
  innermost scroller that uses it.
- **Clipping hides the pointer.** While the pointer is outside a clipping element (`Clip`,
  `Scroll`), its children cannot be hit or hovered; the click flag still passes, so fields can
  blur. `Update` and `Draw` ask one helper (`El.hidesPointer`): `update` hides the position and
  the wheel from the children, `drawKids` (also under `DrawBelow` and `DrawFrom`) the position,
  so a `Draw` reads hover through `Ctx.Hovered` or `Ctx.In`. The
  owner of a drag follows `Ctx.PointerX`/`PointerY` while it runs; nothing else is hit through
  the clip, `OnDragOver` included.
- **Modal owns the pointer.** While a `Modal` element is visible, nothing under it gets clicks,
  wheel or hover (`Ctx.HoverOff`), and a click outside runs `OnDismiss`, except for a dialog (`KeepOnOutsideClick`, set by `widget.Dialog`): it swallows the click and stays until its close button or Escape runs `Dismiss`, so a stray click on the window behind cannot throw away what the user is doing. Menus and pick lists keep closing on a click elsewhere. Toasts are not modal.
- **A modal splits the root's children.** `view.ModalLayer(ctx, root)` is the index of the first visible direct child of the root that is a `Modal` (menus included: a context menu alone gives the layer under it), or -1 when the modal is deeper, the root draws after its children (`Border`, a control style border, an `OverDrawer`, an edge) or is itself modal. `view.DrawBelow` paints the root's own part and the children before that index, `view.DrawFrom` the children from it on, both with hover off and the root's clip; one after the other on one image they paint what `Draw` paints, element for element (`El.draw` is `drawSelf`, the children, `drawAfter`). An app keeps the first part in an image (`ui/window` `baseSnapshot`). `Ctx.CaretReads` counts `CaretVisible` calls made while the caret blinks, so a kept drawing knows it shows the blink phase.
- **The runtime draws on a `render.Canvas`.** `Draw`, `DrawBelow` and `DrawFrom` take a
  `render.Canvas`; `drawSelf`, `drawAfter`, `kidsDst`
  (`Ctx.Clip`) and `drawKids` work on it, and culling compares with `kidsDst.Bounds()`. A clip
  off the canvas has empty bounds and `drawKids` draws nothing then (an empty box would otherwise
  "reach" a child near the origin). `Behavior.Draw`, `OverDrawer.DrawOver` and the text behavior
  take the same (clipped) canvas, so a behavior draws on a canvas of any renderer and text records
  `DrawText`. No file of `view` imports Ebitengine (`TestViewImportsNoEbiten`).
- **Every `Stack` child keeps its margins.** Its room is the `Stack`'s inner rect less its
  margins, never negative (`marginRoom`). A child that does not float fills the room. A floating
  child is measured at the room's width and clamped to the room, and center, corner, point and the
  `Moved` clamp are all measured in it.
- **Dialog limits.** `widget.Dialog`'s panel has `MarginOf(core.DialogMarginOf)`,
  `MaxHOf(core.DialogMaxHOf)` and `Clip`; they are plain options, so the app's later
  ones replace them. A drag that leaves the panel goes on, as under any clip (see Clipping hides
  the pointer). `MessageDialog` puts its body text and content in a `Scroll`
  (`DialogState.Scroll`) inside a body that has `Shrink`, and leaves the scroll out when they build
  to nothing, so a dialog that fits lays out as without it. `Resizable` caps `ResizeState.H` at
  the element's `MaxHeight`, so the state follows whichever height limit is in force.
- **Layout writes no state** (`view.Layout` doc, `widget/layoutpure_test.go`); `Update` settles it.
- **Drawing culls** off-image children (`view.Draw` doc, `BenchmarkLongList`), so a `Behavior`
  keeps no state that only its `Draw` writes.
- **Measure once per pass**: an element is measured once per width in one `Layout` pass
  (`Ctx.LayoutGen`, `Ctx.Laying`).
- **Layout is a flexbox subset** (`flex.go`). When a row overflows, `Optional` children drop
  first, then `Shrink` children give up the rest, first to last, down to their minimum; a row that
  fits lays out as if none had it (why explicit: the `Shrink` doc). An element is measured at the
  width it will have: its `W`, else the offered width within `MinW` and `MaxW`. The offer is the
  parent's inner width less the child's own left and right margins. A child that a `Row` grows or
  shrinks is measured at its final width by `Linear.arrange`, which `Measure` and `Layout` share.
  A `Row` reports its width after the `Optional` drop and `Shrink` (growing children at their
  natural width; see `Linear.Measure`). A `Stack` measures each child that does not float at its
  inner width less the child's margins, and adds them.
- **Cursor.** Widgets ask for a shape in `Ctx.Cursor`, reset every frame and applied by the app.
  `Component.showGrab` asks for `core.CursorMove` while a row, tab or tree row is dragged, unless a
  resize shape was asked for.
- **Disabled.** `Layout` hands `Disabled` down the subtree (`applyDisabled`), so `Update`, `Draw`
  and the focus list read one flag per element. A disabled element gets no `Update` or handler,
  its subtree is blurred and left out of the focus order, and a disabled modal still swallows
  input. `Draw` mutes hover around its `Behavior` only, so its tooltip still shows. The inactive
  look of a control style replaces what the style gave, not what the app set: `Track` only in place
  of a `Bg`, `BorderStrong` only for the style's outline, so an explicit `Border` (a selected
  segment) stays.
- **Focus.** Tab cycles inside the topmost `FocusScope`; `revealFocused` scrolls every `Scroll`
  holding the newly focused field so the field is in view. `Update` names the owner again after the
  input (`adoptFocus`), so `Ctx.KeyboardHeld` answers for a focus taken during the frame; a `Select`
  that opens names its search field itself, since the list is not in the tree yet. A control with no state of its own is
  in the order only when the app gives it a `FocusState` (`view.Focus`); `El.state` returns it, so
  the focus rules treat it as any other. Its keys act only for the owner settled at the start of
  the frame, so a handler that moves the focus cannot run a second control with the same key.
  `view.FocusGroup` makes the choices of a strip one stop: it is an option of the container, not a
  `Behavior`, so `Tabs`, `ScrollTabs` and a plain `Row` of chips take it alike. Its choices are
  the children with an `OnClick`, and `current` and `OnSelect` count all children, so a rule or a
  caption between chips shifts no index a caller computes. Space acts on `Input.Pressed`, not on
  the typed rune, which the system repeats for a held key.

### Window work off the frame

The window's background work; the reasons are in the doc comments of the packages named.

- **Background writes** (`feature/workspace/serial`, `serial.Writer`): autosave clones what
  it writes on the UI goroutine and runs the write as a Cmd. `serial.Writer` (its `Queue` is the rule) runs one write per file
  and keeps only the newest waiting one, so an older write never lands after a newer one; the
  outcome returns on the bus. Files the user names (saved body, Postman export, screenshot) go the
  same way through `workspace.Folders.Write`. `FlushWorkspace`, `SaveState` and `openWorkspaceAt` call
  `Writer.Wait`, then write synchronously. The window does no file I/O of its own
  (`TestTheAppDoesNoFileAccessOfItsOwn`; why one port: the `workspace.Folders` doc).
- **Socket sends** (`ui/window/send.go`): messages and pings go through `Component.sendInOrder`, a per-tab `outbox.Outbox`
  (`internal/feature/send/outbox`: the queue and the in-flight flag, `Enqueue` and `Done`) run by a Cmd, so a slow network never stops a frame and messages keep their order.
- **Change keys** (`workspace/autosave.Keys`, held by `Component.keys`): autosave and the window title compare JSON forms.
  `Keys` caches them and marks them stale only on input, a bus message, a toast change or a geometry
  change. Save, load and flush use `CollectionNow`; a test that edits the model directly calls
  `keys.MarkStale`.

## Toolkit: API

The package map is `doc.go`; import and naming rules are `rules.md` (Layers, Toolkit API
rules). `examples/showcase` uses the exported API only.

- **Families stay whole.** An option family (`MinW`, `AlignStart`, `JustifyBetween`, `PadL`...) is
  exported even where the app uses part of it, since a half family breaks rule 1; helpers only the
  toolkit uses are unexported. Borders are one-pixel hairlines in a token; `EdgeT/L/R/B` are the
  separate lines `edgeW` (2) thick, or of the size `view.EdgeWidthOf` names (one width for all
  edged sides of an element). The open tab's bar is an `EdgeT` of `tabEdgeW`, a row of its own
  (the hair step and half of it again, `hairAndHalf`), so lines an app draws keep their width.
  The open tab (`widget.ActiveTab`) is a `Bg` fill and that bar: the fill is drawn after the strip's
  bottom line and covers it, so the tab joins its pane with no drawing of its own. The `Round` family is only the corner masks a panel needed
  (`RoundT`, `RoundB`, `RoundBL`; see Exceptions).
- **Underlined tabs.** `widget.Underlined` is a flag of a `Tabs` or `ScrollTabs` strip. The tabs are
  built before the strip's options run, so `Tabs` runs the options once on a probe element
  (`tabLookOf`, a `Custom` with a `tabLook` behavior) and reads the flag back; on the real strip, a
  Row or an HScroll that `behaviorOf` cannot tell from any other element, the same option does
  nothing. That is the one flag that is a no-op on the wrong element instead of a `behaviorOf`
  panic (it is not one of the API rules). The open tab of such a strip is a plain Row with an `EdgeB`
  of `tabEdgeW`: the strip's `BorderB` is drawn before the children, the bar after them, so the bar
  covers the line under the tab and the line runs on under the others. An inactive tab is a
  `underlinedTabB` (a `Linear`), which sets its label's colour in `Draw`, `Text` while the pointer is
  anywhere on the tab and `Muted` otherwise, both ways, since `Text` takes no hover colour. The
  default look keeps plain Rows, so pinned dumps of it do not change.
- **Mistakes fail loudly.** A component option on the wrong kind of element panics, naming the
  option and the element's control (`behaviorOf`).
- **Theme pipeline**: in `docs/ui-guidelines.md`, Theming pipeline. `core`'s tests build a small `testTheme`,
  since `theming` imports `core` and never the reverse. What the built-in palettes owe a state is a
  test in `theming` (`palette_test.go`; `outline_test.go` for control outlines, faint text, selected
  and disabled segments, selected rows, the open tab's bar and the focus ring).
- **Dumps pin views.** `view.Dump` prints a laid-out tree with every non-zero attribute (one
  name-and-getter table, `dumpedAttributes`). Pinned dumps keep a view from changing, and tests
  compare two Go trees this way.

### Exceptions to the toolkit API rules

Each is also said in the doc comment of what breaks the rule; a new exception adds a row here.

- Rule 1: `Round` is not a per-side family but the corner masks a panel needed (`RoundT`, `RoundB`,
  `RoundBL`); a mask is added with the panel that needs it, not ahead.
- Rule 5: `widget.Select` is the drop-down element, while `view.El.Select` runs an element's `OnSelect`
  handler; the control goes by the name everyone calls it.
- Rule 7: state types are values (`NewTextField`, `NewTextArea`, `NewMenu`); `OpenMenu` stores a
  pointer to its own copy.
- Rule 10: `core.Ctx.Menu` is `any`, because `widget` owns `MenuState` and `core` cannot name it;
  that is the price of any element opening a menu without a host. `core.MaskKey.Source` is `any`
  for the same reason: it holds the pointer to the parsed icon, a `widget` type. `core.Ctx.FocusOwner` is typed,
  since its interface (`core.Focuser`, aliased by `view.Focuser`) uses no widget type.
- Exported mutable tables are copies (`theming.CornerChoices` and the other choice lists);
  `engine.keyNames` is unexported, since nothing outside `engine` reads it.
- Foreign types in the exported API of a renderer module: `ebitenrender.Device.NewCanvas` (takes the
  `*ebiten.Image` of the host's own game), `ebitenrender.KeyFromEbiten` and `KeyToEbiten`
  (`ebiten.Key`), and `wgpurender.NewNative` (a `uintptr`, the one unsafe boundary: the raw
  handle of a host's own binding). Nothing else in `ebitenrender` or `wgpurender` (`wgpuwindow`
  included) names a type of Ebitengine, purego or an `internal` package, or a `uintptr` or an
  `unsafe.Pointer`. `TestExportedAPINamesNoForeignType` in each module holds it, and the exception
  list of the test must match this one (`rendertest.CheckAPI`).
- Ports of at most about five methods (`common/architecture-style.md`): `render.Canvas` has 13.
  Each is one thing a GPU backend draws in its own way and a caller needs all of them, so a split
  would only make every caller ask for every part.

## Toolkit: widgets and drawing

- **Sideways strips.** `widget.HScroll` shows a row at natural width in a clipped box, with an
  arrow only at an end that can still scroll, the wheel, a touchpad swipe (`Input.WheelX`) and
  `KeepInView()` for one child. A press dragged a few pixels pans it, following `Ctx.PointerX`
  outside the strip. So the request strip (`ui/tabstrip`) reorders by left
  drag only while it fits (`ScrollState.Overflowing`); the middle button always reorders. The pane
  tab strips (`ScrollTabs`) use it too.
- **Tooltips.** `view.Tooltip(text)` on any element; `view.Draw` records the innermost hovered tip
  in `Ctx.TipText`, and `widget.TooltipLayer`, mounted last in the window's Stack, shows it after a
  rest. While a tip waits the app keeps drawing (`TooltipState.Waiting`). Their look is in `docs/ui-guidelines.md`, Widgets.
- **Icons** (look and sources: `docs/ui-guidelines.md`, Icons). The SVG subset is in `svg.go`; `RegisterIcons(fs)`
  adds or replaces icons from a folder; one-color icons are white masks kept by the `core.Ctx` (`Ctx.Mask`, at most 512, dropped whole and
  released when full, and on `SetScale` and `SetTheme`) and tinted with `DrawMask`; icons with token
  paints are drawn as `render.Path`s every frame. The package keeps no GPU cache.
- **Images.** `widget.Image` takes a `render.Image` and draws it scaled to fit with
  `render.FilterLinear`; a nil picture, also a nil pointer in the interface, measures 0x0.
- **Sharp edges.** `Ctx.Fill`, `Outline`, `HLine` and `VLine` snap each logical edge to device
  pixels (`Ctx.snap`), so neighbours share an edge, and draw lines `Ctx.LineWidth()` thick. Rounded
  fills and outlines (`FillStyled`, `OutlineStyled`) snap the same way and are one canvas call,
  which `ebitenrender` draws from cached corner masks. `Ctx.Stats` counts those calls
  (`MaskFills`, `RingFills`) and the real measurements; `BenchmarkDrawStats` in
  `internal/ui/window` reports them. `RoundT`, `RoundB` and `RoundBL` shape both the element's
  background and its hover fill (`HoverBg`).
- **Focus ring.** `Ctx.FocusRing` is the one call that draws it, for `view` and `widget` alike:
  `focusRingW` thick in `AccentLine` with a one-pixel `AccentText` line against its inner edge,
  just inside the control, so no clip cuts it and the draw reach stays as it is. `view` insets it
  past an outline or tab edges in the ring's color, on the element the ring is on (`El.ringInset`).
- **Select.** `widget.Select` is the closed control and `widget.SelectList` the overlay the app
  mounts in the root `Stack`, as with the popup menu. `SelectState` is the focus identity of the
  control, and only the frame's owner opens it from the keyboard. `Update` writes the control's rect,
  under which `view.FloatBelow` hangs the list, and scrolls; building the list writes nothing.
  While open, the list keeps the search field focused, so a click beside it does not give the keys
  away; `Close` hands them back to the control. A Space that opened the list is not typed into the
  search by its repeats (`selectOpened.bySpace`, `selectListB.PreUpdate`). With
  `SelectState.NoSearch` (for a short fixed list) the list mounts no field and the keyboard is the
  list's own: `selectListB` is `view.Focusable` only then, its target the unexported
  `SelectState.list` (a `view.FocusState`), which the opening frame names as `Ctx.FocusOwner`
  as it names the search field otherwise, and `Close` blurs. Typed text does nothing, and the list
  is just the padded rows, with no "No matches" row. The closed control draws its label in the
  `Color` its caller gives it, which `Select` copies to the label, since `Color` does not reach
  children.
- **Selection looks.** A selected `ListRow` is a `Custom` behavior (`selectedRowB`), since the bar
  down its edge is drawn over an `AccentSoft` fill. A selected `SegmentChip` is a `Button` with a
  `Bg` and a `Border` set on it (`selectedSegment`), never the `primary` style: a view has one
  primary action.
- **Field face.** `Field` draws, measures and hit-tests in the face the element's text options
  choose (`El.Face`, `Ctx.CursorAtFace`), so `Mono()` is the option for code-like text and no new
  name is added.
- **Caret blink** is on by default: `Ctx.Caret` (`core.Caret`: a shape, block, bar or
  underline, and `Steady`) is zero for a blinking block. A steady caret is always visible and
  `Ctx.CaretReads` does not move; it moves only while blinking. The blink follows the clock
  (`Ctx.CaretVisible`), not ticks, so its rate holds when the idle app drops from 60 to 30 updates,
  and it starts over on `RestartCaret`. `Field` and `Area` call it themselves at the end of their
  `Update` (`TextField.settleCaret`) when the caret is shown and was not at their last one, its
  cursor differs from then (so a move by the app or a `TextMenu` counts), or the input pressed in
  the text or typed or edited (`editInput`, plus Enter and Tab in an `Area`), even if nothing
  changed. `TextField.caretSeen` holds the cursor + 1 of a focused last `Update`, else 0; the + 1
  keeps the zero value meaning not shown, so a `TextField` literal restarts too. It is written on
  every way out of `Update`, after the handlers and clamps (else an `OnChange` that rewrites the
  text looks like a move a tick later), and `SetFocus(false)` zeroes it, since a field that left
  the tree is blurred without an `Update`. Tab moves the focus after the fields had their input, so
  the field it reaches restarts one tick later. The reasons not to do it in `view` or from
  `Input.RestartsCaret` are in `widget/caret.go`; an app calls `RestartCaret` when it turns
  `Steady` off or for its own caret. `engine.MinFPS` (10) draws at least
  every 100 ms, so a phase change shows. A shape that names none draws as the block, at the one
  lookup of the widget's shape table (`styleOf`).
- **Width cache.** `Ctx.Width` remembers a measured string by face (font source and size) and text (up to
  4096 entries, then the map is dropped); `SetScale`, `SetTheme` and `SetFonts` clear it. An
  element's own font makes a new face value each call, so the key is what the face is made of,
  not its address. `DrawStats.Widths` counts real measurements only. `Ctx.Advance` (the exact advance
  of one mono character) is cached the same way by face (`faceKey`, cleared in the same three
  places; `DrawStats.Advances` counts real measurements).
- **CodeView layout cache.** The runes of every line, the digit count of the widest line number and
  the wrap layout are kept between calls
  (`codeview_cache.go`), so an Update or Draw with nothing changed costs no allocation per line (a
  40k-line body went from 6-18 ms to under 0.1 ms per Update). The layout is rebuilt when the
  lines (`SetLines`, or `Lines` reassigned), the folded lines, the wrap width or the font advance
  change. Spans or `Num` edited in place without `SetLines` are not seen. Update and Draw build
  one geometry and one content width per call and pass them down. A Draw cuts the spans of a
  wrapped row into substrings of the line's text in a buffer the view reuses, so a row costs no
  allocation of its own; what a frame still allocates is inside Ebitengine's draw queue.
- **Monospace columns.** `CodeView` and `TextArea` share `monoGrid`, which places columns by the
  exact advance so the caret, selection, matches and clicks stay on the text. A tab advances to
  the next stop of `core.TabStop` columns along its line (`core.ColumnAfter`); the wrap layout keeps
  each row's start column, so drawing, the caret, selection, matches, clicks, wrapping and the
  horizontal extent all count it the same way, and a fold's extent is measured in the same
  tab-expanded columns. The text keeps the real tab (display only).

## examples/showcase: every widget in one window

`go run ./examples/showcase -renderer=ebiten` (wgpu is the default: it is the renderer that rests when nothing is new). F3 shows the frame time and `core.DrawStats`. The
wgpu renderer is in the same binary (`go run ./examples/showcase -renderer=wgpu`), which links both renderers, and in
`examples/showcase/wgpu` (`CGO_ENABLED=0 go run ./examples/showcase/wgpu`), which has it alone,
without cgo and without Ebitengine (`make deps-check`). `-wgpu-lib` names wgpu-native, by default
`UITOOLKIT_WGPU_LIB`, then the pinned release, downloaded once into the user's data directory. Its packages:

- **`internal/shell`** is what the two programs share and imports no renderer: the type of a row of
  the `renderers` table (`Renderer`: a name and how to open a `Backend` of device, input, a
  `window.Runner` and golden tolerances, given the one `WindowConfig` every row opens), the flags (`Main`), `host` and the golden shots (`Shots`,
  `Shot.Render`). `host` is the `render.Host`: the canvas is the window in device pixels and the
  context's scale is the display factor times the chosen step.
- **`internal/wgpubackend`** opens the wgpu backend, `wgpuwindow.New(config, LibraryPath(library))`, as the
  backend's `Window`, and holds its table of tolerances.
- **`internal/inputparity`** is a test alone, for Linux (`TestWindowInputMatchesEbiten`): one script
  of XTEST events (every keycode, taps within a tick, holds, modifiers let go in the tick of a key,
  buttons 1 to 7, drags out of the window, the focus going with keys held) is played into a window
  of each renderer, each in a process of its own, from inside the host's `Update`. A pointer move
  after each thing done says its events have arrived. The two compare at scale 1, step by step, keys
  by `render.Key`: which keys went down and what was down on the first tick of each, what stayed
  down, the characters typed exactly, buttons, wheel and pointer; not the tick on which events land.
  Within each window, every tick, a duration starts at 1 and grows by 1. The server's key repeat is
  off, or the characters would depend on timing. It has its own XTEST binding: that of
  `backend/wgpu` is internal to that module.
  - **It runs on a private X server only.** The script presses every key there is, the power, sleep
    and lock keys among them, and clicks and drags. `openServer`, the one way to the calls that send
    them, refuses unless `UITOOLKIT_PARITY_DISPLAY` names the display of `DISPLAY` and the root
    window shows no window manager: no client holds its `SubstructureRedirect`, which any window
    manager takes, an XWayland compositor too, and it has no `_NET_SUPPORTING_WM_CHECK`. Only the
    Makefile sets the variable, to the display of an `xvfb-run -a` it starts for this test, so
    `make check` on a desktop does not send the script to it. Without the variable the test skips; with
    it, only a missing wgpu-native may still skip it, and not in required mode.

- **`sections`** is the whole UI and imports no renderer (`TestSectionsImportNoEbiten`), so it runs
  on a fake device. `Showcase` is the state: indexes into the tables `Sections` and
  `ScaleSteps`, the theming preferences, the live theme text, and one struct of named widget states
  that outlives a section switch, and the chosen `core.Caret` (controls in the text section),
  which `Update` and `Draw` put on the context; the showcase restarts the blink only when it is
  turned back on, the text widgets doing the rest. Nothing is saved. `Select` closes the popup
  menu and the dialog,
  since the menu lives in `core.Ctx` and would cover the next section.
- **Pages.** Each `Sections` row builds its page with the Go DSL of `view` and `widget`
  (`Section.Build`); the pinned dumps in `sections/testdata/dump` are the check. A popup menu is
  opened in Go (`widget.OpenMenu`).
- **Layers.** Over the section lie, in this order, the dialog, the toasts and the popup menu, then
  the tooltip. At most one dialog is open: `Showcase.dialog` is a `dialogKind` enum (none, message,
  parts, resizable), `dialogViews` holds its builder by kind. Escape
  closes the menu first, then the dialog; a click outside leaves a dialog open, as the toolkit's
  dialogs do. The toasts are a `widget.ToastStack` that `Update` prunes by the showcase's clock;
  they outlive a section switch and Escape. `widget.Toasts` places itself by the window size (a `gutter` off the right edge), so
  `View` and `layers` take it as arguments and the layers are direct children of the window's
  `Stack`. A resizable element's size is derived (the state's, else the default) once in Go, for
  the element and the size text.
- **Live theme.** The editor's text is a theme file laid over the chosen theme, after contrast.
  A text that cannot be read, or is over 64 KiB, shows the error and keeps the theme in effect;
  a change of theme or contrast then shows the new theme without the edit. Parsing is
  `theming.ParseTheme`, which has its fuzz target. Trailing data and `null` are errors, and an
  edit keeps the corner choice.
- **Frame diff (`shell/framediff.go`).** The host is drawn at every tick, and `host.Draw` returns false
  when the frame equals the last one it reported as new, so the renderer keeps what it has and the
  frame rate (`render.Graphics.FPS`: frames the host drew, not presents or refreshes) falls when the
  screen is still. `diffCanvas` forwards every call to the real canvas and notes it as a comparable `op`
  (clip, box, numbers, colors, face, text, image stamp, a copy of the path's segments); the frame is the
  slice of ops and the size of the canvas, compared op by op with no hash, as a collision would leave the
  screen out of date. `stampedDevice` (wrapped around the renderer's device in `session.runWindow`)
  numbers each image and gives each offscreen a generation that grows with every call that draws on it
  or clears it; an image no wrapper made gets a stamp no other has, so such a frame is always new.
  Comparing the `view.Dump` was rejected: it does not show hover, the caret phase, custom drawing,
  resolved colors or offscreen content. Access pattern: append in call order, one compare in the same
  order; revisit if the compare shows in a profile or a frame passes 100000 ops. The shots clear their
  screen each tick and call `forget`. The F3 overlay samples the frame time once a second (a number
  that changed at every frame would make every frame new) and shows the rate of the last system report.
  The wgpu window still acquires and presents at every refresh; with the frame not new it composites
  the kept UI layer, so only the UI pass is saved. Ebitengine counts the same through
  `(*ebitenrender.Window).ReadGraphics` (the package function keeps `ebiten.ActualFPS`).
- **Idle turns (`shell.host` as a `render.Scheduler`).** `NextFrame` says "now" while the input last
  changed or a frame was last new less than `settleFor` (2s) ago, so a delay that counts ticks (the
  tooltip's) still runs on every tick, and `lastUpdate + idleEvery` (100ms) after that: an idle
  window runs Update and Layout ten times a second instead of sixty, and draws nothing new. Input, a
  resize and a wake run a turn at once whatever it says. A change that comes by itself (caret blink,
  toast expiry, a finished read) shows up to 100ms late. Measured on lavapipe under Xvfb, the idle
  showcase went from 499 to 45 CPU ticks in 5s (one core to 9%). Ebitengine honors `Scheduler` by its mode: while the host wants the next tick it runs
  at the refresh rate (`FPSModeVsyncOn`); when it wants its next turn later, or never, `game.pace` puts it
  in `FPSModeVsyncOffMinimum` (deprecated in Ebitengine, which runs a frame only for an input or a
  `ScheduleFrame`), schedules a frame at the host's time with `time.AfterFunc`, and `Wake` schedules one at
  once. A frame with no tick or resize before it draws nothing, and `WantsDraw` false skips the draw of a
  tick. Idle CPU on lavapipe under Xvfb: 1958 ticks in 5s without it, 4 with it. The wgpu window skips
  the acquire and the present when `WantsDraw` is false (5 ticks). The exact alternative, `Ctx.RequestFrame(at)` from each timed widget, was
  not chosen (user, 2026-12-02).
- **Renderers.** Each program holds its `renderers` table. `examples/showcase` always has both
  rows. `Renderer.Missing` (a reason, and no `Open`) stays for a program that lacks a row; the
  System page shows it under a chip that does nothing.
- **System page and switching renderers.** The last section, `system`, holds a "Drawn by" row of
  chips (one per renderer row) and the report of `desktop/systeminfo` (Rendering with a GPU row
  when the renderer names its adapter, Display, System) plus a Desktop section (key repeat delay and
  interval, display scale). `sections.Host` is what the program tells the page (`SetHost`): the
  choices, the active one, `ReadSystem` and `OnSwitch`; `Update` reads the report at most once a
  second (`systemRefresh`) and only while the page shows. `shell.session` owns the windows: a click
  on a chip stores the row and closes the window; after `Run` returns the next backend is opened
  (never two windows) over the same `Showcase`, so theme, scale and typed text stay. Ebitengine
  runs one game per process (`RunsOncePerProcess`): wgpu to Ebitengine works in process while
  Ebitengine has not run; once it has, its chip says "restarts the showcase" and choosing it
  starts the program again (`os.Executable` with the arguments but `-renderer` replaced, so
  `-wgpu-lib` stays; stdio inherited; the old process waits and exits with its status), and what
  the showcase held is lost. If opening the next renderer fails (no library), the program ends with
  that error. Key repeat is read once in a goroutine from the start (it can take seconds; the page
  says "reading"). The shots give the page a fixed `Host`, so its golden is the same on every
  machine. macOS: the switch is enabled and has not been run there.
- **Pinned output.** `sections/testdata/dump` holds a `view.Dump` per section and
  `testdata/golden` the screenshots (`go test ./examples/showcase/... -update` rewrites both; look at
  every changed PNG). Goldens are every section in each of its poses in the dark theme, theming in
  light and high contrast, and typography on a scale-2 display; Ebitengine's tolerance is zero.
  They need the run loop, so the package has its own sandboxed `TestMain`. A failing shot writes
  `testdata/failed/` (ignored by git).
- **The goldens on wgpu.** The goldens are Ebitengine's alone: the tests of `examples/showcase/wgpu`
  hold the wgpu renderer to them and cannot rewrite them. They draw each shot on an offscreen of a
  window that is never shown (it needs a display; `TestMain` serves the main thread, as macOS
  asks). The table of `wgpubackend` has a limit for every shot (the `system` one measured on
  lavapipe alone, not yet approved), whose measurement and causes its doc
  comment records (`TestEveryShotHasAWgpuTolerance`; the limits change only with the user's
  approval). The limits count pixels anywhere, so
  `TestShowcaseDiffersOnlyOnRoundedPathAndTextOps` also holds where a pixel beyond the noise floor
  may be, and logs under `-v` how many each class took in each shot. Text may be one step further
  than the floor. Any other such pixel is on an edge in the picture and in the golden alike, so no
  inside of a shape may differ, and is: within a pixel of a straight edge of a rounded shape or
  within 1.5 pixels of the arc of a corner it rounds; in the box of a path, drawn directly or into
  a mask that is then drawn (the icons); or in a picture drawn below half its size, where
  Ebitengine uses mipmaps and the renderer does not. It reads the calls of the very draw that made
  the pixels, through a device that records them and forwards them to the renderer.
  `TestTheClassCheckRefusesAFault` draws seven frames wrong and has the check fail each. An edge
  in both pictures is a loose test of place: a picture a third or a sixth of its size drawn one
  pixel off fails it on only 20 and 3 pixels (the limits of the shot count the rest).
  On Linux the tests let the Vulkan loader load Mesa's software driver alone
  (`VK_LOADER_DRIVERS_SELECT`, loader 1.3.234 or later), which the limits are measured on: a
  window takes the adapter wgpu-native prefers, a GPU where there is one. A process allowed no
  driver must open no window, so a loader that ignores the variable fails the tests
  (`TestTheGoldensDrawOnTheSoftwareDriver`). `make wgpu-test` runs these without cgo; the race run of `./examples/...` skips them.
  `make test` also runs, with cgo, the test of the tagged binary's row and, on Linux in an
  `xvfb-run` of its own, the parity test.

## examples/wgpu-embed: the toolkit in another wgpu program

A program with a binding of wgpu-native of its own (purego, `binding.go`; the renderer's is
internal), built with `CGO_ENABLED=0` and without Ebitengine (`make deps-check`). It has no window:
it draws a turning triangle into a texture and, each frame, the UI over it (`app.frame`), and writes
the last frame to `-out`. One `Device` shows both targets in the one picture: the UI is drawn into a
texture of the program (`TextureTarget`), which a pass of the program samples over the left half of
the view, and `ViewTarget{Viewport: rightHalf}` lays the kept UI over the right half (`End(false)`).
`uiInput` is the pointer translation a viewport asks for. `-frames` is how many, `-lib` the library (by default
`UITOOLKIT_WGPU_LIB`, then `wgpurender.ResolveLibrary`: the installed or downloaded release). Its `program` is a `render.Host` that draws the
first frame and every tenth one. Pixel tests check it, not a golden, which the reference renderer
could not draw; `make wgpu-test` runs them with the library, and the race run of `./examples/...`
skips them.

## examples/wgpu-window: a UI in a wgpu window

The smallest `render.Host` in `backend/wgpu/window`: a focused text field, a button and its click
count, built with `CGO_ENABLED=0` and without Ebitengine (`make deps-check`). `-wgpu-lib` is the
library (by default `UITOOLKIT_WGPU_LIB`, then the installed or downloaded release). Held keys repeat with the
timing of `desktop/keyrepeat`. It draws no icons: their masks are offscreens of `core.Ctx`, which it
cannot release before the window releases the device. Closing the window ends `Run`.

## Modules and releases

The repo holds four modules; `go.work` (committed, for development only: consumers ignore it) joins them.

| Module | Path | Tag |
|---|---|---|
| toolkit (root) | `github.com/gascoigne-ai/uitoolkit` | `vX.Y.Z` |
| Ebitengine renderer | `github.com/gascoigne-ai/uitoolkit/backend/ebiten` | `backend/ebiten/vX.Y.Z` |
| wgpu renderer | `github.com/gascoigne-ai/uitoolkit/backend/wgpu` | `backend/wgpu/vX.Y.Z` |
| examples | `github.com/gascoigne-ai/uitoolkit/examples` | none |

- **Root stands alone.** It never requires a renderer or a GPU library; `make deps-check` and the CI job `deps`
  run `go list -deps -test ./...` with `GOWORK=off` and fail on `hajimehoshi` or `wgpu`, check `go mod tidy -diff`
  and build with `CGO_ENABLED=0`. Root checks run with `GOWORK=off`; the other modules run in the workspace.
- **Release order.** Tag the root first, then bump the `require` of the root in `backend/ebiten/go.mod` (and
  in `examples/go.mod`) to that tag, then tag the renderer.
- **Before the first tag.** The renderers and the examples require the toolkit (and the examples both renderers) at
  `v0.0.0-00010101000000-000000000000`, and `go.work` replaces exactly that version with the local directory,
  which Go needs even in workspace mode. So they build only inside the workspace, and `go mod tidy` for them
  needs a temporary `replace`. Replacing those requires with real tags and dropping the `replace` lines of
  `go.work` is part of the first release.
