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

// The selected segment is told apart by its accent outline, since its soft fill
// is close to the unselected one. The outline needs 3:1 against that fill and
// against the surfaces around the chip, with and without high contrast.
func TestSelectedSegmentOutlineContrast(t *testing.T) {
	catalog := NewCatalog(Builtins())
	for _, name := range []string{"dark", "light"} {
		for _, contrast := range []string{"normal", "high"} {
			theme := catalog.Theme(Prefs{Theme: name, Contrast: contrast})
			for _, back := range []core.Token{core.AccentSoft, core.Sunken, core.Bg, core.Frame, core.Panel} {
				if got := core.ContrastRatio(theme.Color(core.AccentLine), theme.Color(back)); got < 3 {
					t.Errorf("%s %s: accent-line on %s is %.2f:1, want at least 3:1", name, contrast, back, got)
				}
			}
		}
	}
}

// The focus ring is an accent ring with a line in the accent's text color
// inside it. On an Accent fill the ring does not show and the line carries the
// mark; on the other fills the line is close to them and the ring carries it.
// No one color reaches 3:1 on every fill, so each fill pins the one that does.
func TestFocusRingContrast(t *testing.T) {
	catalog := NewCatalog(Builtins())
	carries := map[core.Token]core.Token{
		core.Accent: core.AccentText,
		core.Bg:     core.AccentLine, core.AccentSoft: core.AccentLine, core.Sunken: core.AccentLine,
		core.Frame: core.AccentLine, core.Panel: core.AccentLine,
	}
	for _, name := range []string{"dark", "light"} {
		for _, contrast := range []string{"normal", "high"} {
			theme := catalog.Theme(Prefs{Theme: name, Contrast: contrast})
			if got := core.ContrastRatio(theme.Color(core.AccentText), theme.Color(core.AccentLine)); got < 3 {
				t.Errorf("%s %s: the ring's two colors are %.2f:1, want at least 3:1", name, contrast, got)
			}
			for fill, carrier := range carries {
				if got := core.ContrastRatio(theme.Color(carrier), theme.Color(fill)); got < 3 {
					t.Errorf("%s %s: %s on %s is %.2f:1, want at least 3:1", name, contrast, carrier, fill, got)
				}
			}
		}
	}
}

// A disabled selected segment keeps its accent outline on the Track fill.
func TestDisabledSelectedSegmentOutlineContrast(t *testing.T) {
	for name, theme := range map[string]core.Theme{"dark": Dark(), "light": Light()} {
		if got := core.ContrastRatio(theme.Color(core.AccentLine), theme.Color(core.Track)); got < 3 {
			t.Errorf("%s: accent-line on track is %.2f:1, want at least 3:1", name, got)
		}
	}
}

// The active tab is told apart by the accent bar on its top, which needs 3:1
// against the tab's fill and the strip behind it: Bg, or Frame where the strip
// sits on the window's chrome.
func TestActiveTabBarContrast(t *testing.T) {
	catalog := NewCatalog(Builtins())
	for _, name := range []string{"dark", "light"} {
		for _, contrast := range []string{"normal", "high"} {
			theme := catalog.Theme(Prefs{Theme: name, Contrast: contrast})
			for _, back := range []core.Token{core.Bg, core.Frame} {
				if got := core.ContrastRatio(theme.Color(core.AccentLine), theme.Color(back)); got < 3 {
					t.Errorf("%s %s: accent-line on %s is %.2f:1, want at least 3:1", name, contrast, back, got)
				}
			}
		}
	}
}

// A selected list row is soft-filled with an accent bar. Its text must read on
// the fill, and the bar must stand out from it.
func TestSelectedRowContrast(t *testing.T) {
	for name, theme := range map[string]core.Theme{"dark": Dark(), "light": Light()} {
		for front, least := range map[core.Token]float64{core.Text: 4.5, core.Muted: 4.5, core.Accent: 3} {
			if got := core.ContrastRatio(theme.Color(front), theme.Color(core.AccentSoft)); got < least {
				t.Errorf("%s: %s on accent-soft is %.2f:1, want at least %.1f:1", name, front, got, least)
			}
		}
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
