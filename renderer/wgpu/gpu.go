package wgpurender

import (
	"time"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// bufferKind is what a buffer is for.
type bufferKind uint8

const (
	// bufferInstances is a vertex buffer that WriteBuffer fills.
	bufferInstances bufferKind = iota
	// bufferReadback receives a copy of a texture and is mapped to be read.
	bufferReadback
)

// loadOp is what a pass starts from.
type loadOp uint8

const (
	loadKeep loadOp = iota
	// loadClear starts from transparent.
	loadClear
)

// release names GPU objects to let go; zero fields name none.
type release struct {
	texture webgpu.Texture
	view    webgpu.TextureView
	buffer  webgpu.Buffer
}

// encodedPass draws the instances first to first+count of a submission.
type encodedPass struct {
	view webgpu.TextureView
	load loadOp
	// pipeline is zero when count is.
	pipeline     webgpu.RenderPipeline
	first, count uint32
}

// readbackCopy copies a whole texture into a buffer.
type readbackCopy struct {
	texture                    webgpu.Texture
	buffer                     webgpu.Buffer
	width, height, bytesPerRow int
}

// encodeWork is everything of one submit.
type encodeWork struct {
	// instances is written into buffer at offset, which is where the first
	// instance of the passes lies; the buffer is zero when there is none.
	buffer    webgpu.Buffer
	offset    uint64
	instances []byte
	passes    []encodedPass
	// copy, when set, runs after the passes.
	copy *readbackCopy
}

// gpu is the port to the GPU: wgpu-native behind it in the renderer, a fake
// that records in the tests of the frame.
type gpu interface {
	// newTarget makes a texture, transparent, that is drawn on and copied
	// from, and its view.
	newTarget(width, height int, format webgpu.TextureFormat) (webgpu.Texture, webgpu.TextureView, error)
	newBuffer(size uint64, kind bufferKind) (webgpu.Buffer, error)
	pipeline(key pipelineKey) (webgpu.RenderPipeline, error)
	// submit writes the instances, encodes the passes in order and then the
	// copy, and submits them, unless the device has reported an error: then it
	// submits nothing and returns the errors.
	submit(work encodeWork) error
	// read returns the first size bytes of a readback buffer.
	read(buffer webgpu.Buffer, size uint64, timeout time.Duration) ([]byte, error)
	release(gone release)
	// close releases the pipelines and what they were made of.
	close()
}
