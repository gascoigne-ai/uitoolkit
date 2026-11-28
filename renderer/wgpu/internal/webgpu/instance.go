//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"context"
	"errors"
	"fmt"
)

// CreateInstance makes an instance that may use the given backends.
func (library *Library) CreateInstance(backends InstanceBackend) (Instance, error) {
	var frame callFrame
	defer frame.release()
	extras := &instanceExtras{Chain: chainedStruct{SType: sTypeInstanceExtras}, Backends: backends}
	frame.pin(extras)
	descriptor := &instanceDescriptor{NextInChain: &extras.Chain}
	frame.pin(descriptor)

	instance := library.functions.createInstance(descriptor)

	if instance == 0 {
		return 0, errors.New("create instance: wgpu-native returned none")
	}
	return instance, nil
}

// RequestAdapter asks the instance for an adapter and describes it.
func (library *Library) RequestAdapter(ctx context.Context, instance Instance, options AdapterOptions) (Adapter, AdapterInfo, error) {
	var frame callFrame
	defer frame.release()
	request := &requestAdapterOptions{FeatureLevel: featureLevelCore, BackendType: options.Backend}
	if options.ForceFallback {
		request.ForceFallbackAdapter = 1
	}
	frame.pin(request)

	result, err := library.call(ctx, instance, 0, &adapterCalls, library.callbacks.requestAdapter, requestAdapterSuccess,
		func(callback callbackInfo) {
			library.functions.instanceRequestAdapter(instance, request, callback)
		})

	if err != nil {
		return 0, AdapterInfo{}, fmt.Errorf("request adapter: %w", err)
	}
	adapter := Adapter(result.object)
	info, err := library.adapterInfo(adapter)
	if err != nil {
		library.ReleaseAdapter(adapter)
		return 0, AdapterInfo{}, fmt.Errorf("request adapter: %w", err)
	}
	return adapter, info, nil
}

func (library *Library) adapterInfo(adapter Adapter) (AdapterInfo, error) {
	var frame callFrame
	defer frame.release()
	raw := &adapterInfo{}
	frame.pin(raw)
	if status := library.functions.adapterGetInfo(adapter, raw); status != statusSuccess {
		return AdapterInfo{}, fmt.Errorf("adapter info: status %d", status)
	}
	// The strings belong to wgpu-native until FreeMembers.
	info := AdapterInfo{
		Vendor:       copyString(raw.Vendor),
		Architecture: copyString(raw.Architecture),
		Device:       copyString(raw.Device),
		Description:  copyString(raw.Description),
		Backend:      raw.BackendType,
		Type:         raw.AdapterType,
		VendorID:     raw.VendorID,
		DeviceID:     raw.DeviceID,
	}
	library.functions.adapterInfoFreeMembers(*raw)
	return info, nil
}

// RequestDevice asks the adapter for a device with the default limits and
// returns it with its queue. instance is the one the adapter came from.
func (library *Library) RequestDevice(ctx context.Context, instance Instance, adapter Adapter, options DeviceOptions) (Device, Queue, error) {
	var frame callFrame
	defer frame.release()
	log := events.open(options.OnError)
	descriptor := &deviceDescriptor{
		Label:        frame.stringView(options.Label),
		DefaultQueue: queueDescriptor{Label: frame.stringView(options.Label)},
		DeviceLostCallbackInfo: callbackInfo{
			Mode: callbackModeAllowProcessEvents, Callback: library.callbacks.deviceLost, Userdata1: uintptr(log),
		},
		UncapturedErrorCallbackInfo: uncapturedErrorCallbackInfo{
			Callback: library.callbacks.deviceError, Userdata1: uintptr(log),
		},
	}
	frame.pin(descriptor)

	result, err := library.call(ctx, instance, 0, &deviceCalls, library.callbacks.requestDevice, requestDeviceSuccess,
		func(callback callbackInfo) {
			library.functions.adapterRequestDevice(adapter, descriptor, callback)
		})

	if err != nil {
		events.close(log)
		return 0, 0, fmt.Errorf("request device: %w", err)
	}
	device := Device(result.object)
	library.mutex.Lock()
	library.devices[device] = deviceRecord{instance: instance, events: log}
	library.mutex.Unlock()
	return device, library.functions.deviceGetQueue(device), nil
}

func (library *Library) record(device Device) (deviceRecord, bool) {
	library.mutex.Lock()
	defer library.mutex.Unlock()
	record, ok := library.devices[device]
	return record, ok
}

// DeviceErrors returns the errors the device has reported since the last call,
// oldest first. Past maxDeviceErrors they are only counted, in one last error.
func (library *Library) DeviceErrors(device Device) []error {
	record, ok := library.record(device)
	if !ok {
		return nil
	}
	return events.drain(record.events)
}

// ReleaseInstance releases an instance.
func (library *Library) ReleaseInstance(instance Instance) {
	library.functions.instanceRelease(instance)
}

// ReleaseAdapter releases an adapter.
func (library *Library) ReleaseAdapter(adapter Adapter) { library.functions.adapterRelease(adapter) }

// ReleaseDevice releases a device and forgets its errors.
func (library *Library) ReleaseDevice(device Device) {
	record, _ := library.record(device)
	library.mutex.Lock()
	delete(library.devices, device)
	library.mutex.Unlock()
	// The release may call back, so no lock is held across it.
	library.functions.deviceRelease(device)
	events.close(record.events)
}

// ReleaseQueue releases a queue.
func (library *Library) ReleaseQueue(queue Queue) { library.functions.queueRelease(queue) }
