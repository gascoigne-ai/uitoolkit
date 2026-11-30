package x11

import "encoding/binary"

// decode is the event the bytes of an XEvent hold, and the window it is about:
// its Key has no Text. ok is false for an event the window does nothing with.
// A decoder reads only inside the 192 bytes of an XEvent, whatever they hold.
func decode(raw []byte) (happened Event, window uint64, ok bool) {
	if len(raw) < sizeofEvent {
		return nil, 0, false
	}
	word := func(offset int) uint32 { return binary.LittleEndian.Uint32(raw[offset:]) }
	long := func(offset int) uint64 { return binary.LittleEndian.Uint64(raw[offset:]) }
	switch kind := word(offsetType); kind {
	case keyPress, keyRelease:
		happened = Key{
			Down: kind == keyPress, Keycode: word(offsetKeycode), State: word(offsetState),
			// The server's time has 32 bits in a long.
			Time: word(offsetTime),
		}
	case buttonPress, buttonRelease:
		happened = Button{Down: kind == buttonPress, Button: word(offsetButton)}
	case focusIn, focusOut:
		happened = Focus{In: kind == focusIn, Mode: int32(word(offsetFocusMode))}
	case configureNotify:
		happened = Configure{Width: int32(word(offsetWidth)), Height: int32(word(offsetHeight))}
	case mapNotify, unmapNotify:
		happened = Map{Mapped: kind == mapNotify}
	case mappingNotify:
		if word(offsetMappingRequest) != mappingKeyboard {
			return nil, 0, false
		}
		happened = keyboardRemapped{}
	case destroyNotify:
		happened = Destroy{}
	case clientMessage:
		if word(offsetMessageFormat) != 32 {
			return nil, 0, false
		}
		happened = ClientMessage{Type: long(offsetMessageType), Data: long(offsetMessageData)}
	default:
		return nil, 0, false
	}
	return happened, long(offsetWindow), true
}
