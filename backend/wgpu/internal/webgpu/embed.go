//go:build (darwin || linux) && (amd64 || arm64)

// A device that another user of the loaded library made: the program the
// renderer is embedded in.

package webgpu

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"time"

	"github.com/ebitengine/purego"
)

// scopeTimeout bounds the wait for what the error scopes caught. The pinned
// release answers at once.
const scopeTimeout = 30 * time.Second

// identifying are the functions that tell wgpu-native from another library of
// WebGPU.
var identifying = []string{"wgpuGetVersion", "wgpuDevicePoll"}

// LoadLoaded is Load for a library the process has already loaded; an empty path
// is the platform's name of it. It loads none: the handles of one copy of
// wgpu-native mean nothing to another. It refuses a library that is not
// wgpu-native, Dawn among them, and a release other than PinnedVersion, whose
// structs may differ from those of this package. A wgpu-native linked into the
// program itself is not supported.
func LoadLoaded(path string) (*Library, error) {
	if path == "" {
		path = defaultLibraryName
	}
	handle, err := purego.Dlopen(path, purego.RTLD_NOW|rtldNoLoad)
	if err != nil {
		return nil, fmt.Errorf("wgpu-native %s is not loaded: the program that made the device loads it first, "+
			"and no second copy is loaded: %w", path, err)
	}
	library, err := identified(handle)
	if err != nil {
		// This gives back what the dlopen above took; the library stays.
		return nil, fmt.Errorf("wgpu-native %s: %w", path, errors.Join(err, purego.Dlclose(handle)))
	}
	return library, nil
}

// identified binds a handle once it has proved to be the pinned wgpu-native.
func identified(handle uintptr) (*Library, error) {
	for _, name := range identifying {
		if _, err := purego.Dlsym(handle, name); err != nil {
			return nil, fmt.Errorf("it has no %s, so it is not wgpu-native; Dawn is not supported: %w", name, err)
		}
	}
	address, err := purego.Dlsym(handle, "wgpuGetVersion")
	if err != nil {
		return nil, err
	}
	var version func() uint32
	purego.RegisterFunc(&version, address)
	// Checked before the rest is bound: another release may lack a function.
	if err := checkVersion(versionString(version())); err != nil {
		return nil, err
	}
	return bind(handle)
}

func checkVersion(got string) error {
	if got != PinnedVersion {
		return fmt.Errorf("it is release %s; only %s is supported", got, PinnedVersion)
	}
	return nil
}

// Adopt makes a device that this Library did not request one it can wait on and
// scope. It has no instance, so only polls of the device drive its callbacks,
// and no log, so DeviceErrors says nothing of it: what it reports on its own,
// its loss too, goes to whoever requested it. ReleaseDevice forgets it and
// releases one reference.
func (library *Library) Adopt(device Device) {
	library.mutex.Lock()
	defer library.mutex.Unlock()
	library.devices[device] = deviceRecord{}
}

// AddRefDevice takes one more reference on a device.
func (library *Library) AddRefDevice(device Device) { library.functions.deviceAddRef(device) }

// AddRefQueue takes one more reference on a queue.
func (library *Library) AddRefQueue(queue Queue) { library.functions.queueAddRef(queue) }

// errorFilters are the kinds of error Scoped catches. The header has a third,
// Internal, which the pinned release does not know: it ends the process
// ("invalid error filter") when a scope of it is pushed. So an internal error
// goes to the handler of the device.
var errorFilters = []uint32{errorFilterValidation, errorFilterOutOfMemory}

// Scoped runs work with an error scope of each of errorFilters pushed on the
// device and returns what they caught. What they catch reaches no handler of the device,
// whose default in wgpu-native ends the process. The wait of a pop may poll the
// device, which runs callbacks that others have pending on it.
func (library *Library) Scoped(ctx context.Context, device Device, work func()) (caught error) {
	record, ok := library.record(device)
	if !ok {
		return fmt.Errorf("error scope: %w", errUnknownDevice)
	}
	// Push, work and pop stay on one thread, so a stack of scopes kept for each
	// thread would hold all of them.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	for _, filter := range errorFilters {
		library.functions.devicePushErrorScope(device, filter)
	}
	// Deferred, so a panic of work leaves no scope pushed.
	defer func() {
		ctx, cancel := context.WithTimeout(ctx, scopeTimeout)
		defer cancel()
		found := make([]error, 0, len(errorFilters))
		for range errorFilters {
			found = append(found, library.popScope(ctx, record.instance, device))
		}
		caught = errors.Join(found...)
	}()
	work()
	return nil
}

// popScope pops the scope pushed last and returns the error it caught.
func (library *Library) popScope(ctx context.Context, instance Instance, device Device) error {
	result, err := library.call(ctx, instance, device, &scopeCalls, library.callbacks.popErrorScope, popErrorScopeSuccess,
		func(callback callbackInfo) {
			library.functions.devicePopErrorScope(device, callback)
		})
	if err != nil {
		return fmt.Errorf("pop error scope: %w", err)
	}
	if result.errorType == errorTypeNone {
		return nil
	}
	return DeviceError{Code: result.errorType, Message: result.message}
}
