//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"errors"
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
)

// Library is a loaded wgpu-native: the dlopen handle, the table of its
// functions and what it knows of the devices it waits on. Handles are valid only
// in the copy of wgpu-native that made them.
type Library struct {
	handle    uintptr
	functions functions
	callbacks trampolineAddresses

	// devices is looked up by handle in every wait on a device, which needs
	// the instance to drive, and in DeviceErrors; one insert and one delete in
	// the life of a device. So it is a map under a mutex that is never held
	// across a call into C. A slice was rejected as it would be searched;
	// revisit if more than a device needs a record per object.
	mutex   sync.Mutex
	devices map[Device]deviceRecord
}

type deviceRecord struct {
	instance Instance
	events   uint64
}

// Load opens the shared library at path; an empty path is the platform's name of
// the library, found on its search path. The library is never unloaded.
func Load(path string) (*Library, error) {
	if path == "" {
		path = defaultLibraryName
	}
	handle, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return nil, fmt.Errorf("load wgpu-native %s: %w", path, err)
	}
	library, err := bind(handle)
	if err != nil {
		// Nothing of the library was called, so it can go again.
		return nil, fmt.Errorf("load wgpu-native %s: %w", path, errors.Join(err, purego.Dlclose(handle)))
	}
	return library, nil
}

// bind is the Library of a dlopen handle.
func bind(handle uintptr) (*Library, error) {
	library := &Library{handle: handle, devices: map[Device]deviceRecord{}}
	for _, row := range library.functions.symbols() {
		// RegisterLibFunc panics on a missing symbol, so each is looked up here.
		address, err := purego.Dlsym(handle, row.name)
		if err != nil {
			return nil, fmt.Errorf("symbol %s: %w", row.name, err)
		}
		purego.RegisterFunc(row.target, address)
	}
	library.callbacks = callbackTrampolines()
	return library, nil
}

// Version is the release the library says it is, such as "v29.0.1.1".
func (library *Library) Version() string {
	return versionString(library.functions.getVersion())
}
