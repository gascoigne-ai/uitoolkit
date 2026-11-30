package window

import "github.com/gascoigne-ai/uitoolkit/render"

// cocoaKeys is the key of each virtual key code of macOS, the kVK_ constants of
// HIToolbox's Events.h (testdata/virtual-keycodes.txt), as Ebitengine reads
// them. Some are not what the header calls the key: F13, where a PC keyboard has
// PrintScreen, is PrintScreen; Help is Insert; the Clear of the keypad is
// NumLock. No code is F13, F21 to F24, Pause or ScrollLock. The codes are of
// places on the keyboard, whatever its layout types there.
var cocoaKeys = [128]render.Key{
	0x00: render.KeyA, 0x01: render.KeyS, 0x02: render.KeyD, 0x03: render.KeyF,
	0x04: render.KeyH, 0x05: render.KeyG, 0x06: render.KeyZ, 0x07: render.KeyX,
	0x08: render.KeyC, 0x09: render.KeyV, 0x0A: render.KeyIntlBackslash, 0x0B: render.KeyB,
	0x0C: render.KeyQ, 0x0D: render.KeyW, 0x0E: render.KeyE, 0x0F: render.KeyR,
	0x10: render.KeyY, 0x11: render.KeyT, 0x12: render.KeyDigit1, 0x13: render.KeyDigit2,
	0x14: render.KeyDigit3, 0x15: render.KeyDigit4, 0x16: render.KeyDigit6, 0x17: render.KeyDigit5,
	0x18: render.KeyEqual, 0x19: render.KeyDigit9, 0x1A: render.KeyDigit7, 0x1B: render.KeyMinus,
	0x1C: render.KeyDigit8, 0x1D: render.KeyDigit0, 0x1E: render.KeyBracketRight, 0x1F: render.KeyO,
	0x20: render.KeyU, 0x21: render.KeyBracketLeft, 0x22: render.KeyI, 0x23: render.KeyP,
	0x24: render.KeyEnter, 0x25: render.KeyL, 0x26: render.KeyJ, 0x27: render.KeyQuote,
	0x28: render.KeyK, 0x29: render.KeySemicolon, 0x2A: render.KeyBackslash, 0x2B: render.KeyComma,
	0x2C: render.KeySlash, 0x2D: render.KeyN, 0x2E: render.KeyM, 0x2F: render.KeyPeriod,
	0x30: render.KeyTab, 0x31: render.KeySpace, 0x32: render.KeyBackquote, 0x33: render.KeyBackspace,
	0x35: render.KeyEscape, 0x36: render.KeyMetaRight, 0x37: render.KeyMetaLeft, 0x38: render.KeyShiftLeft,
	0x39: render.KeyCapsLock, 0x3A: render.KeyAltLeft, 0x3B: render.KeyControlLeft, 0x3C: render.KeyShiftRight,
	0x3D: render.KeyAltRight, 0x3E: render.KeyControlRight, 0x40: render.KeyF17, 0x41: render.KeyNumpadDecimal,
	0x43: render.KeyNumpadMultiply, 0x45: render.KeyNumpadAdd, 0x47: render.KeyNumLock,
	0x4B: render.KeyNumpadDivide, 0x4C: render.KeyNumpadEnter, 0x4E: render.KeyNumpadSubtract,
	0x4F: render.KeyF18, 0x50: render.KeyF19, 0x51: render.KeyNumpadEqual, 0x52: render.KeyNumpad0,
	0x53: render.KeyNumpad1, 0x54: render.KeyNumpad2, 0x55: render.KeyNumpad3, 0x56: render.KeyNumpad4,
	0x57: render.KeyNumpad5, 0x58: render.KeyNumpad6, 0x59: render.KeyNumpad7, 0x5A: render.KeyF20,
	0x5B: render.KeyNumpad8, 0x5C: render.KeyNumpad9, 0x60: render.KeyF5, 0x61: render.KeyF6,
	0x62: render.KeyF7, 0x63: render.KeyF3, 0x64: render.KeyF8, 0x65: render.KeyF9,
	0x67: render.KeyF11, 0x69: render.KeyPrintScreen, 0x6A: render.KeyF16, 0x6B: render.KeyF14,
	0x6D: render.KeyF10, 0x6E: render.KeyContextMenu, 0x6F: render.KeyF12, 0x71: render.KeyF15,
	0x72: render.KeyInsert, 0x73: render.KeyHome, 0x74: render.KeyPageUp, 0x75: render.KeyDelete,
	0x76: render.KeyF4, 0x77: render.KeyEnd, 0x78: render.KeyF2, 0x79: render.KeyPageDown,
	0x7A: render.KeyF1, 0x7B: render.KeyArrowLeft, 0x7C: render.KeyArrowRight, 0x7D: render.KeyArrowDown,
	0x7E: render.KeyArrowUp,
}
