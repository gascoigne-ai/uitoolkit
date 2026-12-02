//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"context"
	"fmt"
	"time"
)

const (
	minPollPause = 20 * time.Microsecond
	maxPollPause = 2 * time.Millisecond
)

// statusError is a call whose callback said it failed.
type statusError struct {
	status  uint32
	message string
}

func (err statusError) Error() string {
	return fmt.Sprintf("wgpu status %d: %s", err.status, err.message)
}

// await drives wgpu-native until a callback delivers a result or ctx ends. The
// callbacks use the mode AllowProcessEvents, so they fire only inside calls
// made here or inside the call that started the work, never on a thread of their
// own. A device, where there is one, is polled without waiting: a poll that
// waits could not be ended by ctx. A result that is already there is returned
// without a poll.
func (library *Library) await(ctx context.Context, instance Instance, device Device, results <-chan callResult) (callResult, error) {
	select {
	case result := <-results:
		return result, nil
	default:
	}
	for pause := minPollPause; ; pause = min(2*pause, maxPollPause) {
		// An adopted device has no instance.
		if instance != 0 {
			library.functions.instanceProcessEvents(instance)
		}
		if device != 0 {
			library.functions.devicePoll(device, 0, nil)
		}
		select {
		case result := <-results:
			return result, nil
		case <-ctx.Done():
			return callResult{}, fmt.Errorf("wait for wgpu-native: %w", ctx.Err())
		case <-time.After(pause):
		}
	}
}

// call starts one asynchronous operation and waits for its callback. start gets
// the callback info to pass by value. What the caller pinned stays pinned until
// the wait ends. A call whose context ends is forgotten: its callback, if it
// comes, is dropped, and an object it brings is never released.
func (library *Library) call(
	ctx context.Context, instance Instance, device Device,
	calls *registry[callResult], trampoline uintptr, success uint32,
	start func(callbackInfo),
) (callResult, error) {
	id, results := calls.add()
	start(callbackInfo{Mode: callbackModeAllowProcessEvents, Callback: trampoline, Userdata1: uintptr(id)})
	result, err := library.await(ctx, instance, device, results)
	if err != nil {
		calls.abandon(id)
		return callResult{}, err
	}
	if result.panicked != nil {
		return callResult{}, result.panicked
	}
	if result.status != success {
		return callResult{}, statusError{status: result.status, message: result.message}
	}
	return result, nil
}
