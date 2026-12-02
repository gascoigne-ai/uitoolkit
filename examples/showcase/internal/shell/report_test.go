package shell

import (
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// idleDesktop is a desktop that has read nothing, so that no test asks the one
// it runs on.
func idleDesktop() desktopReader {
	return desktopReader{keyRepeat: &keyRepeatReading{}, scale: func() float64 { return 0 }}
}

func TestKeyRepeatIsReadOffTheCallingGoroutine(t *testing.T) {
	release := make(chan struct{})
	blocking := func() (time.Duration, time.Duration) {
		<-release
		return 400 * time.Millisecond, 30 * time.Millisecond
	}

	reading := startKeyRepeat(blocking)

	if reading.timing.Load() != nil {
		t.Fatal("the timing was there before the read returned")
	}
	reporter := reporter{desktop: desktopReader{keyRepeat: reading, scale: func() float64 { return 2 }}}
	if got := reporter.read().Value("Key repeat delay"); got != "reading" {
		t.Errorf("delay while reading = %q, want reading", got)
	}
	close(release)
	deadline := time.Now().Add(5 * time.Second)
	for reading.timing.Load() == nil {
		if time.Now().After(deadline) {
			t.Fatal("the read never finished")
		}
		time.Sleep(time.Millisecond)
	}
	report := reporter.read()
	if report.Value("Key repeat delay") != "400ms" || report.Value("Key repeat interval") != "30ms" {
		t.Errorf("timing %q %q, want 400ms 30ms", report.Value("Key repeat delay"), report.Value("Key repeat interval"))
	}
}

func TestDesktopSectionSaysUnknownForWhatTheDesktopDoesNotTell(t *testing.T) {
	reading := &keyRepeatReading{}
	reading.timing.Store(&keyTiming{})
	reporter := reporter{desktop: desktopReader{keyRepeat: reading, scale: func() float64 { return 0 }}}

	report := reporter.read()

	for _, label := range []string{"Key repeat delay", "Key repeat interval", "Display scale"} {
		if got := report.Value(label); got != "unknown" {
			t.Errorf("%s = %q, want unknown", label, got)
		}
	}
}

func TestDesktopSectionShowsTheScaleFactor(t *testing.T) {
	reporter := reporter{desktop: desktopReader{keyRepeat: &keyRepeatReading{}, scale: func() float64 { return 1.5 }}}

	if got := reporter.read().Value("Display scale"); got != "1.50" {
		t.Errorf("Display scale = %q, want 1.50", got)
	}
}

func TestReportAddsTheGPURowToTheRenderingSection(t *testing.T) {
	reporter := reporter{
		graphics: func() render.Graphics { return render.Graphics{Renderer: "wgpu"} },
		gpu:      func() string { return "llvmpipe, CPU" },
		desktop:  idleDesktop(),
	}

	report := reporter.read()

	var titles []string
	for _, section := range report.Sections {
		titles = append(titles, section.Title)
	}
	if got := report.Value("GPU"); got != "llvmpipe, CPU" {
		t.Errorf("GPU = %q (sections %v)", got, titles)
	}
	if report.Sections[0].Title != "Rendering" || report.Sections[len(report.Sections)-1].Title != "Desktop" {
		t.Errorf("sections %v, want Rendering first and Desktop last", titles)
	}
}

func TestReportWithoutAGPUSourceHasNoGPURow(t *testing.T) {
	reporter := reporter{graphics: func() render.Graphics { return render.Graphics{Renderer: "Ebitengine"} }, desktop: idleDesktop()}

	if got := reporter.read().Value("GPU"); got != "" {
		t.Errorf("GPU = %q, want no row", got)
	}
}
