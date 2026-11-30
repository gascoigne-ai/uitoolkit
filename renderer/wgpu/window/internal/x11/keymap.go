package x11

// Keysyms are the first two keysyms of each keycode in the server's core
// keyboard mapping (XGetKeyboardMapping), 0 being NoSymbol. It is an array
// indexed by keycode, which has 8 bits; a map was rejected. Look again at a use
// of the other columns, which are the further groups and levels.
type Keysyms [256][2]uint64

// keysymsOf reads the rows XGetKeyboardMapping gave, perKeycode keysyms for
// each keycode from first on. What the server says is checked: ok is false for
// rows that do not fit the keycodes.
func keysymsOf(first, perKeycode int, rows []uint64) (Keysyms, bool) {
	var keysyms Keysyms
	if first < 8 || first >= len(keysyms) || perKeycode < 1 || len(rows)%perKeycode != 0 ||
		len(rows)/perKeycode > len(keysyms)-first {
		return Keysyms{}, false
	}
	for i := range len(rows) / perKeycode {
		row := rows[i*perKeycode : (i+1)*perKeycode]
		copy(keysyms[first+i][:], row)
	}
	return keysyms, true
}
