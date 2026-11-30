package x11

// What the code takes from the headers of Xlib: offsets and sizes in bytes, and
// constants. They hold for LP64 little endian, as on amd64 and arm64.
const (
	sizeofEvent               = 192
	sizeofSizeHints           = 80
	sizeofSetWindowAttributes = 112
	sizeofLong                = 8
	// XIMCallback is imCallback in Go.
	sizeofIMCallback   = 16
	offsetIMCallbackFn = 8

	// The fields of an XEvent. Every event starts as XAnyEvent does.
	offsetType   = 0
	offsetWindow = 32
	// XKeyEvent, whose layout XButtonEvent shares up to its last number.
	offsetTime    = 56
	offsetState   = 80
	offsetKeycode = 84
	offsetButton  = 84
	// XFocusChangeEvent, XConfigureEvent and XClientMessageEvent.
	offsetFocusMode     = 40
	offsetWidth         = 56
	offsetHeight        = 60
	offsetMessageType   = 40
	offsetMessageFormat = 48
	offsetMessageData   = 56
	// XMappingEvent.
	offsetMappingRequest = 40

	offsetHintFlags      = 0
	offsetHintMinWidth   = 24
	offsetHintMinHeight  = 28
	offsetHintMaxWidth   = 32
	offsetHintMaxHeight  = 36
	offsetAttributesMask = 72

	keyPress        = 2
	keyRelease      = 3
	buttonPress     = 4
	buttonRelease   = 5
	focusIn         = 9
	focusOut        = 10
	destroyNotify   = 17
	unmapNotify     = 18
	mapNotify       = 19
	configureNotify = 22
	clientMessage   = 33
	mappingNotify   = 34

	mappingKeyboard = 1

	// For XkbSelectEvents.
	xkbUseCoreKbd            = 0x100
	xkbNewKeyboardNotifyMask = 1 << 0
	xkbMapNotifyMask         = 1 << 1

	notifyNormal = 0

	keyPressMask        = 1 << 0
	keyReleaseMask      = 1 << 1
	buttonPressMask     = 1 << 2
	buttonReleaseMask   = 1 << 3
	exposureMask        = 1 << 15
	structureNotifyMask = 1 << 17
	focusChangeMask     = 1 << 21

	cwEventMask        = 1 << 11
	inputOutput        = 1
	pMinSize           = 1 << 4
	pMaxSize           = 1 << 5
	propModeReplace    = 0
	atomCardinal       = 6
	atomString         = 31
	atomWMClass        = 67
	queuedAfterReading = 1
	bufferOverflow     = -1
	lookupChars        = 2
	lookupBoth         = 4
	preeditNothing     = 0x0008
	statusNothing      = 0x0400
	lcCType            = 0

	// CursorGlyphs is how many glyphs the cursor font has, numbered from 0.
	CursorGlyphs = 154
	// The glyphs of the cursor font the window shows.
	GlyphLeftPointer       = 68
	GlyphHorizontalArrows  = 108
	GlyphVerticalArrows    = 116
	GlyphBottomRightCorner = 14
	GlyphBottomLeftCorner  = 12
	GlyphFleur             = 52
)
