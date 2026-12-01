package window

import (
	"image"
	"slices"
)

const (
	defaultWidth  = 640
	defaultHeight = 480
)

// Option sets one setting of a Config. A later option wins.
type Option func(*Config)

// Config is the window an application asks for: the options folded into one
// value. Make it with NewConfig; the zero Config is not a usable window.
type Config struct {
	title               string
	width, height       int
	minWidth, minHeight int
	resizable           bool
	fullscreen          bool
	icon                []image.Image
}

// NewConfig folds opts into a Config. It is the one place of the defaults:
// no title, 640x480, no minimum size, a fixed size, a window, no icon.
func NewConfig(opts ...Option) Config {
	config := Config{width: defaultWidth, height: defaultHeight}
	for _, opt := range opts {
		opt(&config)
	}
	return config
}

// Title sets the window title. The default is empty.
func Title(title string) Option {
	return func(config *Config) { config.title = title }
}

// Size sets the size of the window in logical pixels, before the device scale.
// The default is 640x480. With Fullscreen it is the size when leaving full
// screen.
func Size(width, height int) Option {
	return func(config *Config) { config.width, config.height = width, height }
}

// MinSize sets the smallest size in logical pixels the user can resize the
// window to. The default is none (0, 0). It cannot exceed Size.
func MinSize(width, height int) Option {
	return func(config *Config) { config.minWidth, config.minHeight = width, height }
}

// Resizable lets the user resize the window. Without it the size is fixed.
func Resizable() Option {
	return func(config *Config) { config.resizable = true }
}

// Fullscreen starts the window in full screen.
func Fullscreen() Option {
	return func(config *Config) { config.fullscreen = true }
}

// Icon sets the images of the window's own title-bar and taskbar icon, one per
// size; the platform picks the best fit. It copies images. Icon() with none
// clears an earlier icon. A renderer that cannot show a window icon returns an
// UnsupportedError from Run; macOS has none, and its Dock icon is
// desktop.SetDockIcon.
func Icon(images ...image.Image) Option {
	return func(config *Config) { config.icon = slices.Clone(images) }
}

// Title returns the window title.
func (config Config) Title() string { return config.title }

// Size returns the width and height in logical pixels.
func (config Config) Size() (width, height int) { return config.width, config.height }

// MinSize returns the smallest width and height in logical pixels; 0, 0 is
// none.
func (config Config) MinSize() (width, height int) { return config.minWidth, config.minHeight }

// Resizable reports whether the user may resize the window.
func (config Config) Resizable() bool { return config.resizable }

// Fullscreen reports whether the window starts in full screen.
func (config Config) Fullscreen() bool { return config.fullscreen }

// Icon returns a copy of the icon images; none when no icon was asked for.
func (config Config) Icon() []image.Image { return slices.Clone(config.icon) }
