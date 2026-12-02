package shell

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/gascoigne-ai/uitoolkit/desktop/displayscale"
	"github.com/gascoigne-ai/uitoolkit/desktop/keyrepeat"
	"github.com/gascoigne-ai/uitoolkit/desktop/systeminfo"
)

// keyTiming is how the desktop repeats a held key.
type keyTiming struct{ delay, interval time.Duration }

// keyRepeatReading is the one read of the key repeat timing. The read asks
// the desktop through programs and may take seconds, so it runs in a goroutine
// of its own and the report shows "reading" until it is done.
type keyRepeatReading struct{ timing atomic.Pointer[keyTiming] }

func startKeyRepeat(read func() (delay, interval time.Duration)) *keyRepeatReading {
	reading := &keyRepeatReading{}
	go func() {
		delay, interval := read()
		reading.timing.Store(&keyTiming{delay, interval})
	}()
	return reading
}

// desktopReader is what the report asks of the desktop, apart from the
// renderer: key repeat, read once, and the display scale, which answers from
// what its own goroutine found.
type desktopReader struct {
	keyRepeat *keyRepeatReading
	scale     func() float64
}

func newDesktopReader() desktopReader {
	return desktopReader{
		keyRepeat: startKeyRepeat(keyrepeat.New().Timing),
		scale:     displayscale.New().Factor,
	}
}

// reporter makes the reports of the window of opened.
func (reader desktopReader) reporter(opened Backend) reporter {
	return reporter{graphics: opened.Graphics, gpu: opened.GPU, desktop: reader}
}

// reporter composes the report of the System page.
type reporter struct {
	graphics func() systeminfo.Graphics
	gpu      func() string
	desktop  desktopReader
}

// programName is the Program row of the report.
const programName = "uitoolkit showcase"

// read is the report as it is now: what systeminfo tells, the GPU row after the
// rendering rows when the renderer names its adapter, and a Desktop section.
func (reporter reporter) read() systeminfo.Report {
	report := systeminfo.Info{Graphics: reporter.graphics, Version: programName}.Read()
	if reporter.gpu != nil {
		for i, section := range report.Sections {
			if section.Title == "Rendering" {
				report.Sections[i].Rows = append(section.Rows, systeminfo.Row{Label: "GPU", Value: reporter.gpu()})
			}
		}
	}
	return systeminfo.Report{Sections: append(report.Sections, reporter.desktopSection())}
}

func (reporter reporter) desktopSection() systeminfo.Section {
	delay, interval := "reading", "reading"
	if timing := reporter.desktop.keyRepeat.timing.Load(); timing != nil {
		delay, interval = durationText(timing.delay), durationText(timing.interval)
	}
	scale := "unknown"
	if factor := reporter.desktop.scale(); factor > 0 {
		scale = fmt.Sprintf("%.2f", factor)
	}
	return systeminfo.Section{Title: "Desktop", Rows: []systeminfo.Row{
		{Label: "Key repeat delay", Value: delay},
		{Label: "Key repeat interval", Value: interval},
		{Label: "Display scale", Value: scale},
	}}
}

// durationText is a timing, "unknown" for the zero a source gives when it does
// not know.
func durationText(timing time.Duration) string {
	if timing <= 0 {
		return "unknown"
	}
	return timing.String()
}
