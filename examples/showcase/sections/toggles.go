package sections

import (
	"fmt"

	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// Fixed sizes and slider ranges of the toggles section.
const (
	sliderW     = 320
	valueW      = 60
	volumeMax   = 100
	zoomMin     = 50
	zoomMax     = 200
	zoomStep    = 5
	zoomDefault = 100
)

// flip is the handler that turns a setting over.
func flip(value *bool) func() { return func() { *value = !*value } }

// switchRow is a switch and its label.
func switchRow(label string, toggle *El) Node {
	return Row(HOf(core.RowOf), GapOf(core.LooseGapOf), AlignItems(AlignCenter), toggle, Text(label))
}

func (s *Showcase) switches() (autosave, offline, disabled Node) {
	state := &s.widgets
	return switchRow("Save automatically", Switch(state.autosave, OnChange(flip(&state.autosave)))),
		switchRow("Work offline", Switch(state.offline, OnChange(flip(&state.offline)))),
		switchRow("Disabled switch", DisabledSwitch(true))
}

func (s *Showcase) volumeText() string {
	return fmt.Sprintf("%d%%", s.widgets.volumeDrag.Shown(s.widgets.volume))
}

func (s *Showcase) zoomText() string {
	return fmt.Sprintf("%d%%", s.widgets.zoomDrag.Shown(s.widgets.zoom))
}

func togglesGo(s *Showcase, _ *core.Ctx) Node {
	state := &s.widgets
	autosave, offline, disabled := s.switches()
	return Scroll(&state.togglesPage, PadOf(core.GutterOf), GapOf(core.GutterOf),
		Caption("Checkboxes"),
		CheckRow(state.wrapLines, OnClick(flip(&state.wrapLines)), AlignItems(AlignCenter), Text("Wrap long lines")),
		CheckRow(state.showHidden, OnClick(flip(&state.showHidden)), AlignItems(AlignCenter), Text("Show hidden files")),
		Row(HOf(core.RowOf), GapOf(core.LooseGapOf), AlignItems(AlignCenter),
			Checkbox(state.termsAgreed, OnChange(flip(&state.termsAgreed))),
			Text("A checkbox on its own"),
		),
		Caption("Switches"),
		autosave, offline, disabled,
		Caption("Sliders"),
		FormRow("Volume", formLabelW,
			Slider(&state.volumeDrag, 0, volumeMax, 1, state.volume, W(sliderW), Grow(0), OnSlide(func(value int) { state.volume = value })),
			Text(s.volumeText(), W(valueW)),
		),
		FormRow("Zoom", formLabelW,
			Slider(&state.zoomDrag, zoomMin, zoomMax, zoomStep, state.zoom, W(sliderW), Grow(0), SliderMid(zoomDefault),
				OnSlideEnd(func(value int) { state.zoom = value })),
			Text(s.zoomText(), W(valueW)),
		),
	)
}
