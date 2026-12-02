//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
)

type callbackKind string

const (
	kindRequestAdapter callbackKind = "request adapter"
	kindRequestDevice  callbackKind = "request device"
	kindDeviceError    callbackKind = "uncaptured error"
	kindDeviceLost     callbackKind = "device lost"
	kindBufferMap      callbackKind = "buffer map"
	kindWorkDone       callbackKind = "work done"
	kindPopErrorScope  callbackKind = "pop error scope"
)

// callResult is what the callback of an asynchronous call brought, copied into
// Go memory. panicked is set instead when the callback panicked.
type callResult struct {
	status  uint32
	object  uintptr
	message string
	// errorType is the WGPUErrorType a popped error scope caught.
	errorType uint32
	panicked  error
}

// The state below belongs to the process and not to a Library. A trampoline is a
// C function purego makes from a Go function; it has 2000 slots and never frees
// one, so each kind of callback gets one trampoline once per process, whatever
// the number of calls or libraries, and what it reaches has to be global too.
// userdata1 carries the call or device ID that says whom a callback is for;
// userdata2 is always zero.
var (
	trampolinesOnce sync.Once
	trampolines     trampolineAddresses

	adapterCalls registry[callResult]
	deviceCalls  registry[callResult]
	mapCalls     registry[callResult]
	workCalls    registry[callResult]
	scopeCalls   registry[callResult]
	events       deviceEvents

	// observeCallbacks runs at the start of every callback. Only tests set it,
	// while no call is in flight.
	observeCallbacks func(callbackKind)
)

type trampolineAddresses struct {
	requestAdapter uintptr
	requestDevice  uintptr
	deviceError    uintptr
	deviceLost     uintptr
	bufferMap      uintptr
	workDone       uintptr
	popErrorScope  uintptr
}

// callbackTrampolines returns the C functions, making them the first time.
//
// A WGPUStringView is passed to a callback by value. purego reads such a struct
// parameter on amd64 and arm64.
func callbackTrampolines() trampolineAddresses {
	trampolinesOnce.Do(func() {
		trampolines = trampolineAddresses{
			requestAdapter: purego.NewCallback(func(status uint32, adapter uintptr, message stringView, userdata1, userdata2 uintptr) {
				complete(&adapterCalls, kindRequestAdapter, userdata1, func() callResult {
					return callResult{status: status, object: adapter, message: copyString(message)}
				})
			}),
			requestDevice: purego.NewCallback(func(status uint32, device uintptr, message stringView, userdata1, userdata2 uintptr) {
				complete(&deviceCalls, kindRequestDevice, userdata1, func() callResult {
					return callResult{status: status, object: device, message: copyString(message)}
				})
			}),
			deviceError: purego.NewCallback(func(device uintptr, errorType uint32, message stringView, userdata1, userdata2 uintptr) {
				report(kindDeviceError, userdata1, func() DeviceError {
					return DeviceError{Code: errorType, Message: copyString(message)}
				})
			}),
			deviceLost: purego.NewCallback(func(device uintptr, reason uint32, message stringView, userdata1, userdata2 uintptr) {
				report(kindDeviceLost, userdata1, func() DeviceError {
					return DeviceError{Lost: true, Code: reason, Message: copyString(message)}
				})
			}),
			bufferMap: purego.NewCallback(func(status uint32, message stringView, userdata1, userdata2 uintptr) {
				complete(&mapCalls, kindBufferMap, userdata1, func() callResult {
					return callResult{status: status, message: copyString(message)}
				})
			}),
			workDone: purego.NewCallback(func(status uint32, message stringView, userdata1, userdata2 uintptr) {
				complete(&workCalls, kindWorkDone, userdata1, func() callResult {
					return callResult{status: status, message: copyString(message)}
				})
			}),
			popErrorScope: purego.NewCallback(func(status, errorType uint32, message stringView, userdata1, userdata2 uintptr) {
				complete(&scopeCalls, kindPopErrorScope, userdata1, func() callResult {
					return callResult{status: status, errorType: errorType, message: copyString(message)}
				})
			}),
		}
	})
	return trampolines
}

// complete ends the pending call id with what read returns. A panic must not
// unwind into C, so it becomes the result.
func complete(calls *registry[callResult], kind callbackKind, id uintptr, read func() callResult) {
	var result callResult
	func() {
		defer func() {
			if cause := recover(); cause != nil {
				result = callResult{panicked: fmt.Errorf("panic in the %s callback: %v", kind, cause)}
			}
		}()
		observe(kind)
		result = read()
	}()
	calls.fire(uint64(id), result)
}

// report records what a device said and tells its handler. A panic becomes one
// more error of the device.
func report(kind callbackKind, id uintptr, read func() DeviceError) {
	defer func() {
		if cause := recover(); cause != nil {
			events.record(uint64(id), fmt.Errorf("panic in the %s callback: %v", kind, cause))
		}
	}()
	observe(kind)
	failure := read()
	if handler := events.record(uint64(id), failure); handler != nil {
		handler(failure)
	}
}

func observe(kind callbackKind) {
	if observeCallbacks != nil {
		observeCallbacks(kind)
	}
}
