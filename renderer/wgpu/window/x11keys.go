package window

import (
	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/x11"
)

// x11KeysOf is the key of each keycode under the keyboard mapping keysyms.
// A keycode keeps the key of x11Keys; one the table has none for gets the key
// of its keysyms, as Ebitengine tells such a key.
func x11KeysOf(keysyms *x11.Keysyms) [256]render.Key {
	keys := x11Keys
	for code, row := range keysyms {
		if keys[code] == render.KeyUnknown {
			keys[code] = keysymKey(row[0], row[1])
		}
	}
	return keys
}

// keysymKey is the key of a keycode by its first two keysyms, those of
// <X11/keysymdef.h>. The second names a key of the numeric keypad by what it
// types with Num Lock on, and wins; else the first counts. A keysym that
// stands for no render.Key, an XF86 one among them, gives KeyUnknown.
func keysymKey(primary, secondary uint64) render.Key {
	if key, ok := keypadKeysyms[secondary]; ok {
		return key
	}
	if key, ok := keypadKeysyms[primary]; ok {
		return key
	}
	switch {
	case primary >= 'a' && primary <= 'z':
		return render.KeyA + render.Key(primary-'a')
	case primary >= '0' && primary <= '9':
		return render.KeyDigit0 + render.Key(primary-'0')
	case primary >= 0xffbe && primary <= 0xffd5: // XK_F1 to XK_F24
		return functionKeys[primary-0xffbe]
	}
	return keysymKeys[primary]
}

var functionKeys = [...]render.Key{
	render.KeyF1, render.KeyF2, render.KeyF3, render.KeyF4, render.KeyF5, render.KeyF6,
	render.KeyF7, render.KeyF8, render.KeyF9, render.KeyF10, render.KeyF11, render.KeyF12,
	render.KeyF13, render.KeyF14, render.KeyF15, render.KeyF16, render.KeyF17, render.KeyF18,
	render.KeyF19, render.KeyF20, render.KeyF21, render.KeyF22, render.KeyF23, render.KeyF24,
}

// keypadKeysyms and keysymKeys are maps because keysyms are sparse and they are
// read only when the keyboard mapping changes.
var keypadKeysyms = map[uint64]render.Key{
	0xffb0: render.KeyNumpad0, 0xffb1: render.KeyNumpad1, 0xffb2: render.KeyNumpad2,
	0xffb3: render.KeyNumpad3, 0xffb4: render.KeyNumpad4, 0xffb5: render.KeyNumpad5,
	0xffb6: render.KeyNumpad6, 0xffb7: render.KeyNumpad7, 0xffb8: render.KeyNumpad8,
	0xffb9: render.KeyNumpad9,
	0xffac: render.KeyNumpadDecimal, 0xffae: render.KeyNumpadDecimal,
	0xffbd: render.KeyNumpadEqual, 0xff8d: render.KeyNumpadEnter,
}

var keysymKeys = map[uint64]render.Key{
	// Printable Latin-1 on the keys of a US keyboard.
	' ': render.KeySpace, '-': render.KeyMinus, '=': render.KeyEqual,
	'[': render.KeyBracketLeft, ']': render.KeyBracketRight, '\\': render.KeyBackslash,
	';': render.KeySemicolon, '\'': render.KeyQuote, '`': render.KeyBackquote,
	',': render.KeyComma, '.': render.KeyPeriod, '/': render.KeySlash, '<': render.KeyIntlBackslash,

	0xff08: render.KeyBackspace, 0xff09: render.KeyTab, 0xff0d: render.KeyEnter,
	0xff13: render.KeyPause, 0xff14: render.KeyScrollLock, 0xff1b: render.KeyEscape,
	0xffff: render.KeyDelete, 0xff63: render.KeyInsert, 0xff50: render.KeyHome,
	0xff57: render.KeyEnd, 0xff55: render.KeyPageUp, 0xff56: render.KeyPageDown,
	0xff51: render.KeyArrowLeft, 0xff52: render.KeyArrowUp, 0xff53: render.KeyArrowRight,
	0xff54: render.KeyArrowDown, 0xff61: render.KeyPrintScreen, 0xff67: render.KeyContextMenu,
	0xff7f: render.KeyNumLock, 0xffe5: render.KeyCapsLock,

	0xffe1: render.KeyShiftLeft, 0xffe2: render.KeyShiftRight,
	0xffe3: render.KeyControlLeft, 0xffe4: render.KeyControlRight,
	0xffe9: render.KeyAltLeft, 0xffea: render.KeyAltRight,
	0xff7e: render.KeyAltRight, 0xfe03: render.KeyAltRight, // Mode_switch, ISO_Level3_Shift
	0xffe7: render.KeyMetaLeft, 0xffe8: render.KeyMetaRight,
	0xffeb: render.KeyMetaLeft, 0xffec: render.KeyMetaRight, // Super

	// The keypad with Num Lock off.
	0xff9e: render.KeyNumpad0, 0xff9c: render.KeyNumpad1, 0xff99: render.KeyNumpad2,
	0xff9b: render.KeyNumpad3, 0xff96: render.KeyNumpad4, 0xff98: render.KeyNumpad6,
	0xff95: render.KeyNumpad7, 0xff97: render.KeyNumpad8, 0xff9a: render.KeyNumpad9,
	0xff9f: render.KeyNumpadDecimal,
	0xffaa: render.KeyNumpadMultiply, 0xffab: render.KeyNumpadAdd,
	0xffad: render.KeyNumpadSubtract, 0xffaf: render.KeyNumpadDivide,
}

// x11Keys is the key of each X keycode of a server that uses the evdev rules,
// as Xorg, XWayland and Xvfb do: an X keycode is the Linux input code plus 8. The
// values are those of <linux/input-event-codes.h>. A keycode is a place on the
// keyboard, whatever the layout puts there.
//
// It is an array indexed by keycode, which has 8 bits, looked up for each key
// event; a map was rejected. Look again at a server whose keycodes are not
// evdev's, which the test against the recorded xkbcomp output would show.
//
// 92, 108 and 203 are all AltGr. 129 and 218 are keys whose XKB names say
// nothing, which Ebitengine tells by their keysyms (KP_Decimal, Print). Other
// keycodes the table has no key for get theirs from the keyboard mapping
// (x11KeysOf).
var x11Keys = [256]render.Key{
	9: render.KeyEscape, 10: render.KeyDigit1, 11: render.KeyDigit2, 12: render.KeyDigit3,
	13: render.KeyDigit4, 14: render.KeyDigit5, 15: render.KeyDigit6, 16: render.KeyDigit7,
	17: render.KeyDigit8, 18: render.KeyDigit9, 19: render.KeyDigit0, 20: render.KeyMinus,
	21: render.KeyEqual, 22: render.KeyBackspace, 23: render.KeyTab, 24: render.KeyQ,
	25: render.KeyW, 26: render.KeyE, 27: render.KeyR, 28: render.KeyT,
	29: render.KeyY, 30: render.KeyU, 31: render.KeyI, 32: render.KeyO,
	33: render.KeyP, 34: render.KeyBracketLeft, 35: render.KeyBracketRight, 36: render.KeyEnter,
	37: render.KeyControlLeft, 38: render.KeyA, 39: render.KeyS, 40: render.KeyD,
	41: render.KeyF, 42: render.KeyG, 43: render.KeyH, 44: render.KeyJ,
	45: render.KeyK, 46: render.KeyL, 47: render.KeySemicolon, 48: render.KeyQuote,
	49: render.KeyBackquote, 50: render.KeyShiftLeft, 51: render.KeyBackslash, 52: render.KeyZ,
	53: render.KeyX, 54: render.KeyC, 55: render.KeyV, 56: render.KeyB,
	57: render.KeyN, 58: render.KeyM, 59: render.KeyComma, 60: render.KeyPeriod,
	61: render.KeySlash, 62: render.KeyShiftRight, 63: render.KeyNumpadMultiply, 64: render.KeyAltLeft,
	65: render.KeySpace, 66: render.KeyCapsLock, 67: render.KeyF1, 68: render.KeyF2,
	69: render.KeyF3, 70: render.KeyF4, 71: render.KeyF5, 72: render.KeyF6,
	73: render.KeyF7, 74: render.KeyF8, 75: render.KeyF9, 76: render.KeyF10,
	77: render.KeyNumLock, 78: render.KeyScrollLock, 79: render.KeyNumpad7, 80: render.KeyNumpad8,
	81: render.KeyNumpad9, 82: render.KeyNumpadSubtract, 83: render.KeyNumpad4, 84: render.KeyNumpad5,
	85: render.KeyNumpad6, 86: render.KeyNumpadAdd, 87: render.KeyNumpad1, 88: render.KeyNumpad2,
	89: render.KeyNumpad3, 90: render.KeyNumpad0, 91: render.KeyNumpadDecimal, 92: render.KeyAltRight,
	94: render.KeyIntlBackslash, 95: render.KeyF11, 96: render.KeyF12, 104: render.KeyNumpadEnter,
	105: render.KeyControlRight, 106: render.KeyNumpadDivide, 107: render.KeyPrintScreen, 108: render.KeyAltRight,
	110: render.KeyHome, 111: render.KeyArrowUp, 112: render.KeyPageUp, 113: render.KeyArrowLeft,
	114: render.KeyArrowRight, 115: render.KeyEnd, 116: render.KeyArrowDown, 117: render.KeyPageDown,
	118: render.KeyInsert, 119: render.KeyDelete, 125: render.KeyNumpadEqual, 127: render.KeyPause,
	129: render.KeyNumpadDecimal, 133: render.KeyMetaLeft, 134: render.KeyMetaRight, 135: render.KeyContextMenu,
	191: render.KeyF13, 192: render.KeyF14, 193: render.KeyF15, 194: render.KeyF16,
	195: render.KeyF17, 196: render.KeyF18, 197: render.KeyF19, 198: render.KeyF20,
	199: render.KeyF21, 200: render.KeyF22, 201: render.KeyF23, 202: render.KeyF24,
	203: render.KeyAltRight, 218: render.KeyPrintScreen,
}
