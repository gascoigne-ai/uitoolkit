package host

import "github.com/gascoigne-ai/uitoolkit/window"

// Option is a setting of New, which the tests use to open a window the way a
// program does with wgpuwindow.New: the public options are folded into Settings
// by the facade, and its own test pins that.
type Option func(*Settings)

// LibraryPath is the wgpu-native to load.
func LibraryPath(path string) Option {
	return func(asked *Settings) { asked.LibraryPath = path }
}

// New opens a window with config and the options.
func New(config window.Config, opts ...Option) (*Loop, error) {
	asked := Settings{Config: config}
	for _, option := range opts {
		option(&asked)
	}
	return Open(asked)
}
