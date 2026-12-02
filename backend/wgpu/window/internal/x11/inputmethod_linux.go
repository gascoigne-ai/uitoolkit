//go:build linux && (amd64 || arm64)

package x11

// inputMethodDestroyed is told that Xlib is about to free the input method im
// and its contexts, as it does when the server of an input method exits. The
// window forgets both, so neither is used or destroyed again, and types from
// the keysyms, as one with no input method does. Another server is not looked
// for. It is called while Xlib reads an event, and must not call into Xlib.
func inputMethodDestroyed(im uintptr) {
	if found, ok := process.inputMethods.LoadAndDelete(im); ok {
		conn := found.(*Conn)
		conn.im, conn.ic = 0, 0
	}
}
