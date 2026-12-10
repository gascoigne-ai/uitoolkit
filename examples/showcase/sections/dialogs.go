package sections

import (
	"cmp"
	"fmt"

	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// Sizes of the resizable dialog; sizedW by sizedH is its default.
const (
	sizedW, sizedH       = 480, 320
	sizedMinW, sizedMinH = 360, 240
	sizedMaxW, sizedMaxH = 800, 560
	sizedNoteCount       = 16
)

// Texts of the dialogs and the toasts.
const (
	dialogRemark    = "The dialog is modal. Drag it by its title bar."
	panelTitle      = "Preferences"
	panelSubtitle   = "Editor"
	panelSearchHint = "Search preferences"
	sizedTitle      = "Resizable dialog"
	infoToast       = "Settings saved"
	errorToast      = "Export failed"
)

// dialogKind is which dialog is open.
type dialogKind int

// The dialogs of the showcase.
const (
	noDialog      dialogKind = iota
	messageDialog            // a widget.MessageDialog
	panelDialog              // a widget.Dialog put together from its parts
	sizedDialog              // a widget.ResizableDialog
)

// dialogViews build the dialogs by kind; noDialog has none. A new dialog is a
// new kind and a new row.
var dialogViews = [...]builder{
	messageDialog: messageDialogGo,
	panelDialog:   panelDialogGo,
	sizedDialog:   sizedDialogGo,
}

// showDialog opens the dialog of one kind, centered.
func (s *Showcase) showDialog(kind dialogKind) {
	s.widgets.dialogMove = MoveState{}
	s.dialog = kind
}

func (s *Showcase) dismissDialog() { s.dialog = noDialog }

// openDialog asks before the pretend delete.
func (s *Showcase) openDialog() {
	s.widgets.confirm = NewTextField("")
	s.widgets.confirm.Focused = true
	answer := func(said string) func() {
		return func() {
			s.widgets.lastAnswer = said
			s.dismissDialog()
		}
	}
	s.widgets.message = DialogState{
		Title: "Delete project?",
		Body:  "This cannot be undone.\nType the project name to confirm.",
		Input: &s.widgets.confirm,
		Buttons: []DialogButton{
			{Label: "Cancel", Run: answer("cancelled")},
			{Label: "Delete", Primary: true, Run: answer("deleted")},
		},
	}
	s.showDialog(messageDialog)
}

// openPanel shows the dialog made of parts.
func (s *Showcase) openPanel() { s.showDialog(panelDialog) }

// openSized shows the resizable dialog.
func (s *Showcase) openSized() { s.showDialog(sizedDialog) }

func messageDialogGo(s *Showcase, _ *core.Ctx) Node {
	return MessageDialog(&s.widgets.message, Text(dialogRemark, Small(), Muted()), OnDismiss(s.dismissDialog), Moved(&s.widgets.dialogMove))
}

func (s *Showcase) panelScopeChoices() []choice {
	var choices []choice
	for index, label := range []string{"All", "Modified"} {
		choices = append(choices, choice{Label: label, Selected: s.widgets.panelScope == index, Pick: func() { s.widgets.panelScope = index }})
	}
	return choices
}

func panelDialogGo(s *Showcase, _ *core.Ctx) Node {
	state := &s.widgets
	return Dialog(WOf(core.DialogWOf), OnDismiss(s.dismissDialog), Moved(&state.dialogMove),
		DialogTitle(panelTitle, OnDismiss(s.dismissDialog), DialogSubtitle(panelSubtitle)),
		DialogToolbar(
			Field(&state.panelSearch, HOf(core.RowOf), Grow(1), Bg(core.Sunken), Placeholder(panelSearchHint)),
			For(s.panelScopeChoices(), func(_ int, entry choice) Node {
				return SegmentChip(entry.Label, entry.Selected, HOf(core.RowOf), OnClick(entry.Pick))
			}),
		),
		Col(PadOf(core.DialogPadOf), GapOf(core.GutterOf),
			CheckRow(state.wrapLines, OnClick(flip(&state.wrapLines)), AlignItems(AlignCenter), Text("Wrap long lines")),
			CheckRow(state.showHidden, OnClick(flip(&state.showHidden)), AlignItems(AlignCenter), Text("Show hidden files")),
			CheckRow(state.autosave, OnClick(flip(&state.autosave)), AlignItems(AlignCenter), Text("Save automatically")),
		),
	)
}

// sizedSize is the size of the resizable dialog: the one the user gave it,
// else the default.
func (s *Showcase) sizedSize() (width, height int) {
	return cmp.Or(s.widgets.sized.W, sizedW), cmp.Or(s.widgets.sized.H, sizedH)
}

func (s *Showcase) sizedText() string {
	width, height := s.sizedSize()
	text := fmt.Sprintf("Size: %d × %d", width, height)
	if s.widgets.sized.W == 0 {
		text += " (default)"
	}
	return text
}

func sizedNotes() []string {
	notes := []string{"Drag an edge or a corner.", "A double click on an edge restores the default size."}
	for row := range sizedNoteCount {
		notes = append(notes, fmt.Sprintf("Row %d of a body that scrolls", row+1))
	}
	return notes
}

func sizedDialogGo(s *Showcase, _ *core.Ctx) Node {
	state := &s.widgets
	width, height := s.sizedSize()
	return ResizableDialog(&state.sized, sizedMinW, sizedMinH, sizedMaxW, sizedMaxH,
		W(width), H(height), OnDismiss(s.dismissDialog), Moved(&state.dialogMove),
		DialogTitle(sizedTitle, OnDismiss(s.dismissDialog)),
		Scroll(&state.sizedBody, Grow(1), PadOf(core.DialogPadOf), GapOf(core.LooseGapOf),
			For(sizedNotes(), func(_ int, note string) Node { return Text(note, Muted()) }),
		),
	)
}

// postToast shows a message in the corner of the window.
func (s *Showcase) postToast(ctx *core.Ctx, text string, kind ToastKind) {
	s.widgets.toasts.Show(text, kind, s.now(), ctx.Feel())
}

func (s *Showcase) toastCount() string { return fmt.Sprintf("%d shown", len(s.widgets.toasts)) }

func toastsGo(s *Showcase, _ *core.Ctx, width, height int) Node {
	return Toasts(&s.widgets.toasts, width, height, 0)
}
