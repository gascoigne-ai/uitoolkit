package inputparity

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// privateDisplayVariable opts a display in to the script. It names the display,
// so that it says nothing of another, and only the Makefile sets it, to the
// display of an Xvfb it starts for this test.
const privateDisplayVariable = "UITOOLKIT_PARITY_DISPLAY"

// serverMarks are what a server shows of being someone's desktop.
type serverMarks struct {
	// redirected is that a client has the SubstructureRedirect of the root
	// window, which every window manager takes.
	redirected bool
	// wmCheck is that the root window has _NET_SUPPORTING_WM_CHECK.
	wmCheck bool
}

// refusal is why the script may not be played into the server of display, nil
// when it may.
func refusal(display, optIn string, marks serverMarks) error {
	switch {
	case display == "":
		return errors.New("DISPLAY is not set")
	case optIn != display:
		return fmt.Errorf("%s is %q, which does not name the display %q: make test names the one of an Xvfb of its own",
			privateDisplayVariable, optIn, display)
	case marks.redirected:
		return fmt.Errorf("the display %q has a window manager, so it is no private server", display)
	case marks.wmCheck:
		return fmt.Errorf("the root window of the display %q has _NET_SUPPORTING_WM_CHECK, so it is no private server", display)
	}
	return nil
}

// The script presses every key there is, the power, sleep and lock keys among
// them, and clicks and drags: on someone's desktop it must never run.
func TestTheScriptIsRefusedAllButAPrivateServer(t *testing.T) {
	cases := []struct {
		name, display, optIn string
		marks                serverMarks
		// want is part of the refusal, empty when the script may run.
		want string
	}{
		{name: "a private server that is opted in", display: ":99", optIn: ":99"},
		{name: "no display", display: "", optIn: "", want: "DISPLAY is not set"},
		{name: "a desktop nobody opted in", display: ":0", optIn: "", want: privateDisplayVariable},
		{name: "an opt-in of another display", display: ":0", optIn: ":99", want: privateDisplayVariable},
		{name: "an opt-in that only says yes", display: ":0", optIn: "1", want: privateDisplayVariable},
		{name: "a window manager, opted in or not", display: ":99", optIn: ":99",
			marks: serverMarks{redirected: true}, want: "window manager"},
		{name: "a window manager's mark, opted in or not", display: ":99", optIn: ":99",
			marks: serverMarks{wmCheck: true}, want: "_NET_SUPPORTING_WM_CHECK"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := refusal(testCase.display, testCase.optIn, testCase.marks)

			if testCase.want == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("refusal = %v, want one about %q", err, testCase.want)
			}
		})
	}
}
