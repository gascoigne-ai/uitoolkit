//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"slices"
	"testing"
)

// WriteBuffer hands C a Go slice, which holds only if the data is copied before
// the call returns.
func TestWriteBufferCopiesDuringTheCall(t *testing.T) {
	gpu := openTestDevice(t, DeviceOptions{})
	library := gpu.library
	buffer, err := library.CreateBuffer(gpu.device, BufferOptions{Size: 8, Usage: BufferUsageMapRead | BufferUsageCopyDst})
	if err != nil {
		t.Fatal(err)
	}
	defer library.ReleaseBuffer(buffer)
	data := []byte{1, 2, 3, 4, 5, 6, 7, 8}

	library.WriteBuffer(gpu.queue, buffer, 0, data)
	clear(data)
	// The write happens with the next submit.
	encoder, err := library.CreateCommandEncoder(gpu.device)
	if err != nil {
		t.Fatal(err)
	}
	defer library.ReleaseCommandEncoder(encoder)
	commands, err := library.Finish(encoder)
	if err != nil {
		t.Fatal(err)
	}
	defer library.ReleaseCommandBuffer(commands)
	gpu.expectNoErrors(t)
	if t.Failed() {
		t.FailNow()
	}
	library.Submit(gpu.queue, commands)
	got, err := library.MapRead(testContext(t), gpu.device, buffer, 0, 8)

	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{1, 2, 3, 4, 5, 6, 7, 8}; !slices.Equal(got, want) {
		t.Errorf("the buffer holds %v, want %v", got, want)
	}
	gpu.expectNoErrors(t)
}
