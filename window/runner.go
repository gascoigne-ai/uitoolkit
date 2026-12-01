package window

import "github.com/gascoigne-ai/uitoolkit/render"

// Runner is a renderer's window: it shows the window a Config describes and
// runs a render.Host in it. Each renderer has one, made from a Config.
//
//   - Run runs once. It calls Config.Check before it shows anything, so a
//     bad size or an option the platform lacks is an error and no window
//     opens.
//   - Run returns nil when the window is asked to close, and an error when
//     the host, the window or the surface fails.
//   - Close releases everything. It is safe to call twice, before Run and
//     after it. Called while Run runs, it ends Run with nil.
//   - Make the Runner and call Run on the main goroutine: macOS needs it.
//   - A limit of one renderer, such as its largest window side, is that
//     renderer's error and not part of this contract.
type Runner interface {
	Run(host render.Host) error
	Close()
}
