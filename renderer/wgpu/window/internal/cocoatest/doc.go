// Package cocoatest is what the live tests of package wgpuwindow do to its window
// on macOS, from inside the process: they post NSEvents to the queue of their
// own application and send messages to their own windows. Nothing is posted to
// the system, so no permission is asked and no other program sees any of it.
//
// Only tests import it. Every function is called on the main thread, and window
// is the address of an NSWindow of this process.
package cocoatest
