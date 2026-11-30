// Package inputparity holds the input of the wgpu window to that of
// Ebitengine's. It is a test alone, since only this module links both
// renderers, and runs on Linux, where one script of XTEST events can be played
// into a window of each. The script presses every key there is, the power,
// sleep and lock keys among them, and clicks and drags, so it runs only on a
// private X server: UITOOLKIT_PARITY_DISPLAY has to name the display, which has
// to have no window manager. make test starts such an Xvfb; without that
// variable the test skips.
package inputparity
