package x11

// The keysyms that stand for characters (<X11/keysymdef.h>).
const (
	// unicodeKeysym plus a code point is the keysym of that code point.
	unicodeKeysym = 0x01000000
	maxCodePoint  = 0x10ffff
)

// keypadRunes are the characters of the keys of the numeric keypad, KP_0 to
// KP_9 apart, by their keysyms: KP_Space, KP_Multiply, KP_Add, KP_Separator,
// KP_Subtract, KP_Decimal, KP_Divide and KP_Equal.
var keypadRunes = map[uint64]rune{
	0xff80: ' ', 0xffaa: '*', 0xffab: '+', 0xffac: ',', 0xffad: '-', 0xffae: '.', 0xffaf: '/', 0xffbd: '=',
}

// keysymRune is the character a keysym types, for a window with no input
// method: Latin-1, the Unicode keysyms and the numeric keypad. The older
// keysyms of other scripts, such as the Greek and Cyrillic ones, type nothing.
func keysymRune(keysym uint64) (rune, bool) {
	switch {
	case keysym >= 0x20 && keysym <= 0x7e, keysym >= 0xa0 && keysym <= 0xff:
		return rune(keysym), true
	case keysym > unicodeKeysym && keysym <= unicodeKeysym+maxCodePoint:
		return rune(keysym - unicodeKeysym), true
	case keysym >= 0xffb0 && keysym <= 0xffb9:
		return rune('0' + keysym - 0xffb0), true
	}
	typed, ok := keypadRunes[keysym]
	return typed, ok
}
