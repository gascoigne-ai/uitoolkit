package cocoa

// Spec is the window Open makes. Sizes are the size of the content in points.
type Spec struct {
	Title string
	// Width and Height are the size of the content.
	Width, Height int
	// MinWidth and MinHeight are the smallest content a user may resize to; 0 on
	// a side is none.
	MinWidth, MinHeight int
	Resizable           bool
	// Fullscreen has the window enter full screen once, after the first frame
	// is presented (see FramePresented). It is independent of Resizable.
	Fullscreen bool
}
