//go:build (darwin || linux) && (amd64 || arm64)

// The program's own binding of wgpu-native: what it takes to make a device, draw
// a triangle into a texture and read it back. The renderer has its own, which no
// program can import; the two meet in the handles of one loaded library. The
// structs mirror the headers of the pinned release.

package main

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

// The constants of webgpu.h that the program passes or checks.
const (
	formatRGBA8Unorm      uint32 = 22
	usageCopySrc          uint64 = 1 << 0
	usageRenderAttachment uint64 = 1 << 4
	usageMapRead          uint64 = 1 << 0
	usageBufferCopyDst    uint64 = 1 << 3
	callbackProcessEvents uint32 = 2
	featureLevelCore      uint32 = 2
	statusSuccess         uint32 = 1
	loadOpClear           uint32 = 2
	storeOpStore          uint32 = 1
	depthSliceUndefined   uint32 = 1<<32 - 1
	dimension2D           uint32 = 2
	aspectAll             uint32 = 1
	sTypeShaderSourceWGSL uint32 = 2
	triangleList          uint32 = 4
	frontFaceCCW          uint32 = 1
	cullModeNone          uint32 = 1
	writeMaskAll          uint64 = 15
	mapModeRead           uint64 = 1
)

type stringView struct {
	Data   unsafe.Pointer
	Length uintptr
}

type chainedStruct struct {
	Next  *chainedStruct
	SType uint32
	_     [4]byte
}

type requestAdapterOptions struct {
	NextInChain          *chainedStruct
	FeatureLevel         uint32
	PowerPreference      uint32
	ForceFallbackAdapter uint32
	BackendType          uint32
	CompatibleSurface    uintptr
}

type callbackInfo struct {
	NextInChain *chainedStruct
	Mode        uint32
	_           [4]byte
	Callback    uintptr
	Userdata1   uintptr
	Userdata2   uintptr
}

type extent3D struct{ Width, Height, DepthOrArrayLayers uint32 }

type textureDescriptor struct {
	NextInChain     *chainedStruct
	Label           stringView
	Usage           uint64
	Dimension       uint32
	Size            extent3D
	Format          uint32
	MipLevelCount   uint32
	SampleCount     uint32
	_               [4]byte
	ViewFormatCount uintptr
	ViewFormats     *uint32
}

type bufferDescriptor struct {
	NextInChain      *chainedStruct
	Label            stringView
	Usage            uint64
	Size             uint64
	MappedAtCreation uint32
	_                [4]byte
}

type color64 struct{ R, G, B, A float64 }

type renderPassColorAttachment struct {
	NextInChain   *chainedStruct
	View          uintptr
	DepthSlice    uint32
	_             [4]byte
	ResolveTarget uintptr
	LoadOp        uint32
	StoreOp       uint32
	ClearValue    color64
}

type renderPassDescriptor struct {
	NextInChain            *chainedStruct
	Label                  stringView
	ColorAttachmentCount   uintptr
	ColorAttachments       *renderPassColorAttachment
	DepthStencilAttachment unsafe.Pointer
	OcclusionQuerySet      uintptr
	TimestampWrites        unsafe.Pointer
}

type shaderModuleDescriptor struct {
	NextInChain *chainedStruct
	Label       stringView
}

type shaderSourceWGSL struct {
	Chain chainedStruct
	Code  stringView
}

type vertexState struct {
	NextInChain   *chainedStruct
	Module        uintptr
	EntryPoint    stringView
	ConstantCount uintptr
	Constants     unsafe.Pointer
	BufferCount   uintptr
	Buffers       unsafe.Pointer
}

type primitiveState struct {
	NextInChain      *chainedStruct
	Topology         uint32
	StripIndexFormat uint32
	FrontFace        uint32
	CullMode         uint32
	UnclippedDepth   uint32
	_                [4]byte
}

type multisampleState struct {
	NextInChain            *chainedStruct
	Count                  uint32
	Mask                   uint32
	AlphaToCoverageEnabled uint32
	_                      [4]byte
}

type colorTargetState struct {
	NextInChain *chainedStruct
	Format      uint32
	_           [4]byte
	Blend       unsafe.Pointer
	WriteMask   uint64
}

type fragmentState struct {
	NextInChain   *chainedStruct
	Module        uintptr
	EntryPoint    stringView
	ConstantCount uintptr
	Constants     unsafe.Pointer
	TargetCount   uintptr
	Targets       *colorTargetState
}

type renderPipelineDescriptor struct {
	NextInChain  *chainedStruct
	Label        stringView
	Layout       uintptr
	Vertex       vertexState
	Primitive    primitiveState
	DepthStencil unsafe.Pointer
	Multisample  multisampleState
	Fragment     *fragmentState
}

type texelCopyBufferLayout struct {
	Offset       uint64
	BytesPerRow  uint32
	RowsPerImage uint32
}

type texelCopyBufferInfo struct {
	Layout texelCopyBufferLayout
	Buffer uintptr
}

type origin3D struct{ X, Y, Z uint32 }

type texelCopyTextureInfo struct {
	Texture  uintptr
	MipLevel uint32
	Origin   origin3D
	Aspect   uint32
	_        [4]byte
}

// wgpu is the loaded library: the functions the program calls. Its handles are
// addresses of the objects of wgpu-native, zero meaning none.
type wgpu struct {
	createInstance         func(descriptor unsafe.Pointer) uintptr
	instanceProcessEvents  func(uintptr)
	instanceRequestAdapter func(uintptr, *requestAdapterOptions, callbackInfo) uint64
	instanceRelease        func(uintptr)
	adapterRequestDevice   func(adapter uintptr, descriptor unsafe.Pointer, callback callbackInfo) uint64
	adapterRelease         func(uintptr)
	deviceGetQueue         func(uintptr) uintptr
	devicePoll             func(device uintptr, wait uint32, submission *uint64) uint32
	deviceRelease          func(uintptr)
	queueRelease           func(uintptr)

	deviceCreateTexture        func(uintptr, *textureDescriptor) uintptr
	textureCreateView          func(texture uintptr, descriptor unsafe.Pointer) uintptr
	textureRelease             func(uintptr)
	textureViewRelease         func(uintptr)
	deviceCreateBuffer         func(uintptr, *bufferDescriptor) uintptr
	bufferRelease              func(uintptr)
	deviceCreateShaderModule   func(uintptr, *shaderModuleDescriptor) uintptr
	shaderModuleRelease        func(uintptr)
	deviceCreateRenderPipeline func(uintptr, *renderPipelineDescriptor) uintptr
	renderPipelineRelease      func(uintptr)

	deviceCreateCommandEncoder        func(device uintptr, descriptor unsafe.Pointer) uintptr
	commandEncoderBeginRenderPass     func(uintptr, *renderPassDescriptor) uintptr
	renderPassEncoderSetPipeline      func(pass, pipeline uintptr)
	renderPassEncoderDraw             func(pass uintptr, vertexCount, instanceCount, firstVertex, firstInstance uint32)
	renderPassEncoderEnd              func(uintptr)
	renderPassEncoderRelease          func(uintptr)
	commandEncoderCopyTextureToBuffer func(uintptr, *texelCopyTextureInfo, *texelCopyBufferInfo, *extent3D)
	commandEncoderFinish              func(encoder uintptr, descriptor unsafe.Pointer) uintptr
	commandEncoderRelease             func(uintptr)
	commandBufferRelease              func(uintptr)
	queueSubmit                       func(queue uintptr, count uintptr, commands *uintptr)
	bufferMapAsync                    func(buffer uintptr, mode uint64, offset, size uintptr, callback callbackInfo) uint64
	bufferGetConstMappedRange         func(buffer uintptr, offset, size uintptr) unsafe.Pointer
	bufferUnmap                       func(uintptr)
}

func (library *wgpu) symbols() map[string]any {
	return map[string]any{
		"wgpuCreateInstance":                    &library.createInstance,
		"wgpuInstanceProcessEvents":             &library.instanceProcessEvents,
		"wgpuInstanceRequestAdapter":            &library.instanceRequestAdapter,
		"wgpuInstanceRelease":                   &library.instanceRelease,
		"wgpuAdapterRequestDevice":              &library.adapterRequestDevice,
		"wgpuAdapterRelease":                    &library.adapterRelease,
		"wgpuDeviceGetQueue":                    &library.deviceGetQueue,
		"wgpuDevicePoll":                        &library.devicePoll,
		"wgpuDeviceRelease":                     &library.deviceRelease,
		"wgpuQueueRelease":                      &library.queueRelease,
		"wgpuDeviceCreateTexture":               &library.deviceCreateTexture,
		"wgpuTextureCreateView":                 &library.textureCreateView,
		"wgpuTextureRelease":                    &library.textureRelease,
		"wgpuTextureViewRelease":                &library.textureViewRelease,
		"wgpuDeviceCreateBuffer":                &library.deviceCreateBuffer,
		"wgpuBufferRelease":                     &library.bufferRelease,
		"wgpuDeviceCreateShaderModule":          &library.deviceCreateShaderModule,
		"wgpuShaderModuleRelease":               &library.shaderModuleRelease,
		"wgpuDeviceCreateRenderPipeline":        &library.deviceCreateRenderPipeline,
		"wgpuRenderPipelineRelease":             &library.renderPipelineRelease,
		"wgpuDeviceCreateCommandEncoder":        &library.deviceCreateCommandEncoder,
		"wgpuCommandEncoderBeginRenderPass":     &library.commandEncoderBeginRenderPass,
		"wgpuRenderPassEncoderSetPipeline":      &library.renderPassEncoderSetPipeline,
		"wgpuRenderPassEncoderDraw":             &library.renderPassEncoderDraw,
		"wgpuRenderPassEncoderEnd":              &library.renderPassEncoderEnd,
		"wgpuRenderPassEncoderRelease":          &library.renderPassEncoderRelease,
		"wgpuCommandEncoderCopyTextureToBuffer": &library.commandEncoderCopyTextureToBuffer,
		"wgpuCommandEncoderFinish":              &library.commandEncoderFinish,
		"wgpuCommandEncoderRelease":             &library.commandEncoderRelease,
		"wgpuCommandBufferRelease":              &library.commandBufferRelease,
		"wgpuQueueSubmit":                       &library.queueSubmit,
		"wgpuBufferMapAsync":                    &library.bufferMapAsync,
		"wgpuBufferGetConstMappedRange":         &library.bufferGetConstMappedRange,
		"wgpuBufferUnmap":                       &library.bufferUnmap,
	}
}

// libraryName is the file of wgpu-native that path names; an empty path is the
// platform's name of it.
func libraryName(path string) string {
	if path != "" {
		return path
	}
	if runtime.GOOS == "darwin" {
		return "libwgpu_native.dylib"
	}
	return "libwgpu_native.so"
}

// loadWGPU loads wgpu-native and never unloads it.
func loadWGPU(path string) (*wgpu, error) {
	name := libraryName(path)
	handle, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return nil, fmt.Errorf("load wgpu-native %s: %w", name, err)
	}
	library := &wgpu{}
	for symbol, function := range library.symbols() {
		// RegisterLibFunc panics on a missing symbol, so each is looked up here.
		address, err := purego.Dlsym(handle, symbol)
		if err != nil {
			return nil, fmt.Errorf("load wgpu-native %s: %w", name, err)
		}
		purego.RegisterFunc(function, address)
	}
	return library, nil
}

// reply is what a callback brought.
type reply struct {
	status uint32
	object uintptr
}

// The program waits for one thing at a time, so one place holds what a callback
// brought. purego never frees a callback, so each is made once.
var (
	replies   = make(chan reply, 1)
	callbacks struct {
		once              sync.Once
		request, finished uintptr
	}
)

func makeCallbacks() {
	callbacks.once.Do(func() {
		// An adapter and a device are asked for alike.
		callbacks.request = purego.NewCallback(func(status uint32, object uintptr, _ stringView, _, _ uintptr) {
			replies <- reply{status: status, object: object}
		})
		callbacks.finished = purego.NewCallback(func(status uint32, _ stringView, _, _ uintptr) {
			replies <- reply{status: status}
		})
	})
}

const waitTimeout = 2 * time.Minute

// await starts an asynchronous call and calls drive until its callback has run.
func await(callback uintptr, start func(callbackInfo), drive func()) (uintptr, error) {
	start(callbackInfo{Mode: callbackProcessEvents, Callback: callback})
	for deadline := time.Now().Add(waitTimeout); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		drive()
		select {
		case got := <-replies:
			if got.status != statusSuccess {
				return 0, fmt.Errorf("wgpu status %d", got.status)
			}
			return got.object, nil
		default:
		}
	}
	return 0, errors.New("wgpu-native did not answer")
}
