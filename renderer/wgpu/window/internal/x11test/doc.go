// Package x11test is a second connection to the X server for the live tests of
// the window: it plays the part of the user and of a window manager, moving the
// focus, pressing keys and buttons (XTEST, libXtst.so.6), and resizing, closing
// and destroying the window. It is for Linux, and only tests import it.
//
// An X server without a window manager, as Xvfb is, gives no window the focus
// and puts a new window at the top left of the screen.
package x11test
