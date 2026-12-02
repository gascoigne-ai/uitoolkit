// Package x11 is the part of Xlib (libX11.so.6, loaded at run time through
// purego, without cgo) that a window of package wgpuwindow needs: one connection
// with one window, its events, the keyboard mapping, the pointer and the cursor.
//
// The events and how they are decoded from the bytes of an XEvent build on every
// system and are tested there against events recorded from Xvfb. The calls into
// Xlib are for Linux on amd64 and arm64, whose C layout (LP64, little endian)
// the offsets are of; testdata/x11-layout.c holds them to the headers.
//
// Everything an event holds comes from the X server, so it is untrusted: a
// decoder bounds what it reads and does not panic.
package x11
