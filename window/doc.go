// Package window is the contract of a renderer's window: the options an
// application asks for, the Config they fold into, and the Runner that shows
// the window and runs a render.Host in it. An application builds a Config
// once and starts the same way on every renderer.
//
// It is a package of its own and not part of render because render is what the
// toolkit draws through, and the toolkit never opens a window. It imports only
// render and the standard library, and no type of a renderer or an OS library
// appears in it.
//
// Template attributes (API rule 9) do not apply: templates build view trees,
// not windows.
//
// Options (all set a Config, a later one wins, a flag cannot be turned off):
//
//   - [Title]: the title, default empty
//   - [Size]: the size in logical pixels, default 640x480; with [Fullscreen]
//     the size when leaving full screen
//   - [MinSize]: the smallest size the user can resize to, default none
//   - [Resizable]: the user may resize the window
//   - [Fullscreen]: start in full screen
//   - [Icon]: the images of the window's own title-bar and taskbar icon
//
// Types:
//
//   - [Config] and [NewConfig]: the folded options, with getters
//   - [Feature]: an option a platform may lack; [Config.Asked] lists those set
//   - [UnsupportedError]: a feature the platform lacks, wraps errors.ErrUnsupported
//   - [Config.Check]: refuses a bad size or a feature the platform lacks
//   - [Runner]: what a renderer implements
//
// A Runner calls [Config.Check] at the start of Run, so an option a platform
// cannot honor is an error and never silently ignored.
package window
