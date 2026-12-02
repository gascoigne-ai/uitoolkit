package x11

import "encoding/binary"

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
}

// normalHints is the XSizeHints the window manager is told through
// WM_NORMAL_HINTS: the size as both limits of a window that is not resizable,
// the minimum of one that is and has one, and nil for a resizable window with
// none, which gets no hints at all.
func normalHints(spec Spec) []byte {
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
