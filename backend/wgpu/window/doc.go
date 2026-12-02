// Package wgpuwindow runs a render.Host in a window of its own, drawn by
// wgpurender, without cgo. The window is an X11 one on Linux (under Wayland
// through XWayland) and an AppKit one on macOS; on other systems New fails with
// an error that wraps errors.ErrUnsupported.
//
// AppKit is used from the main thread only. On macOS a program that imports this
// package keeps its main goroutine on that thread, and calls New and every
// method of the Window from it; New fails from another goroutine. There, do not
// call the Run of a second window from inside the first one's host: both loops
// drain the autorelease pool of a turn, which is one for the thread, and from a
// turn drawn during a resize that drains pools still in use, which ends the
// process.
//
//	config := window.NewConfig(window.Title("demo"), window.Resizable())
//	opened, err := wgpuwindow.New(config)
//	if err != nil {
//		return err
//	}
//	defer opened.Close()
//	return opened.Run(newHost(opened.Device(), opened.ReadInput))
//
// New loads wgpu-native from LibraryPath, or UITOOLKIT_WGPU_LIB, or the pinned
// release installed in the user's data directory, which it first downloads and
// checks against the sha256 of the pin, with progress lines on standard
// output. NoDownload, or UITOOLKIT_WGPU_NO_DOWNLOAD=1, turns the download off
// and leaves the platform's search path.
//
// The window is a window.Runner: New takes the window.Config the application
// asks for, and checks it before anything opens (Run checks it again). Resizable,
// MinSize and Fullscreen are supported, and Icon on X11; Icon on macOS is a
// *window.UnsupportedError.
//
// Input is what Ebitengine reports through ebitenrender.ReadInput: states and
// durations in ticks, sixty a second. The system's key repeat changes no hold,
// so core repeats held keys with the timing the program gives its Sampler
// (desktop/keyrepeat); the characters the system repeats are typed.
//
// Adapter says which GPU the window draws with (its name, graphics API and
// kind), and ReadGraphics is the graphics side of the running window for
// systeminfo.Info: name and version of the renderer, graphics API, frames per
// second measured from the presents, scale and size. The monitor is not known.
//
// The window has no clipboard of its own (core.SystemClipboard is one), shows
// no text an input method has not committed, and scales nothing: the canvas is
// drawn texel for texel from the top left, so a canvas Layout makes smaller than
// the window leaves black at the right and bottom, and a larger one is clipped.
//
// The package is the face of internal/host, which holds the machinery: a pure
// core (the events, the input state, the phases, the pacing, the loop and what
// X11 and AppKit events mean), which builds and is tested on every system,
// between two ports: the window system (internal/x11, internal/cocoa) and the
// surface of wgpu-native.
package wgpuwindow
