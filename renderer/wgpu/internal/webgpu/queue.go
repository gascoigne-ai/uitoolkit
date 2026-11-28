//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"context"
	"errors"
	"fmt"
	"math"
	"unsafe"
)

var errUnknownDevice = errors.New("the device is not one this library holds")

// MapRead maps size bytes of buffer from offset, copies them into Go memory and
// unmaps the buffer. The buffer is one of device's.
func (library *Library) MapRead(ctx context.Context, device Device, buffer Buffer, offset, size uint64) ([]byte, error) {
	record, ok := library.record(device)
	if !ok {
		return nil, fmt.Errorf("map buffer: %w", errUnknownDevice)
	}
	if size > math.MaxInt {
		return nil, fmt.Errorf("map buffer: size %d is too large", size)
	}
	_, err := library.call(ctx, record.instance, device, &mapCalls, library.callbacks.bufferMap, mapAsyncSuccess,
		func(callback callbackInfo) {
			library.functions.bufferMapAsync(buffer, mapModeRead, uintptr(offset), uintptr(size), callback)
		})
	if err != nil {
		var refused statusError
		if !errors.As(err, &refused) {
			// The wait ended first: this cancels the mapping, pending or done.
			// A refused one left nothing to unmap, and asking is an error.
			library.functions.bufferUnmap(buffer)
		}
		return nil, fmt.Errorf("map buffer: %w", err)
	}
	defer library.functions.bufferUnmap(buffer)
	mapped := library.functions.bufferGetConstMappedRange(buffer, uintptr(offset), uintptr(size))
	if mapped == nil {
		return nil, errors.New("map buffer: wgpu-native returned no mapped range")
	}
	// The range belongs to C and ends with the unmap.
	data := make([]byte, int(size))
	copy(data, unsafe.Slice((*byte)(mapped), int(size)))
	return data, nil
}

// WaitSubmittedWork waits until the queue of device has done all that was
// submitted to it.
func (library *Library) WaitSubmittedWork(ctx context.Context, device Device, queue Queue) error {
	record, ok := library.record(device)
	if !ok {
		return fmt.Errorf("wait for submitted work: %w", errUnknownDevice)
	}
	_, err := library.call(ctx, record.instance, device, &workCalls, library.callbacks.workDone, queueWorkDoneSuccess,
		func(callback callbackInfo) {
			library.functions.queueOnSubmittedWorkDone(queue, callback)
		})
	if err != nil {
		return fmt.Errorf("wait for submitted work: %w", err)
	}
	return nil
}
