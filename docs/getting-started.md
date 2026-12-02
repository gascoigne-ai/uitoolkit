# Getting started

Depend on the toolkit, then build a first window. For sizes, colors, widgets and keyboard rules read the [interface guidelines](ui-guidelines.md); to pick a renderer read [renderers](renderers.md).

## Depending on it today

The repository holds four Go modules (Go 1.27.4 or newer):

| Module | What it is |
|---|---|
| `github.com/gascoigne-ai/uitoolkit` | the toolkit: `core`, `view`, `widget`, `markup`, `theming`, `engine`, `desktop/*`, `render`. No GPU library, no cgo. |
| `github.com/gascoigne-ai/uitoolkit/backend/ebiten` | the renderer on Ebitengine (package `ebitenrender`) |
| `github.com/gascoigne-ai/uitoolkit/backend/wgpu` | the renderer on wgpu-native, without cgo (packages `wgpurender`, `wgpuwindow`) |
| `github.com/gascoigne-ai/uitoolkit/examples` | the showcase: every widget in one window |

No version is tagged yet. The renderer module requires the toolkit at the placeholder version `v0.0.0-00010101000000-000000000000`, which no proxy serves, so a plain `go get` of the renderer does not resolve. Until the first tag, clone the repository and point your module at the clone:

```
require (
	github.com/gascoigne-ai/uitoolkit v0.0.0-00010101000000-000000000000
	github.com/gascoigne-ai/uitoolkit/backend/ebiten v0.0.0-00010101000000-000000000000
	github.com/hajimehoshi/ebiten/v2 v2.10.5
)

replace github.com/gascoigne-ai/uitoolkit => ../uitoolkit
replace github.com/gascoigne-ai/uitoolkit/backend/ebiten => ../uitoolkit/backend/ebiten
```

Then run `go mod tidy`. Ebitengine needs cgo and, on Linux, the X11 and OpenGL development packages (`libgl1-mesa-dev libxcursor-dev libxi-dev libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev pkg-config` on Debian and Ubuntu).

To see every widget before you start: `go run ./examples/showcase` in the clone; the smallest program is `examples/hello`.

## A minimal app

One window with a form, a button that shows a toast, a message dialog, a popup menu and tooltips. It compiles against the modules above.

```go
package main

import (
	"log"
	"math"
	"time"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/render"
	ebitenrender "github.com/gascoigne-ai/uitoolkit/backend/ebiten"
	"github.com/gascoigne-ai/uitoolkit/theming"
	"github.com/gascoigne-ai/uitoolkit/window"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// app is the whole program state. Widget state (fields, scroll positions,
// the tooltip delay) lives here, because the view is rebuilt every frame.
type app struct {
	ctx     *core.Ctx
	sampler core.Sampler
	catalog *theming.Catalog
	prefs   theming.Prefs

	width, height int // the window in logical pixels

	name     TextField
	tooltip  TooltipState
	toasts   ToastStack
	dialog   *DialogState // nil while closed
	dialogAt MoveState
}

func main() {
	device := ebitenrender.NewDevice()
	catalog := theming.NewCatalog(theming.Builtins())
	prefs := theming.Prefs{Theme: "dark"}
	ctx, err := core.NewCtx(catalog.Theme(prefs), device)
	if err != nil {
		log.Fatal(err)
	}
	a := &app{ctx: ctx, catalog: catalog, prefs: prefs, name: NewTextField("")}
	win := ebitenrender.NewWindow(window.NewConfig(window.Title("Hello"), window.Size(720, 480), window.Resizable()))
	if err := win.Run(a); err != nil {
		log.Fatal(err)
	}
}

// Layout implements render.Host: the canvas is the window in device pixels,
// the view works in logical pixels.
func (a *app) Layout(width, height int, device float64) (int, int) {
	canvasW, canvasH := int(math.Ceil(float64(width)*device)), int(math.Ceil(float64(height)*device))
	_ = a.ctx.SetScale(device) // never fails: the fonts are loaded; multiply by your own interface scale here
	a.width, a.height = int(math.Ceil(float64(canvasW)/device)), int(math.Ceil(float64(canvasH)/device))
	return canvasW, canvasH
}

// Update implements render.Host: one tick of input.
func (a *app) Update() error {
	ctx := a.ctx
	ctx.Tick++
	ctx.In = a.sampler.Sample(ebitenrender.ReadInput(), ctx.Feel()).Scaled(ctx.Scale)
	ctx.Cursor = core.CursorDefault
	a.toasts.Prune(time.Now())
	if ctx.In.Escape { // the toolkit leaves Escape to the app: top layer first
		if MenuOpen(ctx) {
			CloseMenu(ctx)
		} else {
			a.dialog = nil
		}
	}
	PopupMenuKeys(ctx, ctx.In)
	root := a.view()
	Layout(ctx, root, a.width, a.height)
	Update(ctx, root)
	return nil
}

// Draw implements render.Host: build, lay out and paint the same tree.
func (a *app) Draw(screen render.Canvas) bool {
	root := a.view()
	Layout(a.ctx, root, a.width, a.height)
	Draw(a.ctx, root, screen)
	return true
}

// Cursor implements render.Host.
func (a *app) Cursor() render.Cursor { return a.ctx.Cursor }

// view is the window: the content, then the layers over it, top last.
func (a *app) view() Node {
	var dialog Node // Go evaluates If's argument even when false: build it only when open
	if a.dialog != nil {
		dialog = MessageDialog(a.dialog, Moved(&a.dialogAt), OnDismiss(func() { a.dialog = nil }))
	}
	return Stack(
		a.content(),
		dialog,
		Toasts(&a.toasts, a.width, a.height, 0),
		PopupMenuLayer(a.ctx),
		TooltipLayer(&a.tooltip),
	)
}

func (a *app) content() Node {
	return Col(Bg(core.Bg),
		Toolbar(
			Caption("Hello"),
			Spacer(),
			IconButton(GearIcon(), WOf(core.IconBtnOf), HOf(core.CompactOf), Tooltip("Theme"),
				OnClickAt(func(posX, posY int) { a.themeMenu(posX, posY) })),
		),
		Col(Grow(1), PadOf(core.GutterOf), GapOf(core.LooseGapOf),
			FormRow("Name", 80,
				Field(&a.name, Grow(1), Bg(core.Sunken), Placeholder("Your name"), OnEnter(a.greet), TextMenu(&a.name)),
			),
			Row(HOf(core.RowOf), GapOf(core.TightGapOf),
				Spacer(),
				Button("Ask", HOf(core.RowOf), OnClick(a.ask)),
				PrimaryButton("Greet", HOf(core.RowOf), OnClick(a.greet)),
			),
		),
	)
}

func (a *app) greet() {
	a.toasts.Show("Hello, "+a.name.Text, ToastInfo, time.Now(), a.ctx.Feel())
}

func (a *app) ask() {
	a.dialog = &DialogState{
		Title: "Clear the name?",
		Body:  "The field goes back to empty.",
		Buttons: []DialogButton{
			{Label: "Cancel", Run: func() { a.dialog = nil }},
			{Label: "Clear", Primary: true, Run: func() { a.name = NewTextField(""); a.dialog = nil }},
		},
	}
}

func (a *app) themeMenu(posX, posY int) {
	var items []MenuItem
	for _, choice := range a.catalog.All() {
		id := choice.ID
		items = append(items, MenuItem{Label: choice.Label, Run: func() {
			a.prefs.Theme = id
			_ = a.ctx.SetTheme(a.catalog.Theme(a.prefs)) // never fails: the fonts are loaded
		}})
	}
	OpenMenu(a.ctx, posX, posY, items)
}
```

What each part is for:

- **Frame loop.** `Window.Run` calls the `render.Host` methods: `Layout` on resize and scale change, `Update` once a tick (60 a second by default), `Draw` once a frame. Every `Update` and every `Draw` builds the tree again, lays it out and then updates or paints it. The tree is a pure function of the app state: there is no diffing and no retained widget object.
- **Input.** `core.Sampler.Sample` turns the renderer's report into `core.Input` and counts double and triple clicks, by the theme's [feel](ui-guidelines.md#feel) (`ctx.Feel()`). `Scaled` brings the pointer into logical pixels. Set `Sampler.Repeat` (a `core.Repeat`) from `desktop/keyrepeat` to repeat held keys at the desktop's speed, which then wins over the theme's.
- **Caret.** The zero `ctx.Caret` is a blinking block. `Field` and `Area` restart the blink when the user types, moves the caret or focuses them; call `ctx.RestartCaret()` only when you turn `Caret.Steady` off, or for a caret you draw yourself.
- **Cursor.** Widgets ask for a cursor shape in `ctx.Cursor` during `Update`. Reset it to `core.CursorDefault` at the start of each tick; `Window.Run` shows what `Host.Cursor` returns.
- **Layers.** The root is a `Stack`: content first, then the dialog, the toasts, the popup menu and the tooltip layer last. See [Layers](ui-guidelines.md#layers).
- **Theme.** `theming.Catalog.Theme(prefs)` turns preferences into a `core.Theme`; `ctx.SetTheme` applies it.
- **Pacing.** The sample draws every frame. To save power, package `engine` decides when a frame must be drawn (`MustDraw`, at least `MinFPS` 10 frames a second, so the caret's phase still shows) and how fast to update (`Pacer`: 60 ticks a second, 30 after 60 idle ticks). Applying the rate and returning false from `Draw` is the app's job.

