package sections

import (
	"image"

	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// Sizes and texts of the overlays section.
const (
	dropPanelH  = 120
	overlayBtnW = 140
	settingsTip = "Settings (Ctrl+,)"
	hoverTip    = "A tooltip shows after the pointer rests"
	dropHint    = "Right-click here for a menu"
)

var overlaysPoses = []Pose{
	{Name: "menu", Apply: func(s *Showcase, ctx *core.Ctx) image.Point {
		if s.widgets.menuButton == nil {
			return OffCanvas
		}
		anchor := s.widgets.menuButton.Rect()
		s.openMenu(ctx, anchor.X, anchor.Y+anchor.H+ctx.Sizes.NearGap)
		return OffCanvas
	}},
	{Name: "tooltip", Apply: func(s *Showcase, _ *core.Ctx) image.Point {
		if s.widgets.tooltipAnchor == nil {
			return OffCanvas
		}
		anchor := s.widgets.tooltipAnchor.Rect()
		return image.Pt(anchor.X+anchor.W/2, anchor.Y+anchor.H/2)
	}},
	{Name: "dialog", Apply: func(s *Showcase, _ *core.Ctx) image.Point {
		s.openDialog()
		return OffCanvas
	}},
	{Name: "panel", Apply: func(s *Showcase, _ *core.Ctx) image.Point {
		s.openPanel()
		return OffCanvas
	}},
	{Name: "resizable", Apply: func(s *Showcase, _ *core.Ctx) image.Point {
		s.openSized()
		return OffCanvas
	}},
	{Name: "toasts", Apply: func(s *Showcase, ctx *core.Ctx) image.Point {
		s.postToast(ctx, infoToast, ToastInfo)
		s.postToast(ctx, errorToast, ToastError)
		return OffCanvas
	}},
}

// openMenu opens the demo popup menu at posX, posY.
func (s *Showcase) openMenu(ctx *core.Ctx, posX, posY int) {
	pick := func(label string) func() { return func() { s.widgets.lastPick = label } }
	OpenMenu(ctx, posX, posY, []MenuItem{
		{Label: "New file", Icon: "plus", Shortcut: "Ctrl+N", Run: pick("New file")},
		{Label: "Copy path", Icon: "copy", Shortcut: "Ctrl+C", Run: pick("Copy path")},
		{Label: "Rename", Icon: "pencil", Run: pick("Rename")},
		{Separator: true},
		{Label: "Export", Icon: "save", Hint: "Writes the project\nto a single file", Run: pick("Export")},
		{Label: "Unavailable", Disabled: true},
		{Separator: true},
		{Label: "Delete...", Icon: "trash", Run: s.openDialog},
	})
}

func menuGo(_ *Showcase, ctx *core.Ctx) Node { return PopupMenuLayer(ctx) }

func overlaysGo(s *Showcase, ctx *core.Ctx) Node {
	state := &s.widgets
	state.menuButton = PrimaryButton("Open menu", W(overlayBtnW), OnClickAt(func(posX, posY int) { s.openMenu(ctx, posX, posY) }))
	state.tooltipAnchor = Button("Hover me", W(overlayBtnW), Tooltip(hoverTip))
	return Scroll(&state.overlaysPage, PadOf(core.GutterOf), GapOf(core.GutterOf),
		Caption("Popup menus"),
		Row(HOf(core.RowOf), GapOf(core.LooseGapOf), state.menuButton, Text("Last pick: "+state.lastPick, Muted())),
		Row(H(dropPanelH), Bg(core.Sunken), Control("table"), OnRightClick(func(posX, posY int) { s.openMenu(ctx, posX, posY) }),
			Text(dropHint, Muted(), TextCenter(), Grow(1)),
		),
		Caption("Tooltips"),
		Row(HOf(core.RowOf), GapOf(core.LooseGapOf),
			state.tooltipAnchor,
			IconButton(Icon("gear", Grow(1)), WOf(core.IconBtnOf), Tooltip(settingsTip)),
		),
		Caption("Modal dialog"),
		Row(HOf(core.RowOf), GapOf(core.LooseGapOf),
			Button("Open dialog", W(overlayBtnW), OnClick(s.openDialog)),
			Text("Last answer: "+state.lastAnswer, Muted()),
		),
		Caption("Dialog parts"),
		Row(HOf(core.RowOf), Button("Open preferences", W(overlayBtnW), OnClick(s.openPanel))),
		Caption("Resizable dialog"),
		Row(HOf(core.RowOf), GapOf(core.LooseGapOf),
			Button("Open resizable", W(overlayBtnW), OnClick(s.openSized)),
			Text(s.sizedText(), Muted()),
		),
		Caption("Toasts"),
		Row(HOf(core.RowOf), GapOf(core.LooseGapOf),
			Button("Info toast", W(overlayBtnW), OnClick(func() { s.postToast(ctx, infoToast, ToastInfo) })),
			Button("Error toast", W(overlayBtnW), OnClick(func() { s.postToast(ctx, errorToast, ToastError) })),
			Text(s.toastCount(), Muted()),
		),
	)
}
