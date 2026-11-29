package window

import "github.com/gascoigne-ai/uitoolkit/render"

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
// nothing, which Ebitengine tells by their keysyms (KP_Decimal, Print).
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
