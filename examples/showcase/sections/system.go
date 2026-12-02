package sections

import (
	"time"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/desktop/systeminfo"
	"github.com/gascoigne-ai/uitoolkit/markup"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// systemID is the System page in Sections.
const systemID = "system"

// systemRefresh is how often the System page reads the report again: the
// numbers move (frames per second, memory), and a read costs a pass over the
// runtime's statistics.
const systemRefresh = time.Second

// RendererChoice is one renderer the System page offers as a chip.
type RendererChoice struct {
	Name string
	// Why is the reason the renderer cannot be chosen, shown under the chips;
	// empty when it can.
	Why string
	// Restarts is set when choosing the renderer starts the program again, so
	// that what the showcase holds is lost; it is said under the chips.
	Restarts bool
}

// Host is what the program running the showcase tells the System page. The
// zero value shows the page with no renderer row and no report.
type Host struct {
	// Renderers are the chips of the renderer row, and Active the one the
	// window is drawn by. With one choice there is nothing to flip to.
	Renderers []RendererChoice
	Active    int
	// ReadSystem is the report of the page; Update calls it, from the
	// goroutine of the window, at most once per systemRefresh and only while
	// the page shows. It must not block.
	ReadSystem func() systeminfo.Report
	// OnSwitch is asked, with the index of the choice, to flip to another
	// renderer. It runs inside Update: it must not wait for the window.
	OnSwitch func(index int)
}

// systemCache is the report as it was last read.
type systemCache struct {
	report systeminfo.Report
	at     time.Time
	read   bool
}

// SetHost gives the System page what the program knows.
func (s *Showcase) SetHost(host Host) {
	s.host = host
	s.system = systemCache{}
}

// refreshSystem reads the report when its page or the overlay shows and the last read is
// older than systemRefresh. It is called from Update, so a page that is not
// shown costs nothing.
func (s *Showcase) refreshSystem() {
	if (Sections[s.Section].ID != systemID && !s.Overlay) || s.host.ReadSystem == nil {
		return
	}
	now := s.now()
	if s.system.read && now.Sub(s.system.at) < systemRefresh {
		return
	}
	s.system = systemCache{report: s.host.ReadSystem(), at: now, read: true}
}

// rendererRow is the renderer chips, with a line under them for each renderer
// that is off or restarts the program. A chip that cannot be chosen, or is the
// active one, has no click: the widgets have no disabled chip.
func (s *Showcase) rendererRow() Node {
	choices := s.host.Renderers
	if len(choices) == 0 {
		return Frag()
	}
	chips := For(choices, func(index int, choice RendererChoice) Node {
		options := []Option{HOf(core.CompactOf)}
		if choice.Why == "" && index != s.host.Active && s.host.OnSwitch != nil {
			options = append(options, OnClick(func() { s.host.OnSwitch(index) }))
		}
		return SegmentChip(choice.Name, index == s.host.Active, options...)
	})
	notes := For(choices, func(_ int, choice RendererChoice) Node {
		switch {
		case choice.Why != "":
			return Text(choice.Name+": "+choice.Why, Small(), Muted())
		case choice.Restarts:
			return Text(choice.Name+": restarts the showcase, and what it holds is lost", Small(), Muted())
		}
		return Frag()
	})
	return Col(GapOf(core.TightGapOf),
		FormRow("Drawn by", formLabelW, Row(GapOf(core.TightGapOf), chips)),
		notes,
	)
}

// reportRows are the sections of the report as a caption and a form row for
// each value.
func (s *Showcase) reportRows() Node {
	return For(s.system.report.Sections, func(_ int, section systeminfo.Section) Node {
		return Col(GapOf(core.TightGapOf),
			Caption(section.Title),
			For(section.Rows, func(_ int, row systeminfo.Row) Node {
				return FormRow(row.Label, systemLabelW, Text(row.Value, Grow(1)))
			}),
		)
	})
}

// systemLabelW fits the longest label of the report, "GPU image memory".
const systemLabelW = 140

func systemGo(s *Showcase, _ *core.Ctx) Node {
	return Scroll(&s.widgets.systemPage, PadOf(core.GutterOf), GapOf(core.GutterOf),
		Caption("Renderer"),
		s.rendererRow(),
		s.reportRows(),
	)
}

func systemMarkup(s *Showcase, ctx *core.Ctx) Node {
	return fill(ctx, systemTemplate, markup.Scope{
		"page": &s.widgets.systemPage, "renderer": s.rendererRow(), "report": s.reportRows(),
	})
}

var systemTemplate = markup.Must("system.vml", systemSource)

const systemSource = `
<scroll state="page" pad="{{gutter}}" gap="{{gutter}}">
  <caption>Renderer</caption>
  <slot name="renderer"/>
  <slot name="report"/>
</scroll>`

// framesPerSecond is the rate in the last report, for the overlay: "-" before
// there is one.
func (s *Showcase) framesPerSecond() string {
	for _, section := range s.system.report.Sections {
		for _, row := range section.Rows {
			if row.Label == "Frames per second" {
				return row.Value
			}
		}
	}
	return "-"
}
