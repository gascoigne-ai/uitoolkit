package sections

import (
	"strings"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/desktop/systeminfo"
)

var fixedReport = systeminfo.Report{Sections: []systeminfo.Section{
	{Title: "Rendering", Rows: []systeminfo.Row{{Label: "Renderer", Value: "Ebitengine v2.10.5"}, {Label: "Vsync", Value: "on"}}},
	{Title: "System", Rows: []systeminfo.Row{{Label: "OS", Value: "linux/amd64"}}},
}}

// systemHost is a Host over two renderers that records what it is asked.
type systemHost struct {
	Host
	switched []int
	reads    int
}

func newSystemHost(choices ...RendererChoice) *systemHost {
	fake := &systemHost{}
	fake.Host = Host{
		Renderers:  choices,
		ReadSystem: func() systeminfo.Report { fake.reads++; return fixedReport },
		OnSwitch:   func(index int) { fake.switched = append(fake.switched, index) },
	}
	return fake
}

func openSystem(t *testing.T, fake *systemHost) (*Showcase, *core.Ctx, *fakeClock) {
	t.Helper()
	showcase, ctx, clock := newTestShowcase(t)
	showcase.SetHost(fake.Host)
	open(t, showcase, ctx, "system")
	return showcase, ctx, clock
}

func TestSystemPageSwitchAsksOnSwitchWithTheChipIndex(t *testing.T) {
	fake := newSystemHost(RendererChoice{Name: "ebiten"}, RendererChoice{Name: "wgpu"})
	showcase, ctx, _ := openSystem(t, fake)

	clickOn(t, showcase, ctx, `"wgpu"`)

	if len(fake.switched) != 1 || fake.switched[0] != 1 {
		t.Fatalf("OnSwitch calls %v, want [1]", fake.switched)
	}
}

func TestSystemPageActiveChipSwitchesNothing(t *testing.T) {
	fake := newSystemHost(RendererChoice{Name: "ebiten"}, RendererChoice{Name: "wgpu"})
	showcase, ctx, _ := openSystem(t, fake)

	clickOn(t, showcase, ctx, `"ebiten"`)

	if len(fake.switched) != 0 {
		t.Fatalf("OnSwitch calls %v, want none", fake.switched)
	}
}

func TestSystemPageNotesTellWhyAChipIsOffOrWhatItCosts(t *testing.T) {
	tests := []struct {
		name     string
		choices  []RendererChoice
		click    string
		wantNote string
		switched bool
	}{
		{"not built", []RendererChoice{{Name: "ebiten"}, {Name: "wgpu", Why: "not built: build with -tags wgpu"}},
			`"wgpu"`, "not built: build with -tags wgpu", false},
		{"restart", []RendererChoice{{Name: "ebiten", Restarts: true}, {Name: "wgpu"}},
			`"ebiten"`, "restarts the showcase", true},
		{"single renderer program", []RendererChoice{{Name: "wgpu"}}, `"wgpu"`, "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := newSystemHost(test.choices...)
			if test.name == "restart" {
				fake.Active = 1
			}
			showcase, ctx, _ := openSystem(t, fake)
			dump := layoutDump(ctx, showcase.SectionView(ctx))
			if test.wantNote != "" && !strings.Contains(dump, test.wantNote) {
				t.Errorf("no note %q in:\n%s", test.wantNote, dump)
			}
			if test.wantNote == "" && strings.Contains(dump, "restarts") {
				t.Errorf("a note where there is none:\n%s", dump)
			}

			clickOn(t, showcase, ctx, test.click)

			if got := len(fake.switched) == 1; got != test.switched {
				t.Errorf("OnSwitch calls %v, want a call: %v", fake.switched, test.switched)
			}
		})
	}
}

func TestSystemPageShowsEachSectionOfTheReport(t *testing.T) {
	fake := newSystemHost(RendererChoice{Name: "ebiten"})
	showcase, ctx, _ := openSystem(t, fake)
	frame(t, showcase, ctx)

	dump := layoutDump(ctx, showcase.SectionView(ctx))

	for _, want := range []string{"RENDERING", "Ebitengine v2.10.5", "linux/amd64", "Vsync"} {
		if !strings.Contains(dump, want) {
			t.Errorf("no %q in:\n%s", want, dump)
		}
	}
}

func TestSystemPageFormsDumpAlike(t *testing.T) {
	fake := newSystemHost(RendererChoice{Name: "ebiten", Restarts: true}, RendererChoice{Name: "wgpu", Why: "not built"})
	showcase, ctx, _ := openSystem(t, fake)
	frame(t, showcase, ctx)

	var dumps []string
	for form := range Forms {
		showcase.SetForm(form)
		dumps = append(dumps, layoutDump(ctx, showcase.SectionView(ctx)))
	}

	if dumps[0] != dumps[1] || !strings.Contains(dumps[0], "Ebitengine") {
		t.Errorf("Go:\n%s\nmarkup:\n%s", dumps[0], dumps[1])
	}
}

func TestSystemReportIsReadAtMostOncePerSecondAndOnlyOnItsPage(t *testing.T) {
	fake := newSystemHost(RendererChoice{Name: "ebiten"})
	showcase, ctx, clock := newTestShowcase(t)
	showcase.SetHost(fake.Host)

	frame(t, showcase, ctx)
	if fake.reads != 0 {
		t.Fatalf("read %d times on another page", fake.reads)
	}
	open(t, showcase, ctx, "system")
	frame(t, showcase, ctx)
	frame(t, showcase, ctx)
	clock.at = clock.at.Add(systemRefresh / 2)
	frame(t, showcase, ctx)
	if fake.reads != 1 {
		t.Fatalf("read %d times within a second, want 1", fake.reads)
	}
	clock.at = clock.at.Add(systemRefresh)
	frame(t, showcase, ctx)
	if fake.reads != 2 {
		t.Fatalf("read %d times after a second, want 2", fake.reads)
	}
	open(t, showcase, ctx, "buttons")
	clock.at = clock.at.Add(10 * time.Second)
	frame(t, showcase, ctx)
	if fake.reads != 2 {
		t.Fatalf("read %d times on another page, want 2", fake.reads)
	}
}
