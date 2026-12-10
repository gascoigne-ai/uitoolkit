package sections

import (
	"fmt"

	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// Fixed widths of the buttons section.
const (
	buttonW     = 96
	chipW       = 80
	modeChipW   = 40
	chipHeading = "Segmented chips"
)

// keyCombos are shown as key chips; the last ends in the plus key itself.
var keyCombos = []string{"Ctrl+Shift+P", "Ctrl+,", "Ctrl++"}

// keyRow shows keyCombos as widget.KeyChips.
func keyRow() Node {
	return Row(HOf(core.CompactOf), GapOf(core.GutterOf),
		For(keyCombos, func(_ int, combo string) Node { return KeyChips(combo) }),
	)
}

// choice is one chip of a segmented control as a view reads it.
type choice struct {
	Label, Icon, Tip string
	Selected         bool
	Pick             func()
}

func (s *Showcase) sizeChoices() []choice {
	var choices []choice
	for index, label := range []string{"Small", "Medium", "Large"} {
		choices = append(choices, choice{Label: label, Selected: s.widgets.chip == index, Pick: func() { s.widgets.chip = index }})
	}
	return choices
}

func (s *Showcase) viewChoices() []choice {
	choices := []choice{{Icon: "folder", Tip: "Files"}, {Icon: "history", Tip: "History"}, {Icon: "search", Tip: "Search"}}
	for index := range choices {
		choices[index].Selected = s.widgets.viewChosen == index
		choices[index].Pick = func() { s.widgets.viewChosen = index }
	}
	return choices
}

// pill is a status label as a view reads it.
type pill struct {
	Label       string
	Color, Fill core.Token
}

var pills = []pill{
	{"200 OK", core.OK, core.OKSoft},
	{"Slow", core.Warn, core.WarnSoft},
	{"Failed", core.Error, core.ErrorSoft},
	{"Info", core.Info, core.InfoSoft},
}

func (s *Showcase) clickedText() string { return fmt.Sprintf("Clicked %d times", s.widgets.clicks) }

func buttonsGo(s *Showcase, _ *core.Ctx) Node {
	count := func() { s.widgets.clicks++ }
	return Scroll(&s.widgets.buttonsPage, PadOf(core.GutterOf), GapOf(core.GutterOf),
		Caption("Buttons"),
		Row(HOf(core.RowOf), GapOf(core.LooseGapOf),
			Button("Button", W(buttonW), OnClick(count)),
			PrimaryButton("Primary", W(buttonW), OnClick(count)),
			LinkButton("Link button", OnClick(count)),
			IconButton(Icon("plus", Grow(1)), WOf(core.IconBtnOf), Tooltip("Add"), OnClick(count)),
			IconButton(Icon("trash", Grow(1)), WOf(core.IconBtnOf), Tooltip("Delete"), OnClick(count)),
		),
		Text(s.clickedText(), Muted()),
		Caption(chipHeading),
		Row(HOf(core.RowOf), GapOf(core.TightGapOf),
			For(s.sizeChoices(), func(_ int, entry choice) Node {
				return SegmentChip(entry.Label, entry.Selected, W(chipW), OnClick(entry.Pick))
			}),
		),
		Row(HOf(core.CompactOf), GapOf(core.TightGapOf),
			For(s.viewChoices(), func(_ int, entry choice) Node {
				return SegmentIconChip(entry.Icon, entry.Selected, W(modeChipW), Tooltip(entry.Tip), OnClick(entry.Pick))
			}),
		),
		Caption("Status pills"),
		Row(HOf(core.SlimOf), GapOf(core.LooseGapOf),
			For(pills, func(_ int, entry pill) Node {
				return Row(PadXOf(core.LabelPadOf), Bg(entry.Fill), Control("pill"),
					Text(entry.Label, Small(), Bold(), Color(entry.Color)))
			}),
		),
		Caption("Keyboard keys"),
		keyRow(),
	)
}
