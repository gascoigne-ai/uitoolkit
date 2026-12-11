// Package wgpubackend opens what the wgpu renderer gives the showcase: a
// window of backend/wgpu/window.
package wgpubackend

import (
	"fmt"
	"maps"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/window"
	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// NoiseFloor is the channel gap that counts as how a blend rounds, as for the
// scenes of the renderer.
const NoiseFloor = 2

// marginPercent is what each pixel limit allows over its measurement: the
// user approved the table with a small margin (2026-12-11), so that a few
// pixels of noise between one Mac or runner and another do not fail CI, as
// Metal's 351 against a limit of 349 for typography-2x did. The worst step
// has no margin: a new kind of difference shows there first.
const marginPercent = 5

// upTo forgives measured pixels beyond the noise floor and marginPercent more,
// rounded up, none by more than worst.
func upTo(measured int, worst uint8) rendertest.Tolerance {
	pixels := (measured*(100+marginPercent) + 99) / 100
	return rendertest.Tolerance{NoiseFloor: NoiseFloor, MaxPixels: pixels, MaxDelta: worst}
}

// tolerances is what each shot of shell.Shots may differ by from its golden,
// which Ebitengine draws: the pixels beyond the noise floor and the worst step
// of a channel. Approved by the user (2026-12-11, task 022) with the margin of
// upTo, together with the classes below.
//
// Measured by TestWgpuGolden of examples/showcase/wgpu (go test -v) with the
// pinned wgpu-native v29.0.1.1, as pixels beyond the noise floor and worst
// step. The first Metal and lavapipe columns are of the goldens before task
// 023 (2026-11-30); the last two are of the goldens without the Form chips of
// the top bar (lavapipe 2026-12-10, Metal 2026-12-11). Each limit is the larger
// of the last two columns, with upTo's margin; each worst step is the larger of
// the two platforms.
//
//	                        Metal, Apple silicon   lavapipe, amd64   lavapipe        Metal
//	                        2026-11-30             2026-11-30        2026-12-10      2026-12-11
//	shot                    beyond worst           beyond worst      beyond worst    beyond worst
//	buttons                   1009    57             1093    57        1046    57       967    57
//	text                       469    50              525    50         478    50       427    50
//	toggles                    708    63              756    62         709    62       666    63
//	lists                      274    50              305    50         258    50       232    50
//	layout                     559    50              608    50         561    50       517    50
//	overlays-menu              826    78              881    78         834    78       784    78
//	overlays-tooltip           618    50              670    50         623    50       576    50
//	overlays-dialog            348    48              406    47         373    47       320    48
//	overlays-panel             453    48              518    47         485    47       425    48
//	overlays-resizable         277    30              327    30         294    30       249    30
//	overlays-toasts            599    50              653    50         606    50       557    50
//	code                       319    50              349    50         302    50       277    50
//	images                    3159    80             3178    80        3131    80      3117    80
//	typography                 235    50              265    50         218    50       193    50
//	theming                    902    63              968    62         921    62       860    63
//	system                     n/a   n/a              312    50         265    50       235    50
//	theming-light              925    74              930    73         889    73       881    74
//	theming-high-contrast      941    63             1004    62         957    62       899    63
//	typography-2x              431    58              428    59         349    59       351    58
//
// The system row was added with the System page (2026-12-02), measured on
// lavapipe first; Metal measured it on 2026-12-11. The new nav row
// of every shot moved no number of the others; removing the Form chips took
// only the rims of their rounded shapes.
//
// The causes, with what each takes of the pixels beyond the floor as
// TestShowcaseDiffersOnlyOnRoundedPathAndTextOps of that program logs it, shot
// by shot (go test -v), which also holds them to their places:
//
//   - The rim of a rounded shape, as in the scenes of the renderer
//     (suite_test.go there): it is covered by its distance here and in the
//     reference by samples of a flattened outline. In every shot, 218 to 924
//     pixels on lavapipe (2026-12-10), worst 74.
//   - The edges of icons, paths drawn into masks, covered by area here and by
//     eighths there, as in those scenes. Up to 376 pixels, worst 78, but in
//     images, whose 28 icons take 2614 on Metal and 2604 on lavapipe, worst 80.
//   - The two pictures of images drawn below half their size, 310 pixels on
//     Metal and 309 on lavapipe, worst 67: Ebitengine draws them from copies it
//     has filtered down (mipmaps), the renderer from the closest texels of the
//     picture, as render.FilterLinear says. With the mipmaps off, Ebitengine has
//     the picture at a third exactly as the renderer does and the one at a
//     sixth within 1; the one at two thirds has none either way (2026-11-30,
//     lavapipe).
//   - 2 pixels of theming-light and 3 of typography-2x, on Metal alone, 3 off:
//     where the two passes of a string round once more than the floor counts.
//
// A failure is therefore a bug of a renderer, unless a new class is found,
// written down here and approved by the user. Do not raise the numbers to pass:
// a new measurement goes into its column and the limit follows it.
var tolerances = map[string]rendertest.Tolerance{
	"buttons":               upTo(1046, 57),
	"text":                  upTo(478, 50),
	"toggles":               upTo(709, 63),
	"lists":                 upTo(258, 50),
	"layout":                upTo(561, 50),
	"overlays-menu":         upTo(834, 78),
	"overlays-tooltip":      upTo(623, 50),
	"overlays-dialog":       upTo(373, 48),
	"overlays-panel":        upTo(485, 48),
	"overlays-resizable":    upTo(294, 30),
	"overlays-toasts":       upTo(606, 50),
	"code":                  upTo(302, 50),
	"images":                upTo(3131, 80),
	"typography":            upTo(218, 50),
	"theming":               upTo(921, 63),
	"system":                upTo(265, 50),
	"theming-light":         upTo(889, 74),
	"theming-high-contrast": upTo(957, 63),
	"typography-2x":         upTo(351, 59),
}

// Open makes the showcase's window, which Run shows, with the wgpu-native at
// library; empty is the installed or downloaded pinned release (or
// UITOOLKIT_WGPU_LIB). On macOS it is called on the
// main thread.
func Open(config window.Config, library string) (shell.Backend, error) {
	opened, err := wgpuwindow.New(config, wgpuwindow.LibraryPath(library))
	if err != nil {
		return shell.Backend{}, err
	}
	return shell.Backend{
		Window:     opened,
		Device:     opened.Device(),
		ReadInput:  opened.ReadInput,
		Tolerances: maps.Clone(tolerances),
		Graphics:   opened.ReadGraphics,
		GPU: func() string {
			adapter := opened.Adapter()
			return fmt.Sprintf("%s (%s, %s)", adapter.Name, adapter.Backend, adapter.Type)
		},
	}, nil
}
