package wgpuwindow

// x11Keys is the key of each X keycode of a server that uses the evdev rules,
// as Xorg, XWayland and Xvfb do: an X keycode is the Linux input code plus 8. The
// values are those of <linux/input-event-codes.h>. A keycode is a place on the
// keyboard, whatever the layout puts there.
//
// It is an array indexed by keycode, which has 8 bits, looked up for each key
// event; a map was rejected. It is built from physicalKeys, which holds the rows
// that macOS shares. Look again at a server whose keycodes are not evdev's,
// which the test against the recorded xkbcomp output would show.
//
// 92, 108 and 203 are all AltGr. 129 and 218 are keys whose XKB names say
// nothing, which Ebitengine tells by their keysyms (KP_Decimal, Print). A
// keycode with no row is no key, whatever keysym the keyboard mapping of the
// server gives it: the table does not change with the server or its
// xkeyboard-config.
var x11Keys = x11KeysFrom(physicalKeys)
