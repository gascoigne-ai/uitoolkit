//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"errors"
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
)

// Library is a loaded wgpu-native: the dlopen handle, the table of its
// functions and the handles it gave out, which are valid only with it.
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
	library := &Library{handle: handle, devices: map[Device]deviceRecord{}}
	for _, row := range library.functions.symbols() {
		// RegisterLibFunc panics on a missing symbol, so each is looked up here.
		address, err := purego.Dlsym(handle, row.name)
		if err != nil {
			// Nothing of the library was called, so it can go again.
			return nil, fmt.Errorf("load wgpu-native %s: symbol %s: %w", path, row.name,
				errors.Join(err, purego.Dlclose(handle)))
		}
		purego.RegisterFunc(row.target, address)
	}
	library.callbacks = callbackTrampolines()
	return library, nil
}

// Version is the release the library says it is, such as "v29.0.1.1".
func (library *Library) Version() string {
	packed := library.functions.getVersion()
	return fmt.Sprintf("v%d.%d.%d.%d", packed>>24, packed>>16&0xff, packed>>8&0xff, packed&0xff)
}
