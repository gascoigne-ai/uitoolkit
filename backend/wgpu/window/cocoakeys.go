package wgpuwindow

// cocoaKeys is the key of each virtual key code of macOS, the kVK_ constants of
// HIToolbox's Events.h (testdata/virtual-keycodes.txt), as Ebitengine reads
// them. Some are not what the header calls the key: F13, where a PC keyboard has
// PrintScreen, is PrintScreen; Help is Insert; the Clear of the keypad is
// NumLock. No code is F13, F21 to F24, Pause or ScrollLock. The codes are of
// places on the keyboard, whatever its layout types there. It is built from
// physicalKeys, which holds the rows.
var cocoaKeys = cocoaKeysFrom(physicalKeys)
