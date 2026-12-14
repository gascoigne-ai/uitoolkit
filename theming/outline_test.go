package theming

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
)

// BorderStrong outlines controls, so it needs the 3:1 WCAG asks of a control's
// edge, and Faint is text, so it needs 4.5:1, on every surface they sit on.
// Faint is also the label of a disabled control on the Track fill. WCAG
// exempts inactive controls from a contrast minimum, so that pair has a lower
// floor, which only keeps the label legible.
func TestControlOutlinesAndFaintTextContrast(t *testing.T) {
	surfaces := []core.Token{core.Sunken, core.Bg, core.Frame, core.Panel}
	for name, theme := range map[string]core.Theme{"dark": Dark(), "light": Light()} {
		check := func(front, back core.Token, least float64) {
			if got := core.ContrastRatio(theme.Color(front), theme.Color(back)); got < least {
				t.Errorf("%s: %s on %s is %.2f:1, want at least %.2f:1", name, front, back, got, least)
			}
		}
		for _, surface := range surfaces {
			check(core.BorderStrong, surface, 3)
			check(core.Faint, surface, 4.5)
		}
		check(core.Faint, core.Track, 4)
	}
}

// Buttons, inputs and the selects share one corner radius.
func TestControlsShareTheRadius(t *testing.T) {
	for name, theme := range map[string]core.Theme{"dark": Dark(), "light": Light()} {
		for _, control := range []string{"button", "icon-button", "primary", "field"} {
			if got := theme.Style(control).Radius; got != 4 {
				t.Errorf("%s: %s radius %v, want 4", name, control, got)
			}
		}
	}
}
