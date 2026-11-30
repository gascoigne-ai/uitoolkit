package x11

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

// layout is the constants above under the names testdata/x11-layout.c prints
// them by, for the test that holds them to the table the headers give.
func layout() map[string]int {
	return map[string]int{
		"sizeof.XEvent": sizeofEvent, "sizeof.XIMCallback": sizeofIMCallback,
		"XIMCallback.callback": offsetIMCallbackFn, "sizeof.XSizeHints": sizeofSizeHints,
		"sizeof.XSetWindowAttributes": sizeofSetWindowAttributes, "sizeof.long": sizeofLong,
		"XAnyEvent.type": offsetType, "XAnyEvent.window": offsetWindow, "XKeyEvent.time": offsetTime,
		"XKeyEvent.state": offsetState, "XKeyEvent.keycode": offsetKeycode, "XButtonEvent.button": offsetButton,
		"XFocusChangeEvent.mode": offsetFocusMode, "XConfigureEvent.width": offsetWidth,
		"XConfigureEvent.height": offsetHeight, "XClientMessageEvent.message_type": offsetMessageType,
		"XClientMessageEvent.format": offsetMessageFormat, "XClientMessageEvent.data": offsetMessageData,
		"XSizeHints.flags": offsetHintFlags, "XSizeHints.min_width": offsetHintMinWidth,
		"XSizeHints.min_height": offsetHintMinHeight, "XSizeHints.max_width": offsetHintMaxWidth,
		"XSizeHints.max_height": offsetHintMaxHeight, "XSetWindowAttributes.event_mask": offsetAttributesMask,
		"KeyPress": keyPress, "KeyRelease": keyRelease, "ButtonPress": buttonPress,
		"ButtonRelease": buttonRelease, "FocusIn": focusIn, "FocusOut": focusOut,
		"DestroyNotify": destroyNotify, "UnmapNotify": unmapNotify, "MapNotify": mapNotify,
		"ConfigureNotify": configureNotify, "ClientMessage": clientMessage,
		"MappingNotify": mappingNotify, "MappingKeyboard": mappingKeyboard,
		"XkbUseCoreKbd": xkbUseCoreKbd, "XkbNewKeyboardNotifyMask": xkbNewKeyboardNotifyMask,
		"XkbMapNotifyMask":      xkbMapNotifyMask,
		"XMappingEvent.request": offsetMappingRequest, "NotifyNormal": notifyNormal,
		"NotifyGrab": NotifyGrab, "NotifyUngrab": NotifyUngrab, "ShiftMask": ShiftMask,
		"ControlMask": ControlMask, "Mod1Mask": Mod1Mask, "KeyPressMask": keyPressMask,
		"KeyReleaseMask": keyReleaseMask, "ButtonPressMask": buttonPressMask,
		"ButtonReleaseMask": buttonReleaseMask, "ExposureMask": exposureMask,
		"StructureNotifyMask": structureNotifyMask, "FocusChangeMask": focusChangeMask,
		"CWEventMask": cwEventMask, "InputOutput": inputOutput, "PMinSize": pMinSize, "PMaxSize": pMaxSize,
		"PropModeReplace": propModeReplace, "XA_CARDINAL": atomCardinal, "XA_STRING": atomString,
		"XA_WM_CLASS": atomWMClass, "QueuedAfterReading": queuedAfterReading,
		"XBufferOverflow": bufferOverflow, "XLookupChars": lookupChars, "XLookupBoth": lookupBoth,
		"XIMPreeditNothing": preeditNothing, "XIMStatusNothing": statusNothing, "LC_CTYPE": lcCType,
		"XC_num_glyphs": CursorGlyphs, "XC_left_ptr": GlyphLeftPointer,
		"XC_sb_h_double_arrow": GlyphHorizontalArrows, "XC_sb_v_double_arrow": GlyphVerticalArrows,
		"XC_bottom_right_corner": GlyphBottomRightCorner, "XC_bottom_left_corner": GlyphBottomLeftCorner,
		"XC_fleur": GlyphFleur,
	}
}

// testdata/x11-layout.txt is what testdata/x11-layout.c prints against the
// headers of libx11-dev (make x11-layout).
func TestLayoutAgreesWithTheHeaders(t *testing.T) {
	data, err := os.ReadFile("testdata/x11-layout.txt")
	if err != nil {
		t.Fatal(err)
	}
	ours := layout()
	listed := 0
	for line := range strings.Lines(string(data)) {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			t.Fatalf("line %q is not a name and a value", line)
		}
		want, err := strconv.Atoi(fields[1])
		if err != nil {
			t.Fatal(err)
		}
		listed++
		if got, ok := ours[fields[0]]; !ok {
			t.Errorf("%s: the headers say %d, Go says nothing", fields[0], want)
		} else if got != want {
			t.Errorf("%s: Go says %d, the headers %d", fields[0], got, want)
		}
	}
	if listed != len(ours) {
		t.Errorf("Go has %d values, the headers' table %d", len(ours), listed)
	}
}
