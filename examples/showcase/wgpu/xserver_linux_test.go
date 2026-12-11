package main

import (
	"log"
	"os"
	"time"

	"github.com/ebitengine/purego"
)

// holdServer keeps a connection to the X server open while the tests run.
// Xvfb, as xvfb-run starts it, resets when its last client leaves, as when one
// test closes its window, and refuses a connection made meanwhile: the next
// test then failed with no display. The tests of other packages share the
// server, so it may be resetting when these start: the connection is tried for
// a while. Without a server or libX11 the tests that need one say so
// themselves.
func holdServer() (release func()) {
	name := os.Getenv("DISPLAY")
	if name == "" {
		return func() {}
	}
	library, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		log.Printf("no libX11 to hold the X server with: %v", err)
		return func() {}
	}
	var openDisplay func(name *byte) uintptr
	var closeDisplay func(display uintptr) int32
	purego.RegisterLibFunc(&openDisplay, library, "XOpenDisplay")
	purego.RegisterLibFunc(&closeDisplay, library, "XCloseDisplay")
	displayName := append([]byte(name), 0)
	const tries, pause = 100, 100 * time.Millisecond
	for range tries {
		if display := openDisplay(&displayName[0]); display != 0 {
			return func() { closeDisplay(display) }
		}
		time.Sleep(pause)
	}
	log.Print("no connection to the X server to hold")
	return func() {}
}
