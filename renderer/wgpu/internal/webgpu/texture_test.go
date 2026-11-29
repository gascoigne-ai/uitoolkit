//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"bytes"
	"image"
	"slices"
	"testing"
)

// loadShader paints each pixel of its target with the texel at its place.
const loadShader = `
@group(0) @binding(0) var source: texture_2d<f32>;

@vertex
fn vertex_main(@builtin(vertex_index) index: u32, @location(0) corner: vec4f) -> @builtin(position) vec4f {
    let corners = array<vec2f, 3>(vec2f(-1.0, -1.0), vec2f(3.0, -1.0), vec2f(-1.0, 3.0));
    return vec4f(corners[index], corner.z, 1.0);
}

@fragment
fn fragment_main(@builtin(position) at: vec4f) -> @location(0) vec4f {
    return textureLoad(source, vec2i(at.xy), 0);
}
`

const (
	textureWidth  = 5
	textureHeight = 3
)

var wholeTexture = image.Rect(0, 0, textureWidth, textureHeight)

// texelBytes is a texture of distinct bytes, channels bytes a texel.
func texelBytes(channels int) []byte {
	data := make([]byte, textureWidth*textureHeight*channels)
	for i := range data {
		data[i] = byte(i*7 + 3)
	}
	return data
}

// readTexture copies a texture of RGBA8 into a buffer and returns it without
// the padding of the rows, after the commands encoded by record.
func (gpu testGPU) readTexture(t *testing.T, texture Texture, record func(encoder CommandEncoder)) []byte {
	t.Helper()
	const padded = 256
	buffer, err := gpu.library.CreateBuffer(gpu.device, BufferOptions{Size: padded * textureHeight, Usage: BufferUsageMapRead | BufferUsageCopyDst})
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.library.ReleaseBuffer(buffer)
	encoder, err := gpu.library.CreateCommandEncoder(gpu.device)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.library.ReleaseCommandEncoder(encoder)
	record(encoder)
	gpu.library.CopyTextureToBuffer(encoder, texture, buffer, CopyRegion{Width: textureWidth, Height: textureHeight, BytesPerRow: padded})
	commands, err := gpu.library.Finish(encoder)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.library.ReleaseCommandBuffer(commands)
	gpu.expectNoErrors(t)
	gpu.library.Submit(gpu.queue, commands)
	data, err := gpu.library.MapRead(testContext(t), gpu.device, buffer, 0, padded*textureHeight)
	if err != nil {
		t.Fatal(err)
	}
	var rows []byte
	for y := range textureHeight {
		rows = append(rows, data[y*padded:y*padded+textureWidth*4]...)
	}
	return rows
}

func (gpu testGPU) texture(t *testing.T, format TextureFormat, usage TextureUsage) Texture {
	t.Helper()
	texture, err := gpu.library.CreateTexture(gpu.device, TextureOptions{Width: textureWidth, Height: textureHeight, Format: format, Usage: usage})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { gpu.library.ReleaseTexture(texture) })
	return texture
}

func (gpu testGPU) view(t *testing.T, texture Texture) TextureView {
	t.Helper()
	view, err := gpu.library.CreateView(texture)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { gpu.library.ReleaseTextureView(view) })
	return view
}

// A texture written from Go memory is read by a shader through a bind group of
// the explicit layout, byte for byte. The rows are not padded to 256 bytes.
func TestAWrittenTextureIsSampledThroughABindGroup(t *testing.T) {
	tests := []struct {
		name     string
		format   TextureFormat
		channels int
	}{
		{"four channels", TextureFormatRGBA8Unorm, 4},
		{"one channel", TextureFormatR8Unorm, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gpu := openTestDevice(t, DeviceOptions{})
			library := gpu.library
			source := gpu.texture(t, test.format, TextureUsageTextureBinding|TextureUsageCopyDst)
			written := texelBytes(test.channels)
			library.WriteTexture(gpu.queue, source, written, uint32(textureWidth*test.channels), wholeTexture)
			layout, err := library.CreateTextureBindGroupLayout(gpu.device, "test")
			if err != nil {
				t.Fatal(err)
			}
			defer library.ReleaseBindGroupLayout(layout)
			group, err := library.CreateTextureBindGroup(gpu.device, "test", layout, gpu.view(t, source))
			if err != nil {
				t.Fatal(err)
			}
			defer library.ReleaseBindGroup(group)
			pipelineLayout, err := library.CreatePipelineLayout(gpu.device, "test", layout)
			if err != nil {
				t.Fatal(err)
			}
			defer library.ReleasePipelineLayout(pipelineLayout)
			module, err := library.CreateShaderModule(gpu.device, "test", loadShader)
			if err != nil {
				t.Fatal(err)
			}
			defer library.ReleaseShaderModule(module)
			pipeline, err := library.CreateRenderPipeline(gpu.device, RenderPipelineOptions{
				Module: module, VertexEntry: "vertex_main", FragmentEntry: "fragment_main", Layout: pipelineLayout,
				Stride: 16, Attributes: []VertexAttribute{{Format: VertexFormatFloat32x4}},
				Format: TextureFormatRGBA8Unorm, Samples: 1,
			})
			if err != nil {
				t.Fatal(err)
			}
			defer library.ReleaseRenderPipeline(pipeline)
			vertices, err := library.CreateBuffer(gpu.device, BufferOptions{Size: 16, Usage: BufferUsageVertex | BufferUsageCopyDst})
			if err != nil {
				t.Fatal(err)
			}
			defer library.ReleaseBuffer(vertices)
			library.WriteBuffer(gpu.queue, vertices, 0, make([]byte, 16))
			target := gpu.texture(t, TextureFormatRGBA8Unorm, TextureUsageRenderAttachment|TextureUsageCopySrc)
			targetView := gpu.view(t, target)
			gpu.expectNoErrors(t)

			got := gpu.readTexture(t, target, func(encoder CommandEncoder) {
				pass, err := library.BeginRenderPass(encoder, RenderPassOptions{Target: targetView})
				if err != nil {
					t.Fatal(err)
				}
				defer library.ReleaseRenderPassEncoder(pass)
				library.SetPipeline(pass, pipeline)
				library.SetBindGroup(pass, 0, group)
				library.SetVertexBuffer(pass, 0, vertices, 0, 16)
				library.Draw(pass, 3, 1, 0, 0)
				library.EndPass(pass)
			})

			want := written
			if test.channels == 1 {
				want = nil
				for _, value := range written {
					want = append(want, value, 0, 0, 255)
				}
			}
			if !bytes.Equal(got, want) {
				t.Errorf("read %v\nwant %v", got, want)
			}
			gpu.expectNoErrors(t)
		})
	}
}

// A region is written where it lies and nothing else changes. Its rows come
// from a wider picture, so they lie further apart than the region is wide.
func TestWriteTextureWritesOnlyItsRegion(t *testing.T) {
	gpu := openTestDevice(t, DeviceOptions{})
	texture := gpu.texture(t, TextureFormatRGBA8Unorm, TextureUsageCopySrc|TextureUsageCopyDst)
	before := texelBytes(4)
	gpu.library.WriteTexture(gpu.queue, texture, before, textureWidth*4, wholeTexture)
	patch := make([]byte, len(before))
	for i := range patch {
		patch[i] = byte(200 + i)
	}
	region := image.Rect(1, 1, 4, 3)

	gpu.library.WriteTexture(gpu.queue, texture, patch, textureWidth*4, region)
	got := gpu.readTexture(t, texture, func(CommandEncoder) {})

	want := slices.Clone(before)
	for y := range region.Dy() {
		row := ((region.Min.Y+y)*textureWidth + region.Min.X) * 4
		copy(want[row:row+region.Dx()*4], patch[y*textureWidth*4:])
	}
	if !bytes.Equal(got, want) {
		t.Errorf("read %v\nwant %v", got, want)
	}
	gpu.expectNoErrors(t)
}

func TestCopyTextureToTexture(t *testing.T) {
	gpu := openTestDevice(t, DeviceOptions{})
	from := gpu.texture(t, TextureFormatRGBA8Unorm, TextureUsageCopySrc|TextureUsageCopyDst)
	to := gpu.texture(t, TextureFormatRGBA8Unorm, TextureUsageCopySrc|TextureUsageCopyDst)
	written := texelBytes(4)
	gpu.library.WriteTexture(gpu.queue, from, written, textureWidth*4, wholeTexture)

	got := gpu.readTexture(t, to, func(encoder CommandEncoder) {
		gpu.library.CopyTextureToTexture(encoder, from, to, textureWidth, textureHeight)
	})

	if !bytes.Equal(got, written) {
		t.Errorf("read %v\nwant %v", got, written)
	}
	gpu.expectNoErrors(t)
}
