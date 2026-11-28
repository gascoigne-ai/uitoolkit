package wgpurender

import (
	"errors"
	"fmt"
	"slices"
	"time"
	"unsafe"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// fakeGPU is the second implementation of the gpu port: it records what it is
// asked and draws nothing.
type fakeGPU struct {
	next    uintptr
	views   map[webgpu.TextureView]string
	names   int
	buffers map[webgpu.Buffer]uint64

	created   []pipelineKey
	submitted []submission
	released  []release
	// submitErr, when set, is what the next submits fail with.
	submitErr error
}

// submission is one encodeWork as it was when it was submitted.
type submission struct {
	encodeWork
	instances []instance
}

func newFakeGPU() *fakeGPU {
	return &fakeGPU{views: map[webgpu.TextureView]string{}, buffers: map[webgpu.Buffer]uint64{}}
}

func (fake *fakeGPU) handle() uintptr {
	fake.next++
	return fake.next
}

func (fake *fakeGPU) newTarget(width, height int, format webgpu.TextureFormat) (webgpu.Texture, webgpu.TextureView, error) {
	texture, view := webgpu.Texture(fake.handle()), webgpu.TextureView(fake.handle())
	fake.views[view] = string(rune('A' + fake.names))
	fake.names++
	return texture, view, nil
}

func (fake *fakeGPU) newBuffer(size uint64, _ bufferKind) (webgpu.Buffer, error) {
	buffer := webgpu.Buffer(fake.handle())
	fake.buffers[buffer] = size
	return buffer, nil
}

func (fake *fakeGPU) pipeline(key pipelineKey) (webgpu.RenderPipeline, error) {
	fake.created = append(fake.created, key)
	return webgpu.RenderPipeline(fake.handle()), nil
}

func (fake *fakeGPU) submit(work encodeWork) error {
	if fake.submitErr != nil {
		return fake.submitErr
	}
	var written []instance
	if len(work.instances) > 0 {
		written = slices.Clone(unsafe.Slice((*instance)(unsafe.Pointer(&work.instances[0])), len(work.instances)/instanceSize))
	}
	work.passes = slices.Clone(work.passes)
	fake.submitted = append(fake.submitted, submission{work, written})
	return nil
}

func (fake *fakeGPU) read(buffer webgpu.Buffer, size uint64, _ time.Duration) ([]byte, error) {
	if size > fake.buffers[buffer] {
		return nil, errors.New("read past the buffer")
	}
	return make([]byte, size), nil
}

func (fake *fakeGPU) release(gone release) { fake.released = append(fake.released, gone) }

func (fake *fakeGPU) close() {}

// passNames describes the passes of one submission by the names of their
// targets, in the order of newTarget ("M" for a view the fake did not make).
func (fake *fakeGPU) passNames(work submission) []string {
	var names []string
	for _, encoded := range work.passes {
		name, ok := fake.views[encoded.view]
		if !ok {
			name = "M"
		}
		load := ""
		if encoded.load == loadClear {
			load = " clear"
		}
		names = append(names, fmt.Sprintf("%s%s %d+%d", name, load, encoded.first, encoded.count))
	}
	return names
}
