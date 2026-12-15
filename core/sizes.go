package core

// Sizes are the sizes every component shares, in logical pixels: heights,
// widths and spacings for one pair of UI line heights under one theme's
// Metrics (ui-guidelines.md, Sizes). It follows the faces the Ctx really
// draws with, so a text size the user picks never clips a row. Ctx.Sizes
// holds the value; widgets read it every frame and nothing writes it but
// NewCtx, SetTheme and SetFonts.
//
// Why a struct of fields: layout reads it every frame and it changes only
// with the theme or fonts. Rejected: a map keyed by name (untyped,
// and a typo compiles) and nested groups (they break the one name a size has
// in Go and theme files). Revisit past 150 fields, or when a pane
// needs sizes per face (rows in the mono face).
type Sizes struct {
	// Line and SmallLine are the measured line heights of the UI and the
	// small face, without Leading.
	Line, SmallLine int
	// Leading is the theme's extra leading, see Metrics.Leading.
	Leading int
	// Steps are the spacing steps in pixels.
	Steps Steps

	// Height classes, so neighbours line up: Row for list and table rows and
	// standard controls, Compact for chips, icon buttons and inline fields
	// that sit in a row of that height, Slim for a pill and a button in the
	// status bar, Label for a section caption and Note for a one-line note in
	// the small face.
	Row, Compact, Slim, Label, Note int

	// Bars, built from Row and a spacing role: a bar of controls over a pane,
	// a strip of tabs (with TabGap above them), and a dialog's title bar and
	// the row of controls under it.
	Toolbar, TabBar, DialogTitle, DialogToolbar int

	IconBtnW int // an icon button: square room around a compact control
	WordBtnW int // a button that holds one short word (Log, Raw, Reset)
	Checkbox int // the side of a checkbox: one small line

	// Spacing roles. Gutter is the inset between a container and its content,
	// and the gap between its sections. Gaps between neighbours come in three
	// steps: NearGap for items that read as one (a label and its count),
	// TightGap for controls side by side (a field and its button, a row of
	// chips), LooseGap for the blocks of a pane stacked in a column and for
	// rows whose items need more air.
	TabLead      int // room before the first tab of a strip
	EdgeW        int // the width of an edge line (view.EdgeT, EdgeL, EdgeR and EdgeB)
	TabEdgeW     int // the accent bar of the open tab: on top, or under it in an Underlined strip
	CaretW       int // the thickness of a bar or underline caret
	FocusRingW   int // the thickness of the ring around the focused control
	RowBarW      int // the accent bar down the left edge of a selected list row
	NearGap      int
	ShadowOffset int // how far a shadow is shifted down and right
	TightGap     int
	TabGap       int // space above tabs, so their outline never touches the banner or bar above
	RuleInset    int // how far a menu's separator line stays off the menu's sides
	EdgeGrab     int // how far inside its border a press grabs an edge (resize, or no drag)
	LooseGap     int
	CellPad      int // the inset of a table cell and of a header cell
	LabelPad     int // the side inset of the label of a pill or a tab
	TabSepInset  int // how far the line between two tabs stays off the strip's top and bottom
	Gutter       int
	DialogPad    int // the inset of a dialog's title bar, toolbar, footer and message body

	DialogW          int // a message dialog: wide enough for a sentence and two buttons
	DialogButtonMinW int // the least width of a dialog button, so Yes and No match
	// widget.Dialog applies DialogMargin and DialogMaxH to its panel.
	DialogMargin int // kept free between a dialog and the window's edge
	DialogMaxH   int // the tallest a dialog is unless the app gives it a MaxH

	// Scrollbars: the width of a track, the least length of its thumb and how
	// far the thumb stays off the track's long sides.
	ScrollbarW, MinThumbLen, ThumbInset int
	HScrollArrowW                       int // the arrow at each end of an overflowing HScroll

	MenuMinW, MenuMaxW int // the bounds of a menu, otherwise as wide as its widest row
	SelectListH        int // the tallest the rows of a Select's list are before they scroll
	MenuSepH           int // a separator row
	MenuPad            int // the inset around a menu's rows
	MenuHintH          int // the extra height of each hint line of a row
	MenuRowPadX        int // the side inset of a row
	MenuIconW          int // the icon column; rows without an icon keep it so labels line up
	MenuShortcutGap    int // the least room between a label and its shortcut

	TipPadX, TipPadY int // the inset of a tooltip's text
	TipOffset        int // below and right of the pointer, clear of the cursor

	ToastW, ToastH int // one toast
	ToastGap       int // between two toasts
	ToastMargin    int // between the stack and the bottom inset

	ButtonPadX     int // the side inset of a button's label
	FieldPadX      int // the side inset of a field's text
	SelectionInset int // how far a field's selection stays off its top and bottom
	RevealMargin   int // the context a field keeps in view beyond its cursor

	// Sliders: the size one asks for, its track, thumb and middle tick, and
	// the room at each end of the track for half the thumb.
	SliderW, SliderH           int
	SliderTrack                int
	SliderThumbW, SliderThumbH int
	SliderTick, SliderPad      int

	DividerGrab int // how far each side of a split or column divider still grabs it
	EdgeReach   int // how far outside its border a resizable element grabs an edge

	TableActionW int // a table's checkbox, delete and lead columns
	TableGripW   int // a table's drag handle column
	MinColumnW   int // the narrowest a table column can be dragged

	// The monospace grid of CodeView and TextArea.
	FoldColW     int // the column of a CodeView's fold arrows
	MonoTextLead int // the room left of the text that its clip includes
	MonoLinePad  int // what a row has beyond the measured mono line, the leading included

	SwitchInset int // how far a switch's knob stays off the ends of its track
}

// The UI line height is limited so a huge font cannot blow up every row.
// A theme cannot move these: a theme file is untrusted input.
const (
	MinLine = 13
	MaxLine = 28
)

// The line heights of the default faces (Go regular at 15 and 13 px).
const (
	baseLine      = 17
	baseSmallLine = 15
)

// minTarget is the least height of a control the pointer has to hit. Compact
// is the lowest class a click target uses, so its rule does not go under it: at
// the smallest line the plain formula gives 21. A theme pin still wins.
const minTarget = 24

// sizeID is a row of sizeRules.
type sizeID int

// sizeRule is one named size: the name theme files use, the
// field of Sizes that holds it, the rule that derives it, and the bounds a
// theme may pin it within. The bounds keep the reach of a shadow and the
// integer arithmetic on an untrusted theme file small.
type sizeRule struct {
	name     string
	field    func(sizes *Sizes) *int
	derive   func(base sizeBase, sizes *Sizes) int
	min, max int
}

// sizeBase is what the rules start from besides the lines, the leading and
// the steps, which Sizes holds itself.
type sizeBase struct {
	unit int
}

// lineBox and smallBox are the lines the height classes are built on: the
// measured line plus the theme's leading.
func lineBox(sizes *Sizes) int  { return sizes.Line + sizes.Leading }
func smallBox(sizes *Sizes) int { return sizes.SmallLine + sizes.Leading }

// step is the rule of a size that is one spacing step.
func step(pick func(steps Steps) int) func(sizeBase, *Sizes) int {
	return func(_ sizeBase, sizes *Sizes) int { return pick(sizes.Steps) }
}

func hairStep(steps Steps) int   { return steps.Hair }
func nearStep(steps Steps) int   { return steps.Near }
func tightStep(steps Steps) int  { return steps.Tight }
func looseStep(steps Steps) int  { return steps.Loose }
func labelStep(steps Steps) int  { return steps.Label }
func gutterStep(steps Steps) int { return steps.Gutter }
func dialogStep(steps Steps) int { return steps.Dialog }

// hairAndHalf is a line heavier than a hairline: the bar of an open tab, which
// must be seen without an outline around the tab.
func hairAndHalf(_ sizeBase, sizes *Sizes) int { return sizes.Steps.Hair + sizes.Steps.Hair/2 }

// units is the rule of an object's width or height: a number of grid units.
func units(count int) func(sizeBase, *Sizes) int {
	return func(base sizeBase, _ *Sizes) int { return count * base.unit }
}

// hitTarget is derive kept at minTarget or more. It grows a smaller value in
// steps of two, so the padding above and below the line stays even: 25 where
// the plain rule gives an odd height.
func hitTarget(derive func(sizeBase, *Sizes) int) func(sizeBase, *Sizes) int {
	return func(base sizeBase, sizes *Sizes) int {
		height := derive(base, sizes)
		if height >= minTarget {
			return height
		}
		return minTarget + (minTarget-height)%2
	}
}

// aboveCompact is derive kept 2 px over Compact or more, a pixel above and
// below the compact control that sits in the row.
func aboveCompact(derive func(sizeBase, *Sizes) int) func(sizeBase, *Sizes) int {
	return func(base sizeBase, sizes *Sizes) int { return max(derive(base, sizes), sizes.Compact+2) }
}

// linePlus is a height class: a line box plus units grid steps of padding.
func linePlus(units int) func(sizeBase, *Sizes) int {
	return func(base sizeBase, sizes *Sizes) int { return lineBox(sizes) + units*base.unit }
}

// rowPlus is a bar: a row with a spacing role above and below.
func rowPlus(pad func(sizes *Sizes) int) func(sizeBase, *Sizes) int {
	return func(_ sizeBase, sizes *Sizes) int { return sizes.Row + 2*pad(sizes) }
}

func fixed(pixels int) func(sizeBase, *Sizes) int {
	return func(sizeBase, *Sizes) int { return pixels }
}

// sizeRules are all named sizes, in dependency order: a rule reads only the
// knobs and the rows above it, so a pinned size moves what is derived from
// it. Resolution and Named scan it; a name is looked up only when a theme
// is parsed. Rejected: a map by name, which loses the order. Revisit past
// 150 rows, or when something looks a name up every frame.
var sizeRules = [...]sizeRule{
	{"tabLead", func(sizes *Sizes) *int { return &sizes.TabLead }, step(hairStep), 0, 32},
	{"edgeW", func(sizes *Sizes) *int { return &sizes.EdgeW }, step(hairStep), 1, 8},
	{"tabEdgeW", func(sizes *Sizes) *int { return &sizes.TabEdgeW }, hairAndHalf, 1, 8},
	{"caretW", func(sizes *Sizes) *int { return &sizes.CaretW }, step(hairStep), 1, 8},
	{"focusRingW", func(sizes *Sizes) *int { return &sizes.FocusRingW }, step(hairStep), 1, 8},
	{"rowBarW", func(sizes *Sizes) *int { return &sizes.RowBarW }, units(2), 1, 16},
	{"nearGap", func(sizes *Sizes) *int { return &sizes.NearGap }, step(nearStep), 0, 64},
	{"shadowOffset", func(sizes *Sizes) *int { return &sizes.ShadowOffset }, step(nearStep), 0, 16},
	{"tightGap", func(sizes *Sizes) *int { return &sizes.TightGap }, step(tightStep), 0, 64},
	{"tabGap", func(sizes *Sizes) *int { return &sizes.TabGap }, step(tightStep), 0, 64},
	{"ruleInset", func(sizes *Sizes) *int { return &sizes.RuleInset }, step(tightStep), 0, 64},
	{"edgeGrab", func(sizes *Sizes) *int { return &sizes.EdgeGrab }, step(tightStep), 1, 32},
	{"looseGap", func(sizes *Sizes) *int { return &sizes.LooseGap }, step(looseStep), 0, 64},
	{"cellPad", func(sizes *Sizes) *int { return &sizes.CellPad }, step(looseStep), 0, 64},
	{"labelPad", func(sizes *Sizes) *int { return &sizes.LabelPad }, step(labelStep), 0, 64},
	{"tabSepInset", func(sizes *Sizes) *int { return &sizes.TabSepInset }, step(labelStep), 0, 64},
	{"gutter", func(sizes *Sizes) *int { return &sizes.Gutter }, step(gutterStep), 0, 64},
	{"dialogPad", func(sizes *Sizes) *int { return &sizes.DialogPad }, step(dialogStep), 0, 64},

	// compactH comes before rowH, which stays above it.
	{"compactH", func(sizes *Sizes) *int { return &sizes.Compact }, hitTarget(linePlus(4)), 8, 160},
	{"rowH", func(sizes *Sizes) *int { return &sizes.Row }, aboveCompact(linePlus(6)), 8, 160},
	{"slimH", func(sizes *Sizes) *int { return &sizes.Slim }, linePlus(2), 8, 160},
	{"labelH", func(sizes *Sizes) *int { return &sizes.Label }, linePlus(3), 8, 160},
	{"noteH", func(sizes *Sizes) *int { return &sizes.Note },
		func(base sizeBase, sizes *Sizes) int { return smallBox(sizes) + 2*base.unit }, 8, 160},

	{"toolbarH", func(sizes *Sizes) *int { return &sizes.Toolbar },
		rowPlus(func(sizes *Sizes) int { return sizes.NearGap }), 8, 320},
	{"tabBarH", func(sizes *Sizes) *int { return &sizes.TabBar },
		rowPlus(func(sizes *Sizes) int { return sizes.TabGap }), 8, 320},
	{"dialogToolbarH", func(sizes *Sizes) *int { return &sizes.DialogToolbar },
		rowPlus(func(sizes *Sizes) int { return sizes.TightGap }), 8, 320},
	{"dialogTitleH", func(sizes *Sizes) *int { return &sizes.DialogTitle },
		rowPlus(func(sizes *Sizes) int { return sizes.LooseGap }), 8, 320},
	{"iconBtnW", func(sizes *Sizes) *int { return &sizes.IconBtnW },
		func(_ sizeBase, sizes *Sizes) int { return sizes.Compact + 2*sizes.NearGap }, 8, 320},
	{"wordBtnW", func(sizes *Sizes) *int { return &sizes.WordBtnW },
		func(_ sizeBase, sizes *Sizes) int { return sizes.IconBtnW + sizes.Gutter }, 8, 320},
	{"checkboxSize", func(sizes *Sizes) *int { return &sizes.Checkbox },
		func(_ sizeBase, sizes *Sizes) int { return sizes.SmallLine }, 4, 64},

	{"dialogW", func(sizes *Sizes) *int { return &sizes.DialogW },
		func(base sizeBase, _ *Sizes) int { return 190 * base.unit }, 120, 1600},
	{"dialogButtonMinW", func(sizes *Sizes) *int { return &sizes.DialogButtonMinW },
		func(_ sizeBase, sizes *Sizes) int { return 5 * sizes.Steps.Dialog }, 0, 400},
	{"dialogMargin", func(sizes *Sizes) *int { return &sizes.DialogMargin }, fixed(40), 0, 200},
	{"dialogMaxH", func(sizes *Sizes) *int { return &sizes.DialogMaxH }, fixed(560), 120, 4000},

	{"scrollbarW", func(sizes *Sizes) *int { return &sizes.ScrollbarW }, units(4), 2, 32},
	{"minThumbLen", func(sizes *Sizes) *int { return &sizes.MinThumbLen }, units(12), 4, 200},
	{"thumbInset", func(sizes *Sizes) *int { return &sizes.ThumbInset }, fixed(1), 0, 8},
	{"hscrollArrowW", func(sizes *Sizes) *int { return &sizes.HScrollArrowW }, units(9), 4, 64},

	{"menuMinW", func(sizes *Sizes) *int { return &sizes.MenuMinW }, units(60), 40, 800},
	{"menuMaxW", func(sizes *Sizes) *int { return &sizes.MenuMaxW }, units(210), 40, 1600},
	// Ten rows: enough to scan, and short enough to open below a control.
	{"selectListH", func(sizes *Sizes) *int { return &sizes.SelectListH },
		func(_ sizeBase, sizes *Sizes) int { return 10 * sizes.Row }, 40, 2000},
	{"menuSepH", func(sizes *Sizes) *int { return &sizes.MenuSepH },
		func(_ sizeBase, sizes *Sizes) int { return 2*sizes.NearGap + 1 }, 1, 64},
	{"menuPad", func(sizes *Sizes) *int { return &sizes.MenuPad }, step(nearStep), 0, 64},
	{"menuHintH", func(sizes *Sizes) *int { return &sizes.MenuHintH }, units(8), 8, 160},
	{"menuRowPadX", func(sizes *Sizes) *int { return &sizes.MenuRowPadX }, step(labelStep), 0, 64},
	{"menuIconW", func(sizes *Sizes) *int { return &sizes.MenuIconW }, units(7), 0, 64},
	{"menuShortcutGap", func(sizes *Sizes) *int { return &sizes.MenuShortcutGap },
		func(_ sizeBase, sizes *Sizes) int { return 2 * sizes.LooseGap }, 0, 128},

	{"tipPadX", func(sizes *Sizes) *int { return &sizes.TipPadX }, step(looseStep), 0, 64},
	{"tipPadY", func(sizes *Sizes) *int { return &sizes.TipPadY },
		func(_ sizeBase, sizes *Sizes) int { return sizes.Steps.Label / 2 }, 0, 64},
	{"tipOffset", func(sizes *Sizes) *int { return &sizes.TipOffset }, units(8), 0, 64},

	{"toastW", func(sizes *Sizes) *int { return &sizes.ToastW }, units(160), 80, 1600},
	{"toastH", func(sizes *Sizes) *int { return &sizes.ToastH }, units(18), 8, 160},
	{"toastGap", func(sizes *Sizes) *int { return &sizes.ToastGap }, step(tightStep), 0, 64},
	{"toastMargin", func(sizes *Sizes) *int { return &sizes.ToastMargin }, step(looseStep), 0, 200},

	{"buttonPadX", func(sizes *Sizes) *int { return &sizes.ButtonPadX }, step(labelStep), 0, 64},
	{"fieldPadX", func(sizes *Sizes) *int { return &sizes.FieldPadX }, step(labelStep), 0, 64},
	{"selectionInset", func(sizes *Sizes) *int { return &sizes.SelectionInset }, step(tightStep), 0, 32},
	{"revealMargin", func(sizes *Sizes) *int { return &sizes.RevealMargin }, step(gutterStep), 0, 64},

	{"sliderW", func(sizes *Sizes) *int { return &sizes.SliderW }, units(60), 16, 800},
	{"sliderH", func(sizes *Sizes) *int { return &sizes.SliderH }, units(10), 8, 160},
	{"sliderTrack", func(sizes *Sizes) *int { return &sizes.SliderTrack }, units(2), 1, 32},
	{"sliderThumbW", func(sizes *Sizes) *int { return &sizes.SliderThumbW }, units(5), 2, 64},
	{"sliderThumbH", func(sizes *Sizes) *int { return &sizes.SliderThumbH }, units(8), 2, 64},
	{"sliderTick", func(sizes *Sizes) *int { return &sizes.SliderTick }, units(5), 0, 64},
	{"sliderPad", func(sizes *Sizes) *int { return &sizes.SliderPad },
		func(_ sizeBase, sizes *Sizes) int { return sizes.SliderThumbW/2 + sizes.Steps.Hair }, 0, 64},

	{"dividerGrab", func(sizes *Sizes) *int { return &sizes.DividerGrab }, step(hairStep), 0, 16},
	{"edgeReach", func(sizes *Sizes) *int { return &sizes.EdgeReach }, step(nearStep), 0, 32},

	{"tableActionW", func(sizes *Sizes) *int { return &sizes.TableActionW }, units(18), 8, 160},
	{"tableGripW", func(sizes *Sizes) *int { return &sizes.TableGripW }, units(10), 8, 160},
	{"minColumnW", func(sizes *Sizes) *int { return &sizes.MinColumnW }, units(28), 8, 800},

	{"foldColW", func(sizes *Sizes) *int { return &sizes.FoldColW }, units(9), 0, 64},
	{"monoTextLead", func(sizes *Sizes) *int { return &sizes.MonoTextLead }, step(nearStep), 0, 32},
	// Leading spaces the rows of Code and TextArea too; a pin wins over both.
	{"monoLinePad", func(sizes *Sizes) *int { return &sizes.MonoLinePad },
		func(base sizeBase, sizes *Sizes) int { return 2*base.unit + sizes.Leading }, 0, 32},

	{"switchInset", func(sizes *Sizes) *int { return &sizes.SwitchInset }, step(hairStep), 0, 16},
}

// SizesFor applies the size rules of metrics to a UI line height, clamped to
// MinLine..MaxLine, and a small line height, clamped to 1..line. It never
// fails: knobs outside their bounds, which only a Go literal can hold, are
// clamped too.
func SizesFor(line, small int, metrics Metrics) Sizes {
	line = min(max(line, MinLine), MaxLine)
	sizes := Sizes{Line: line, SmallLine: min(max(small, 1), line)}
	sizes.Leading = min(max(metrics.Leading, MinLeading), MaxLeading)
	sizes.Steps = metrics.stepPixels()
	base := sizeBase{unit: metrics.unit()}
	for id, rule := range sizeRules {
		pixels, pinned := metrics.pins[sizeID(id)]
		if !pinned {
			pixels = rule.derive(base, &sizes)
		}
		*rule.field(&sizes) = pixels
	}
	return sizes
}

// defaultSizes is computed once: HOf and every other size option reads it
// on every build.
var defaultSizes = SizesFor(baseLine, baseSmallLine, Metrics{})

// DefaultSizes are the sizes of the default faces and the default Metrics.
func DefaultSizes() Sizes { return defaultSizes }

// Named is the sizes and spacings under their names, the keys a theme file
// pins them by. Each call makes a new map, so a caller may write into it.
func (s Sizes) Named() map[string]int {
	named := make(map[string]int, len(sizeRules))
	for _, rule := range sizeRules {
		named[rule.name] = *rule.field(&s)
	}
	return named
}

// Size roles: one function per named size of Sizes, so a view names the size
// it wants (view.HOf(core.RowOf)) and Layout reads it from the context.
func RowOf(sizes Sizes) int              { return sizes.Row }
func CompactOf(sizes Sizes) int          { return sizes.Compact }
func SlimOf(sizes Sizes) int             { return sizes.Slim }
func LabelOf(sizes Sizes) int            { return sizes.Label }
func NoteOf(sizes Sizes) int             { return sizes.Note }
func ToolbarOf(sizes Sizes) int          { return sizes.Toolbar }
func TabBarOf(sizes Sizes) int           { return sizes.TabBar }
func DialogTitleOf(sizes Sizes) int      { return sizes.DialogTitle }
func DialogToolbarOf(sizes Sizes) int    { return sizes.DialogToolbar }
func IconBtnOf(sizes Sizes) int          { return sizes.IconBtnW }
func WordBtnOf(sizes Sizes) int          { return sizes.WordBtnW }
func CheckboxOf(sizes Sizes) int         { return sizes.Checkbox }
func TabLeadOf(sizes Sizes) int          { return sizes.TabLead }
func EdgeWOf(sizes Sizes) int            { return sizes.EdgeW }
func TabEdgeWOf(sizes Sizes) int         { return sizes.TabEdgeW }
func CaretWOf(sizes Sizes) int           { return sizes.CaretW }
func FocusRingWOf(sizes Sizes) int       { return sizes.FocusRingW }
func RowBarWOf(sizes Sizes) int          { return sizes.RowBarW }
func NearGapOf(sizes Sizes) int          { return sizes.NearGap }
func ShadowOffsetOf(sizes Sizes) int     { return sizes.ShadowOffset }
func TightGapOf(sizes Sizes) int         { return sizes.TightGap }
func TabGapOf(sizes Sizes) int           { return sizes.TabGap }
func RuleInsetOf(sizes Sizes) int        { return sizes.RuleInset }
func EdgeGrabOf(sizes Sizes) int         { return sizes.EdgeGrab }
func LooseGapOf(sizes Sizes) int         { return sizes.LooseGap }
func CellPadOf(sizes Sizes) int          { return sizes.CellPad }
func LabelPadOf(sizes Sizes) int         { return sizes.LabelPad }
func TabSepInsetOf(sizes Sizes) int      { return sizes.TabSepInset }
func GutterOf(sizes Sizes) int           { return sizes.Gutter }
func DialogPadOf(sizes Sizes) int        { return sizes.DialogPad }
func DialogWOf(sizes Sizes) int          { return sizes.DialogW }
func DialogButtonMinWOf(sizes Sizes) int { return sizes.DialogButtonMinW }
func DialogMarginOf(sizes Sizes) int     { return sizes.DialogMargin }
func DialogMaxHOf(sizes Sizes) int       { return sizes.DialogMaxH }
func ScrollbarWOf(sizes Sizes) int       { return sizes.ScrollbarW }
func MinThumbLenOf(sizes Sizes) int      { return sizes.MinThumbLen }
func ThumbInsetOf(sizes Sizes) int       { return sizes.ThumbInset }
func HScrollArrowWOf(sizes Sizes) int    { return sizes.HScrollArrowW }
func MenuMinWOf(sizes Sizes) int         { return sizes.MenuMinW }
func MenuMaxWOf(sizes Sizes) int         { return sizes.MenuMaxW }
func SelectListHOf(sizes Sizes) int      { return sizes.SelectListH }
func MenuSepHOf(sizes Sizes) int         { return sizes.MenuSepH }
func MenuPadOf(sizes Sizes) int          { return sizes.MenuPad }
func MenuHintHOf(sizes Sizes) int        { return sizes.MenuHintH }
func MenuRowPadXOf(sizes Sizes) int      { return sizes.MenuRowPadX }
func MenuIconWOf(sizes Sizes) int        { return sizes.MenuIconW }
func MenuShortcutGapOf(sizes Sizes) int  { return sizes.MenuShortcutGap }
func TipPadXOf(sizes Sizes) int          { return sizes.TipPadX }
func TipPadYOf(sizes Sizes) int          { return sizes.TipPadY }
func TipOffsetOf(sizes Sizes) int        { return sizes.TipOffset }
func ToastWOf(sizes Sizes) int           { return sizes.ToastW }
func ToastHOf(sizes Sizes) int           { return sizes.ToastH }
func ToastGapOf(sizes Sizes) int         { return sizes.ToastGap }
func ToastMarginOf(sizes Sizes) int      { return sizes.ToastMargin }
func ButtonPadXOf(sizes Sizes) int       { return sizes.ButtonPadX }
func FieldPadXOf(sizes Sizes) int        { return sizes.FieldPadX }
func SelectionInsetOf(sizes Sizes) int   { return sizes.SelectionInset }
func RevealMarginOf(sizes Sizes) int     { return sizes.RevealMargin }
func SliderWOf(sizes Sizes) int          { return sizes.SliderW }
func SliderHOf(sizes Sizes) int          { return sizes.SliderH }
func SliderTrackOf(sizes Sizes) int      { return sizes.SliderTrack }
func SliderThumbWOf(sizes Sizes) int     { return sizes.SliderThumbW }
func SliderThumbHOf(sizes Sizes) int     { return sizes.SliderThumbH }
func SliderTickOf(sizes Sizes) int       { return sizes.SliderTick }
func SliderPadOf(sizes Sizes) int        { return sizes.SliderPad }
func DividerGrabOf(sizes Sizes) int      { return sizes.DividerGrab }
func EdgeReachOf(sizes Sizes) int        { return sizes.EdgeReach }
func TableActionWOf(sizes Sizes) int     { return sizes.TableActionW }
func TableGripWOf(sizes Sizes) int       { return sizes.TableGripW }
func MinColumnWOf(sizes Sizes) int       { return sizes.MinColumnW }
func FoldColWOf(sizes Sizes) int         { return sizes.FoldColW }
func MonoTextLeadOf(sizes Sizes) int     { return sizes.MonoTextLead }
func MonoLinePadOf(sizes Sizes) int      { return sizes.MonoLinePad }
func SwitchInsetOf(sizes Sizes) int      { return sizes.SwitchInset }
