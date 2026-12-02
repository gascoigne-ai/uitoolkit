// Package rendertest holds what tests need of package render: in-memory fakes
// and the golden suite every renderer must pass.
//
// The fakes are a Canvas and an Offscreen that record what is drawn on them, an
// Image that is only its bounds and a font with fixed metrics. They need no
// GPU and hold no pixels.
//
// RunSuite draws the scenes of the suite with a renderer, which together use
// every Canvas method and Offscreen.Clear, and compares each picture with its
// golden within the Tolerance the renderer declares. Only picks scenes, for a
// renderer that is being written; WriteGoldens is how the reference renderer
// makes the goldens, and the comment of RunSuite says where and how. Compare
// and Difference.Within are the comparison itself, for other pictures.
//
// CheckAPI is the other check a renderer module runs: that its exported API
// names no type of a library it draws with, no internal package, no uintptr
// and no unsafe.Pointer, bar the exceptions it lists.
package rendertest
