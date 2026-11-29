// Package window runs a render.Host in a window of its own, drawn by
// wgpurender, without cgo. The window is an X11 one (under Wayland through
// XWayland); on other systems New fails with an error that wraps
// errors.ErrUnsupported.
//
//	opened, err := window.New(window.Title("demo"), window.Resizable())
//	if err != nil {
//		return err
//	}
//	defer opened.Close()
//	return opened.Run(newHost(opened.Device(), opened.ReadInput))
//
// Input is what Ebitengine reports through ebitenrender.ReadInput: states and
// durations in ticks, sixty a second. The system's key repeat changes no hold,
// so core repeats held keys with the timing the program gives its Sampler
// (desktop/keyrepeat); the characters the system repeats are typed.
//
// The window has no clipboard of its own (core.SystemClipboard is one), shows
// no text an input method has not committed, and scales nothing: the canvas is
// drawn texel for texel from the top left, so a canvas Layout makes smaller than
// the window leaves black at the right and bottom, and a larger one is clipped.
//
// The package is a pure core (the events, the input state, the phases, the
// pacing, the loop and what X11 events mean), which builds and is tested on
// every system, between two ports: the window system (internal/x11) and the
// surface of wgpu-native.
package window
