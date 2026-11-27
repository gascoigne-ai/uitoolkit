//go:build windows

package core

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	cfUnicodeText = 13  // CF_UNICODETEXT
	gmemMoveable  = 0x2 // GMEM_MOVEABLE
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	openClipboard              = user32.NewProc("OpenClipboard")
	closeClipboard             = user32.NewProc("CloseClipboard")
	emptyClipboard             = user32.NewProc("EmptyClipboard")
	isClipboardFormatAvailable = user32.NewProc("IsClipboardFormatAvailable")
	getClipboardData           = user32.NewProc("GetClipboardData")
	setClipboardData           = user32.NewProc("SetClipboardData")

	globalAlloc  = kernel32.NewProc("GlobalAlloc")
	globalFree   = kernel32.NewProc("GlobalFree")
	globalSize   = kernel32.NewProc("GlobalSize")
	globalLock   = kernel32.NewProc("GlobalLock")
	globalUnlock = kernel32.NewProc("GlobalUnlock")
	moveMemory   = kernel32.NewProc("RtlMoveMemory")
)

func systemWin32() win32API { return sysWin32{} }

// sysWin32 calls Windows through package syscall, so no dependency is added.
//
// A locked global block is a uintptr that never becomes a Go pointer (go vet
// refuses that conversion): RtlMoveMemory copies between it and a Go slice,
// whose address is converted inside the Call, which keeps the slice in place
// for the call. Reading takes one buffer per call, bounded by maxUnits.
// Reading the block in place through unsafe.Slice was rejected for that vet
// rule. Revisit if the paste limit grows past a few MiB.
type sysWin32 struct{}

// call runs a procedure that returns zero on failure. The error of
// LazyProc.Call is never nil, so only the result tells.
func call(proc *syscall.LazyProc, args ...uintptr) (uintptr, error) {
	result, _, err := proc.Call(args...)
	if result == 0 {
		return 0, fmt.Errorf("%s: %w", proc.Name, err)
	}
	return result, nil
}

// open names no owner window: the toolkit has no window handle.
func (sysWin32) open() error {
	_, err := call(openClipboard, 0)
	return err
}

// close ignores a failure: nothing can be done about it.
func (sysWin32) close() { _, _, _ = closeClipboard.Call() }

func (sysWin32) empty() error {
	_, err := call(emptyClipboard)
	return err
}

func (sysWin32) text(maxUnits int) ([]uint16, error) {
	if available, _, _ := isClipboardFormatAvailable.Call(cfUnicodeText); available == 0 {
		return nil, nil
	}
	block, err := call(getClipboardData, cfUnicodeText) // the clipboard keeps the block
	if err != nil {
		return nil, err
	}
	size, err := call(globalSize, block)
	if err != nil {
		return nil, err
	}
	address, err := call(globalLock, block)
	if err != nil {
		return nil, err
	}
	defer func() { _, _, _ = globalUnlock.Call(block) }()
	// The size bounds the copy: the owner of the block may have left out the NUL.
	units := make([]uint16, min(size/2, uintptr(maxUnits)))
	if len(units) > 0 {
		_, _, _ = moveMemory.Call(uintptr(unsafe.Pointer(&units[0])), address, uintptr(2*len(units)))
	}
	return units, nil
}

// setText copies units into a global block. The system owns the block once
// SetClipboardData takes it; until then a failure frees it.
func (sysWin32) setText(units []uint16) (err error) {
	block, err := call(globalAlloc, gmemMoveable, uintptr(2*len(units)))
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_, _, _ = globalFree.Call(block)
		}
	}()
	address, err := call(globalLock, block)
	if err != nil {
		return err
	}
	_, _, _ = moveMemory.Call(address, uintptr(unsafe.Pointer(&units[0])), uintptr(2*len(units)))
	_, _, _ = globalUnlock.Call(block)
	_, err = call(setClipboardData, cfUnicodeText, block)
	return err
}
