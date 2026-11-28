package webgpu

import (
	"fmt"
	"slices"
	"sync"
)

// deviceEvents collects what the long-lived callbacks of devices report. They
// fire any number of times, so a registry, which forgets a call when it fires,
// does not fit.
//
// Access: a callback appends by the ID it got as userdata1, DeviceErrors reads
// and clears one device, ReleaseDevice removes it. So it is a map from an ID
// that never repeats to a bounded slice, under a mutex: a validation error in a
// loop can not grow it without bound, and a callback of a released device finds
// nothing. Revisit if errors have to be tied to the call that caused them,
// which error scopes do.
type deviceEvents struct {
	mutex   sync.Mutex
	last    uint64
	devices map[uint64]*deviceLog
}

type deviceLog struct {
	errors  []error
	more    int
	onError func(DeviceError)
}

// open starts the log of a device that is being requested.
func (events *deviceEvents) open(onError func(DeviceError)) uint64 {
	events.mutex.Lock()
	defer events.mutex.Unlock()
	if events.devices == nil {
		events.devices = map[uint64]*deviceLog{}
	}
	events.last++
	events.devices[events.last] = &deviceLog{onError: onError}
	return events.last
}

// record keeps err for the device and returns its handler, which the caller
// runs without the lock, or nil.
func (events *deviceEvents) record(id uint64, err error) func(DeviceError) {
	events.mutex.Lock()
	defer events.mutex.Unlock()
	log := events.devices[id]
	if log == nil {
		return nil
	}
	if len(log.errors) < maxDeviceErrors {
		log.errors = append(log.errors, err)
	} else {
		log.more++
	}
	return log.onError
}

// drain returns the errors of the device and forgets them.
func (events *deviceEvents) drain(id uint64) []error {
	events.mutex.Lock()
	defer events.mutex.Unlock()
	log := events.devices[id]
	if log == nil {
		return nil
	}
	errors := slices.Clip(log.errors)
	if log.more > 0 {
		errors = append(errors, fmt.Errorf("wgpu device reported %d more errors", log.more))
	}
	log.errors, log.more = nil, 0
	return errors
}

func (events *deviceEvents) close(id uint64) {
	events.mutex.Lock()
	defer events.mutex.Unlock()
	delete(events.devices, id)
}
