package wgpurender

import (
	"image"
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
	bind    webgpu.BindGroup
}

// encodedRun draws count instances with one pipeline and, for a picture, the
// bind group of the texture it samples.
type encodedRun struct {
	pipeline webgpu.RenderPipeline
	// bind is zero for a pipeline that samples nothing.
	bind  webgpu.BindGroup
	count uint32
}

// encodedPass is a render pass, which draws its runs on view with the instances
// of the submission from first on, one run after another; or, with copy set, a
// copy between two textures and nothing else.
type encodedPass struct {
	view  webgpu.TextureView
	load  loadOp
	first uint32
	runs  []encodedRun
	copy  *textureCopy
}

// textureCopy copies a whole texture into another of its size and format.
type textureCopy struct {
	from, to      webgpu.Texture
	width, height int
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
	// newTarget makes a texture, transparent, that is drawn on, sampled and
	// copied from, and its view.
	newTarget(width, height int, format webgpu.TextureFormat) (webgpu.Texture, webgpu.TextureView, error)
	// newTexture makes a texture that is sampled, and written or copied into,
	// and its view.
	newTexture(width, height int, format webgpu.TextureFormat) (webgpu.Texture, webgpu.TextureView, error)
	// writeTexture queues a write of the texels of region, which lies inside
	// the texture. Data starts at the first texel of region and its rows lie
	// bytesPerRow apart. It happens before the commands of the next submit, and
	// data is the caller's again when it returns.
	writeTexture(texture webgpu.Texture, data []byte, bytesPerRow int, region image.Rectangle)
	// bindGroup makes what a pipeline of programPicture samples a view with.
	bindGroup(view webgpu.TextureView) (webgpu.BindGroup, error)
	newBuffer(size uint64, kind bufferKind) (webgpu.Buffer, error)
	pipeline(key pipelineKey) (webgpu.RenderPipeline, error)
	// submit writes the instances, encodes the passes and copies in order and
	// then the readback copy, and submits them, unless the device has reported an error: then it
	// submits nothing and returns the errors.
	submit(work encodeWork) error
	// read returns the first size bytes of a readback buffer.
	read(buffer webgpu.Buffer, size uint64, timeout time.Duration) ([]byte, error)
	release(gone release)
	// close releases the pipelines and what they were made of.
	close()
}
