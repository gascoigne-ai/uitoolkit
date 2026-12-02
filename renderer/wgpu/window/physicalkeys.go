package wgpuwindow

import "github.com/gascoigne-ai/uitoolkit/render"

// evdevCode is a Linux input code of <linux/input-event-codes.h>. The X keycode
// of a key is its evdev code plus 8 on a server that uses the evdev rules, as
// Xorg, XWayland and Xvfb do.
type evdevCode uint8

// macCode is a virtual key code of macOS, a kVK_ constant of Events.h.
type macCode uint8

const (
	// noEvdev stands for a key Linux has no code for; 0 is KEY_RESERVED, never a key.
	noEvdev evdevCode = 0
	// noMac stands for a key macOS has no code for; 0 is kVK_ANSI_A, so it cannot
	// mean absent.
	noMac macCode = 0xff
)

// physicalKey is one row of physicalKeys: a key and the code of it on each
// platform. A key may have several rows when one platform reaches it by more
// than one code.
type physicalKey struct {
	key   render.Key
	evdev evdevCode
	mac   macCode
}

// physicalKeys is the one static table of which code is which key, on every
// platform, whatever the keyboard layout or the keyboard mapping of the server
// puts there. x11Keys and cocoaKeys are built from it, so a key is the same on
// both and tests check the table in one place.
//
// It is read once, at start, to fill two arrays indexed by code. A slice of
// rows was chosen over one map per platform because a key has several codes
// (AltGr, Print and the keypad's decimal point have two or three on Linux) and
// a map by key would have to hold a list. Look again when a third platform
// adds a column with its own number of codes per key.
//
// A code that no row names is no key (KeyUnknown), on purpose: it is not read
// from the keyboard mapping. Notes on rows:
//   - AltRight on Linux is the right Alt, and AltGr under its two other names
//     (ISO_Level3_Shift, Mode_switch).
//   - PrintScreen is also evdev 210; macOS has no such key, its F13 stands for it.
//   - KeyIntlBackslash is kVK_ISO_Section as Ebitengine reads it; on ISO Macs
//     0x0A and 0x32 are physically swapped, which is not corrected here.
//   - Insert is kVK_Help and NumLock is the keypad's Clear.
var physicalKeys = []physicalKey{
	{render.KeyA, 30, 0x00},
	{render.KeyB, 48, 0x0B},
	{render.KeyC, 46, 0x08},
	{render.KeyD, 32, 0x02},
	{render.KeyE, 18, 0x0E},
	{render.KeyF, 33, 0x03},
	{render.KeyG, 34, 0x05},
	{render.KeyH, 35, 0x04},
	{render.KeyI, 23, 0x22},
	{render.KeyJ, 36, 0x26},
	{render.KeyK, 37, 0x28},
	{render.KeyL, 38, 0x25},
	{render.KeyM, 50, 0x2E},
	{render.KeyN, 49, 0x2D},
	{render.KeyO, 24, 0x1F},
	{render.KeyP, 25, 0x23},
	{render.KeyQ, 16, 0x0C},
	{render.KeyR, 19, 0x0F},
	{render.KeyS, 31, 0x01},
	{render.KeyT, 20, 0x11},
	{render.KeyU, 22, 0x20},
	{render.KeyV, 47, 0x09},
	{render.KeyW, 17, 0x0D},
	{render.KeyX, 45, 0x07},
	{render.KeyY, 21, 0x10},
	{render.KeyZ, 44, 0x06},
	{render.KeyAltLeft, 56, 0x3A},
	{render.KeyAltRight, 100, 0x3D},
	{render.KeyAltRight, 84, noMac},
	{render.KeyAltRight, 195, noMac},
	{render.KeyArrowDown, 108, 0x7D},
	{render.KeyArrowLeft, 105, 0x7B},
	{render.KeyArrowRight, 106, 0x7C},
	{render.KeyArrowUp, 103, 0x7E},
	{render.KeyBackquote, 41, 0x32},
	{render.KeyBackslash, 43, 0x2A},
	{render.KeyBackspace, 14, 0x33},
	{render.KeyBracketLeft, 26, 0x21},
	{render.KeyBracketRight, 27, 0x1E},
	{render.KeyCapsLock, 58, 0x39},
	{render.KeyComma, 51, 0x2B},
	{render.KeyContextMenu, 127, 0x6E},
	{render.KeyControlLeft, 29, 0x3B},
	{render.KeyControlRight, 97, 0x3E},
	{render.KeyDelete, 111, 0x75},
	{render.KeyDigit0, 11, 0x1D},
	{render.KeyDigit1, 2, 0x12},
	{render.KeyDigit2, 3, 0x13},
	{render.KeyDigit3, 4, 0x14},
	{render.KeyDigit4, 5, 0x15},
	{render.KeyDigit5, 6, 0x17},
	{render.KeyDigit6, 7, 0x16},
	{render.KeyDigit7, 8, 0x1A},
	{render.KeyDigit8, 9, 0x1C},
	{render.KeyDigit9, 10, 0x19},
	{render.KeyEnd, 107, 0x77},
	{render.KeyEnter, 28, 0x24},
	{render.KeyEqual, 13, 0x18},
	{render.KeyEscape, 1, 0x35},
	{render.KeyF1, 59, 0x7A},
	{render.KeyF2, 60, 0x78},
	{render.KeyF3, 61, 0x63},
	{render.KeyF4, 62, 0x76},
	{render.KeyF5, 63, 0x60},
	{render.KeyF6, 64, 0x61},
	{render.KeyF7, 65, 0x62},
	{render.KeyF8, 66, 0x64},
	{render.KeyF9, 67, 0x65},
	{render.KeyF10, 68, 0x6D},
	{render.KeyF11, 87, 0x67},
	{render.KeyF12, 88, 0x6F},
	{render.KeyF13, 183, noMac},
	{render.KeyF14, 184, 0x6B},
	{render.KeyF15, 185, 0x71},
	{render.KeyF16, 186, 0x6A},
	{render.KeyF17, 187, 0x40},
	{render.KeyF18, 188, 0x4F},
	{render.KeyF19, 189, 0x50},
	{render.KeyF20, 190, 0x5A},
	{render.KeyF21, 191, noMac},
	{render.KeyF22, 192, noMac},
	{render.KeyF23, 193, noMac},
	{render.KeyF24, 194, noMac},
	{render.KeyHome, 102, 0x73},
	{render.KeyInsert, 110, 0x72},
	{render.KeyIntlBackslash, 86, 0x0A},
	{render.KeyMetaLeft, 125, 0x37},
	{render.KeyMetaRight, 126, 0x36},
	{render.KeyMinus, 12, 0x1B},
	{render.KeyNumLock, 69, 0x47},
	{render.KeyNumpad0, 82, 0x52},
	{render.KeyNumpad1, 79, 0x53},
	{render.KeyNumpad2, 80, 0x54},
	{render.KeyNumpad3, 81, 0x55},
	{render.KeyNumpad4, 75, 0x56},
	{render.KeyNumpad5, 76, 0x57},
	{render.KeyNumpad6, 77, 0x58},
	{render.KeyNumpad7, 71, 0x59},
	{render.KeyNumpad8, 72, 0x5B},
	{render.KeyNumpad9, 73, 0x5C},
	{render.KeyNumpadAdd, 78, 0x45},
	{render.KeyNumpadDecimal, 83, 0x41},
	{render.KeyNumpadDecimal, 121, noMac},
	{render.KeyNumpadDivide, 98, 0x4B},
	{render.KeyNumpadEnter, 96, 0x4C},
	{render.KeyNumpadEqual, 117, 0x51},
	{render.KeyNumpadMultiply, 55, 0x43},
	{render.KeyNumpadSubtract, 74, 0x4E},
	{render.KeyPageDown, 109, 0x79},
	{render.KeyPageUp, 104, 0x74},
	{render.KeyPause, 119, noMac},
	{render.KeyPeriod, 52, 0x2F},
	{render.KeyPrintScreen, 99, 0x69},
	{render.KeyPrintScreen, 210, noMac},
	{render.KeyQuote, 40, 0x27},
	{render.KeyScrollLock, 70, noMac},
	{render.KeySemicolon, 39, 0x29},
	{render.KeyShiftLeft, 42, 0x38},
	{render.KeyShiftRight, 54, 0x3C},
	{render.KeySlash, 53, 0x2C},
	{render.KeySpace, 57, 0x31},
	{render.KeyTab, 15, 0x30},
}

// x11KeysFrom is the key of each X keycode of the rows: the evdev code plus 8.
func x11KeysFrom(rows []physicalKey) (keys [256]render.Key) {
	for _, row := range rows {
		if row.evdev != noEvdev {
			keys[int(row.evdev)+8] = row.key
		}
	}
	return keys
}

// cocoaKeysFrom is the key of each virtual key code of the rows.
func cocoaKeysFrom(rows []physicalKey) (keys [128]render.Key) {
	for _, row := range rows {
		if row.mac != noMac {
			keys[row.mac] = row.key
		}
	}
	return keys
}
