package cocoa

// The constants of AppKit the style of a window is made of (NSWindow.h).
const (
	// NSWindowStyleMask.
	styleTitled         = 1 << 0
	styleClosable       = 1 << 1
	styleMiniaturizable = 1 << 2
	styleResizable      = 1 << 3
	styleFullScreen     = 1 << 14
	// NSWindowCollectionBehavior.
	managed           = 1 << 2
	fullScreenPrimary = 1 << 7
	fullScreenNone    = 1 << 9
)

// windowStyle is the style mask and the collection behavior of the window of
// spec. A fixed window is not a window of full screen of its own (the green
// button is gone), a resizable one is, and in the Spaces of the desktop.
func windowStyle(spec Spec) (style, behavior uint64) {
	style, behavior = styleTitled|styleClosable|styleMiniaturizable, fullScreenNone
	if spec.Resizable {
		style, behavior = style|styleResizable, managed|fullScreenPrimary
	}
	return style, behavior
}

// fullScreenBehavior is current with what toggleFullScreen: needs: the window may
// be a window of full screen, and not one that is none.
func fullScreenBehavior(current uint64) uint64 {
	return (current | fullScreenPrimary) &^ fullScreenNone
}
