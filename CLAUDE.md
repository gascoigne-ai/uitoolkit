# uitoolkit

Go GUI toolkit: view tree with flex layout, widgets, templates (`markup`), JSON themes, desktop helpers. Extracted from gascoigne-workshop. Draws with Ebitengine today; the roadmap in `.harness/tasks/` splits it into a renderer-agnostic toolkit and separate renderer modules (Ebitengine, wgpu without CGO).

- The check command is `make check` (needs a display, or `xvfb-run -a make check`).
- Start with `.harness/overview.md`. Detail per area is in `.harness/architecture/toolkit.md`; the look is in `.harness/style.md`. The why of a choice goes in the doc comment of the code it shapes.
- Shared harness is the submodule `.harness/common` (`git submodule update --init` after a clone).
- Task loop: `/task-loop` (skill in common; tasks in `.harness/tasks/`).
- Tests and checks run with a temp `HOME` and `XDG_*` dirs, never the real ones.


- Layers (this repo's root is the toolkit): `core` imports only `render` of this module (its tests may also use `internal/rendertest` and `internal/text`), `view` only `core` and `render`, `widget` only `core`, `view` and `render`, `theming` only `core`, `desktop` nothing of this module except `desktop/systeminfo`, which imports `render`; `engine` only `core` and `render`; `markup` only those, `view` and `widget`; `render` imports nothing of this module; `internal/rendertest` only `render`; `window` only `render`; `internal/text` only `render`, go-text/typesetting and `x/image/math/fixed`; `backend/ebiten` (its own module, package `ebitenrender`) imports only `render` and `window` of this module; `backend/wgpu` (its own module, package `wgpurender`) imports only `render` and `internal/text` of this module (its root also its own `internal/install`; its tests also `internal/rendertest`; its `internal/webgpu` nothing of this module, only the standard library and purego; its `internal/install` nothing of this module, only the standard library; its `window` (package `wgpuwindow`) imports only `render` and `window` of the toolkit, plus its module's root, `internal/install`, `internal/webgpu`, `window/internal/x11` and `window/internal/cocoa` (its tests also `internal/webgputest`, `window/internal/x11test` and `window/internal/cocoatest`), `window/internal/x11`, `x11test` and `cocoatest` only the standard library and purego (the tests of `x11` also `x11test`), and `window/internal/cocoa` the same plus `purego/objc` (as may `cocoatest` and the tests of `internal/webgpu`)); `examples` (its own module) may import anything (`examples/wgpu-embed` imports `backend/wgpu` and purego); nothing here imports `internal/*` or `cmd/*` of another project (`backend/wgpu` has its own `internal/`). No package of the root module imports Ebitengine (`go list -deps -test` shows none, tests included); `backend/ebiten` and `examples` do. `go.work` joins the four modules for local work; the root module is checked with `GOWORK=off`.

## Toolkit API rules

Apply when adding or changing anything exported. They exist so that a guess is usually right; a change that needs an exception says so in the doc comment of what breaks the rule and adds it to the exceptions in `.harness/architecture/toolkit.md`.

1. **Sides and axes.** One setting that can differ per side comes as the full family: all sides (`Pad`), an axis (`PadX`, `PadY`) and one side by letter suffix L, T, R, B (`PadL`...). This holds for padding, margin and border (`Border`, `BorderX`, `BorderY`, `BorderL`...). Never `Top`, `Bottom`, `Left` or `Right` words in option names, and never a half family.
2. **Elements and options.** A constructor makes an element (`Row`, `Field`, `Button`); an option sets an attribute of it (`Gap`, `Bg`, `OnClick`). Constructors take their required data positionally and everything else as `opts ...Option`; containers take `items ...Item`. Options may stand anywhere and a later one wins; style puts them first.
3. **Callbacks are options, named `OnX`.** Never a positional `func` parameter (`OnSelect`, `OnSlide`, `OnDismiss`, `OnChange`, `OnEnter`, `OnClick`). A mode and its handler are two options (`Modal()` and `OnDismiss(f)`), not one option with an argument.
4. **Flags take no argument.** `Small()`, `Lighten()`, `Optional()`. Conditions are the caller's `If` for elements and `When(cond, opt)` for options, never a bool parameter of the option (`When(i > 0, Separator(10))`).
5. **One meaning per name.** A name does not mean two things in the toolkit, and a constant does not share a name with an option or a function (`core.GutterOf`, not `core.PadOf`, the name of the option `view.PadOf`; `Ctx.Color`, not `Col`, which is a layout). Same-named tokens and options (`Bg`, `Muted`) are the accepted exception: tokens live in `core` and are always package-qualified.
6. **Suffix by kind.** Icons end in `Icon` (`TrashIcon`). State types that hold what a widget edits are named after the widget (`TextField`, `CodeView`) or end in `State` when the widget has none of its own (`ScrollState`); an element has the same stem as its state (`Field` for `TextField`, `Area` for `TextArea`, `Code` for `CodeView`).
7. **Constructors.** `NewX` returns what the caller stores; one family, one kind of return (all pointers or all values). A `Must` form exists only where the input is source code (`markup.Must`).
8. **One data shape, one type.** Two types with the same fields are one type (`widget.Span` is used by `CodeView` and by `Field`'s segments).
9. **Templates mirror Go.** Every option that can sensibly be written in markup has a template attribute that is its Go name in kebab-case (`BorderT` is `border-t`, `PadX` is `pad-x`); an option without one says why in its doc comment.
10. **A new option or element comes with** a doc comment that starts with its name, a test of what it does, a line in the package doc index (`view` or `widget`), and its row in the template tables where rule 9 applies.
11. **Packages.** `core` holds primitives: tokens, colors and color math, geometry, input, clipboard, fonts and the `Ctx` drawing calls (they take a `render.Canvas`), with no layout and no widget state; `view` is the framework: the element tree, layout, runtime, the generic options and the extension point (`Behavior`, `Custom`); `widget` is every component that has its own drawing, input or state (why: `doc.go`); `desktop` reaches the OS the window runs on (Dock icon, display scale, key repeat, file chooser) and knows nothing of widgets or `core`; `window` is the contract of a renderer's window: options, `Config`, `Runner`; `markup` builds both from templates; `engine`, `widget`, `markup` and `theming` depend downward only.


@.harness/common/rules.md
@.harness/common/commit-style.md
@.harness/common/code-style.md
@.harness/common/architecture-style.md
@.harness/rules.md
