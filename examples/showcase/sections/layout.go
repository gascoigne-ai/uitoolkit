package sections

import (
	"cmp"
	"fmt"
	"strconv"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/render"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// Fixed sizes and counts of the layout section.
const (
	stackH               = 72
	tagW                 = 80
	tagCount             = 24
	boxPanelH            = 150
	boxW, boxH           = 240, 80
	boxMinW, boxMinH     = 160, 60
	boxMaxW, boxMaxH     = 600, 130
	meterW, meterH       = 120, 32
	meterBars, meterFull = 10, 100
)

// Texts of the layout section.
const (
	stackHint   = "A stack layers its children"
	stackPill   = "Floating"
	linesSample = "Lines draws one text per line,\nso a short note keeps its breaks\nwithout a paragraph."
)

// meterB is a level meter: an element of the showcase's own, made with
// view.Custom. It draws and takes no input.
type meterB struct {
	Base
	level int // 0 to meterFull
}

func (meterB) Measure(*El, *core.Ctx, int) (int, int) { return meterW, meterH }

// Draw paints rising bars, lit up to the level.
func (m meterB) Draw(element *El, ctx *core.Ctx, dst render.Canvas) {
	rect := element.Rect()
	lit := (m.level*meterBars + meterFull/2) / meterFull
	step := rect.W / meterBars
	for bar := range meterBars {
		height := rect.H * (bar + 1) / meterBars
		token := core.Rule
		if bar < lit {
			token = core.Accent
		}
		ctx.Fill(dst, core.Rect{X: rect.X + bar*step, Y: rect.Y + rect.H - height, W: step - ctx.Sizes.NearGap, H: height}, ctx.Color(token))
	}
}

// Describe puts the level in view.Dump.
func (m meterB) Describe() string { return "meter=" + strconv.Itoa(m.level) }

// meter shows the volume of the toggles section.
func (s *Showcase) meter() Node { return Custom(meterB{level: s.widgets.volume}) }

// boxSize is the size of the resizable box: the one the user gave it, else
// the default.
func (s *Showcase) boxSize() (width, height int) {
	return cmp.Or(s.widgets.box.W, boxW), cmp.Or(s.widgets.box.H, boxH)
}

// resizableBox is a widget.Resizable. The parent must center it on both axes,
// since it grows by twice the movement of the pointer.
func (s *Showcase) resizableBox() Node {
	width, height := s.boxSize()
	return Resizable(&s.widgets.box, boxMinW, boxMinH, boxMaxW, boxMaxH,
		W(width), H(height), Bg(core.Panel), Border(core.Border), JustifyContent(JustifyCenter),
		Text(fmt.Sprintf("%d × %d", width, height), TextCenter()),
		Text("Drag an edge", Small(), Muted(), TextCenter()),
	)
}

func (s *Showcase) tagChoices() []choice {
	choices := make([]choice, tagCount)
	for index := range choices {
		choices[index] = choice{Label: fmt.Sprintf("Tag %d", index+1), Selected: s.widgets.tag == index, Pick: func() { s.widgets.tag = index }}
	}
	return choices
}

func layoutGo(s *Showcase, ctx *core.Ctx) Node {
	rule := func() Node { return VRuleInset(ctx.Sizes.TightGap, HOf(core.RowOf)) }
	return Scroll(&s.widgets.layoutPage, PadOf(core.GutterOf), GapOf(core.GutterOf),
		Caption("Stack"),
		Stack(H(stackH), Bg(core.Sunken), Control("table"),
			Text(stackHint, Muted(), TextCenter()),
			Row(FloatTR(ctx.Sizes.NearGap, ctx.Sizes.NearGap), HOf(core.SlimOf), PadXOf(core.LabelPadOf), Bg(core.InfoSoft), Control("pill"),
				Text(stackPill, Small(), Bold(), Color(core.Info))),
		),
		Caption("Horizontal scroll"),
		HScroll(&s.widgets.tagStrip, HOf(core.RowOf), GapOf(core.TightGapOf),
			For(s.tagChoices(), func(_ int, entry choice) Node {
				return SegmentChip(entry.Label, entry.Selected, W(tagW), OnClick(entry.Pick))
			}),
		),
		Caption("Inset rules"),
		Row(HOf(core.RowOf), GapOf(core.LooseGapOf), AlignItems(AlignCenter),
			Text("Bold", Bold()), rule(), Text("Italic"), rule(), Text("Code", Mono()),
		),
		Caption("Lines and a custom element"),
		Row(GapOf(core.GutterOf), AlignItems(AlignStart),
			Lines(linesSample, core.Muted),
			s.meter(),
		),
		Caption("Resizable"),
		Row(H(boxPanelH), Bg(core.Sunken), Control("table"), AlignItems(AlignCenter), JustifyContent(JustifyCenter),
			s.resizableBox(),
		),
	)
}
