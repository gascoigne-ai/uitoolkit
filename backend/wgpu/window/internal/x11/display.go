package x11

import (
	"errors"
	"fmt"
)

// errNoDisplay is a program started without DISPLAY.
var errNoDisplay = errors.New("no X display: DISPLAY is not set")

// displayError is why XOpenDisplay returned no display, given DISPLAY. With
// DISPLAY set the server refused or is gone; Xvfb as xvfb-run starts it also
// refuses while it resets after its last client left.
func displayError(display string) error {
	if display == "" {
		return errNoDisplay
	}
	return fmt.Errorf("cannot open X display %q: no server there, or it refused the connection", display)
}
