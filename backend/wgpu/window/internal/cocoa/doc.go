// Package cocoa is the part of AppKit and QuartzCore (loaded at run time through
// purego and purego/objc, without cgo) that a window of package wgpuwindow needs:
// one NSWindow whose view has a CAMetalLayer, its events, the pointer, the
// modifier keys and the cursor. It is written from Apple's documentation.
//
// The events build on every system, so what package wgpuwindow makes of them is
// tested there. The calls into AppKit are for macOS on amd64 and arm64.
//
// AppKit is used from the main thread only. A program that imports package
// window keeps its main goroutine on that thread, and Open and every method of
// Window are called on it.
package cocoa
