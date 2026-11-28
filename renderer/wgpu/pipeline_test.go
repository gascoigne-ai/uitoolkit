package wgpurender

import (
	"image"
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

func TestPipelinesAreKeyedByFormatSamplesAndDepth(t *testing.T) {
	fake := newFakeGPU()
	cache := pipelineCache{}
	keys := []pipelineKey{
		{format: webgpu.TextureFormatRGBA8Unorm, samples: 1},
		{format: webgpu.TextureFormatBGRA8Unorm, samples: 1},
		{format: webgpu.TextureFormatBGRA8Unorm, samples: 4},
		{format: webgpu.TextureFormatBGRA8Unorm, samples: 4, depth: webgpu.TextureFormatDepth24Plus},
	}
	first := map[pipelineKey]webgpu.RenderPipeline{}
	for range 2 {
		for _, key := range keys {
			got, err := cache.get(fake, key)
			if err != nil {
				t.Fatal(err)
			}
			if before, seen := first[key]; seen && before != got {
				t.Errorf("%+v: pipeline %d, then %d", key, before, got)
			}
			first[key] = got
		}
	}
	if !slices.Equal(fake.created, keys) {
		t.Errorf("created %+v, want one for each of %+v", fake.created, keys)
	}
}

func TestFramesAndOffscreensShareThePipelineOfOneKey(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(8, 8)
	for range 2 {
		main := beginMain(t, device)
		mark(offscreen, 0)
		mark(main, 0)
		endMain(t, device)
	}
	want := []pipelineKey{
		{format: webgpu.TextureFormatRGBA8Unorm, samples: 1},
		{format: webgpu.TextureFormatBGRA8Unorm, samples: 1},
	}
	if !slices.Equal(fake.created, want) {
		t.Errorf("created %+v, want %+v", fake.created, want)
	}
}

func TestSRGBTargetIsRefused(t *testing.T) {
	for _, format := range []webgpu.TextureFormat{webgpu.TextureFormatRGBA8UnormSrgb, webgpu.TextureFormatBGRA8UnormSrgb} {
		device, _ := fakeDevice()
		if _, err := device.beginFrame(mainView, format, image.Pt(8, 8)); err == nil {
			t.Errorf("format %d: no error", format)
		}
		if err := device.endFrame(); err == nil {
			t.Errorf("format %d: the refused frame is open", format)
		}
	}
}
