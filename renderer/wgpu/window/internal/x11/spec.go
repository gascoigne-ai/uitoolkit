package x11

import (
	"encoding/binary"
	"image"
)

// Spec is the window Create makes. Sizes are in physical pixels.
type Spec struct {
	Title string
	// Width and Height are the size of the window.
	Width, Height int
	// MinWidth and MinHeight are the smallest size a user may resize to; 0 on a
	// side is none. A window that is not Resizable ignores them: its size is its
	// only one.
	MinWidth, MinHeight int
	Resizable           bool
	// Fullscreen asks the window manager, before the window is mapped, to show
	// it over the whole screen (_NET_WM_STATE_FULLSCREEN). It is independent of
	// Resizable: a fixed window can be fullscreen. The window is created at
	// Width by Height, which is what it has where no window manager runs and what
	// the manager restores when the user leaves fullscreen.
	Fullscreen bool
	// Icon is the icon of the window, one image per size, in the order the
	// window manager is told them (_NET_WM_ICON, see iconProperty); none sets
	// no property.
	Icon []image.Image
}

// normalHints is the XSizeHints the window manager is told through
// WM_NORMAL_HINTS: the size as both limits of a window that is not resizable,
// the minimum of one that is and has one, and nil for a resizable window with
// none, which gets no hints at all.
//
// A fullscreen window gets none either, as under GLFW: the manager sizes it to
// the screen, and a limit would be a reason for some to refuse. A user who
// leaves fullscreen with a shortcut of the manager then has a window with no
// size limits.
func normalHints(spec Spec) []byte {
	if spec.Fullscreen {
		return nil
	}
	minWidth, minHeight, maxWidth, maxHeight := spec.MinWidth, spec.MinHeight, 0, 0
	flags := uint64(pMinSize)
	switch {
	case !spec.Resizable:
		minWidth, minHeight, maxWidth, maxHeight = spec.Width, spec.Height, spec.Width, spec.Height
		flags |= pMaxSize
	case spec.MinWidth <= 0 && spec.MinHeight <= 0:
		return nil
	}
	hints := make([]byte, sizeofSizeHints)
	binary.LittleEndian.PutUint64(hints[offsetHintFlags:], flags)
	for offset, value := range map[int]int{
		offsetHintMinWidth: minWidth, offsetHintMaxWidth: maxWidth,
		offsetHintMinHeight: minHeight, offsetHintMaxHeight: maxHeight,
	} {
		binary.LittleEndian.PutUint32(hints[offset:], uint32(value))
	}
	return hints
}

// wmStates are the states of _NET_WM_STATE the window is created with, by the
// names of their atoms; none means the property is not set. Only Fullscreen has
// one, and it is set before the window is mapped, where the window manager reads
// it, rather than sent as a ClientMessage after (as GLFW does): that needs no
// window manager to be there to answer, and the window never shows at the other
// size first.
func wmStates(spec Spec) []string {
	if spec.Fullscreen {
		return []string{"_NET_WM_STATE_FULLSCREEN"}
	}
	return nil
}
