package wgpurender

import (
	"errors"
	"fmt"
	"image"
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
	// textures names those of newTarget and newTexture.
	textures map[webgpu.Texture]string
	// made is what newTexture made, by its view.
	made   map[webgpu.TextureView]release
	binds  map[webgpu.BindGroup]webgpu.TextureView
	writes []textureWrite
	closed int
	// disowned counts the calls of disown.
	disowned int

	// encoded is what went into encoders of the host.
	encoded []hostEncode
	// encodeErr, when set, is what the next encodeInto calls fail with.
	encodeErr error
	// tried is what was tried out, and trialErr, when set, what that fails with.
	tried    []trial
	trialErr error
	// trialsSubmitted is what went to submitTrial, and trialSubmitErr, when
	// set, what that fails with.
	trialsSubmitted []trialSubmit
	trialSubmitErr  error
	// targetErr, when set, is what newTarget fails with.
	targetErr error
	// onRelease, when set, runs at every release.
	onRelease func()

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
	return &fakeGPU{
		views: map[webgpu.TextureView]string{}, buffers: map[webgpu.Buffer]uint64{},
		textures: map[webgpu.Texture]string{}, made: map[webgpu.TextureView]release{},
		binds: map[webgpu.BindGroup]webgpu.TextureView{},
	}
}

func (fake *fakeGPU) handle() uintptr {
	fake.next++
	return fake.next
}

func (fake *fakeGPU) newTarget(width, height int, format webgpu.TextureFormat) (webgpu.Texture, webgpu.TextureView, error) {
	if fake.targetErr != nil {
		return 0, 0, fake.targetErr
	}
	texture, view := webgpu.Texture(fake.handle()), webgpu.TextureView(fake.handle())
	fake.views[view] = string(rune('A' + fake.names))
	fake.textures[texture] = fake.views[view]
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
	fake.submitted = append(fake.submitted, asSubmitted(work))
	return nil
}

// hostEncode is one call of encodeInto.
type hostEncode struct {
	encoder webgpu.CommandEncoder
	submission
}

func (fake *fakeGPU) encodeInto(encoder webgpu.CommandEncoder, work encodeWork) error {
	if fake.encodeErr != nil {
		return fake.encodeErr
	}
	fake.encoded = append(fake.encoded, hostEncode{encoder, asSubmitted(work)})
	return nil
}

// trial is one call of tryOut and the commands it returned, none when it failed;
// before counts the encodes into encoders of the host that came before it.
type trial struct {
	view     webgpu.TextureView
	pipeline webgpu.RenderPipeline
	commands webgpu.CommandBuffer
	before   int
}

// trialSubmit is one call of submitTrial; before is as in trial.
type trialSubmit struct {
	commands webgpu.CommandBuffer
	before   int
}

func (fake *fakeGPU) tryOut(view webgpu.TextureView, pipeline webgpu.RenderPipeline) (webgpu.CommandBuffer, error) {
	made := trial{view: view, pipeline: pipeline, before: len(fake.encoded)}
	if fake.trialErr == nil {
		made.commands = webgpu.CommandBuffer(fake.handle())
	}
	fake.tried = append(fake.tried, made)
	return made.commands, fake.trialErr
}

func (fake *fakeGPU) submitTrial(commands webgpu.CommandBuffer) error {
	if fake.trialSubmitErr != nil {
		return fake.trialSubmitErr
	}
	fake.trialsSubmitted = append(fake.trialsSubmitted, trialSubmit{commands, len(fake.encoded)})
	return nil
}

// asSubmitted is work as it is now.
func asSubmitted(work encodeWork) submission {
	var written []instance
	if len(work.instances) > 0 {
		written = slices.Clone(unsafe.Slice((*instance)(unsafe.Pointer(&work.instances[0])), len(work.instances)/instanceSize))
	}
	work.passes = slices.Clone(work.passes)
	return submission{work, written}
}

func (fake *fakeGPU) disown() { fake.disowned++ }

func (fake *fakeGPU) read(buffer webgpu.Buffer, size uint64, _ time.Duration) ([]byte, error) {
	if size > fake.buffers[buffer] {
		return nil, errors.New("read past the buffer")
	}
	return make([]byte, size), nil
}

func (fake *fakeGPU) release(gone release) {
	if fake.onRelease != nil {
		fake.onRelease()
	}
	fake.released = append(fake.released, gone)
}

func (fake *fakeGPU) close() { fake.closed++ }

// passNames describes the passes of one submission by the names of their
// targets, in the order of newTarget ("M" for a view the fake did not make).
func (fake *fakeGPU) passNames(work submission) []string {
	var names []string
	for _, encoded := range work.passes {
		if copied := encoded.copy; copied != nil {
			names = append(names, fmt.Sprintf("copy %s>%s", fake.textures[copied.from], fake.textures[copied.to]))
			continue
		}
		name, ok := fake.views[encoded.view]
		if !ok {
			name = "M"
		}
		count := uint32(0)
		for _, run := range encoded.runs {
			count += run.count
		}
		load := ""
		if encoded.load == loadClear {
			load = " clear"
		}
		names = append(names, fmt.Sprintf("%s%s %d+%d", name, load, encoded.first, count))
	}
	return names
}

func (fake *fakeGPU) newTexture(width, height int, format webgpu.TextureFormat) (webgpu.Texture, webgpu.TextureView, error) {
	texture, view := webgpu.Texture(fake.handle()), webgpu.TextureView(fake.handle())
	name := fmt.Sprintf("t%d", len(fake.made))
	fake.textures[texture], fake.views[view] = name, name
	fake.made[view] = release{texture: texture, view: view}
	return texture, view, nil
}

func (fake *fakeGPU) writeTexture(texture webgpu.Texture, data []byte, bytesPerRow int, region image.Rectangle) {
	fake.writes = append(fake.writes, textureWrite{texture, slices.Clone(data), bytesPerRow, region})
}

func (fake *fakeGPU) bindGroup(view webgpu.TextureView) (webgpu.BindGroup, error) {
	bind := webgpu.BindGroup(fake.handle())
	fake.binds[bind] = view
	return bind, nil
}

// textureWrite is one call of writeTexture.
type textureWrite struct {
	texture     webgpu.Texture
	data        []byte
	bytesPerRow int
	region      image.Rectangle
}
