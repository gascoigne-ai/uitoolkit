package wgpurender

import (
	"image"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

func TestBeginRefusesATargetItCannotDrawOn(t *testing.T) {
	tests := []struct {
		name   string
		onto   Target
		accept bool
		// want is what the error says.
		want []string
	}{
		{"no target", nil, false, []string{"no target"}},
		{"no view", ViewTarget{}, false, []string{"no view"}},
		{"no texture view", TextureTarget{Format: FormatRGBA8Unorm}, false, []string{"no view"}},
		{"an empty viewport", ViewTarget{View: hostView, Viewport: image.Rect(3, 3, 3, 9)}, false, []string{"viewport"}},
		{"a negative origin", ViewTarget{View: hostView, Viewport: image.Rect(-1, 0, 7, 4)}, false, []string{"viewport"}},
		{"past the largest texture", ViewTarget{View: hostView, Viewport: image.Rect(8190, 0, 8198, 4)}, false, []string{"viewport"}},
		{"a size that is not that of Resize", ViewTarget{View: hostView, Viewport: image.Rect(0, 0, 10, 10)}, false, []string{"viewport", "Resize"}},
		{"the size of Resize", ViewTarget{View: hostView, Viewport: image.Rect(2, 1, 10, 5)}, true, nil},
		{"a texture of sRGB", TextureTarget{View: hostView, Format: Format(webgpu.TextureFormatRGBA8UnormSrgb)}, false, []string{"sRGB", "viewFormats"}},
		{"a texture of another format", TextureTarget{View: hostView, Format: Format(webgpu.TextureFormatR8Unorm)}, false, []string{"neither FormatRGBA8Unorm nor FormatBGRA8Unorm"}},
		{"a texture of RGBA8", TextureTarget{View: hostView, Format: FormatRGBA8Unorm}, true, nil},
		{"a texture of BGRA8", TextureTarget{View: hostView, Format: FormatBGRA8Unorm}, true, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, fake := embedded(t)
			resize(t, device, 8, 4)

			canvas, err := device.Begin(hostEncoder, test.onto)

			if test.accept {
				if err != nil || canvas == nil || device.frame.phase != phaseOpen {
					t.Fatalf("Begin = %v, %v and the phase %v, want an open frame", canvas, err, device.frame.phase)
				}
				return
			}
			if err == nil || canvas != nil || device.frame.phase != phaseIdle {
				t.Fatalf("Begin = %v, %v and the phase %v, want an error and an idle device", canvas, err, device.frame.phase)
			}
			for _, want := range append([]string{"wgpurender: begin: "}, test.want...) {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("%v does not say %q", err, want)
				}
			}
			if err := device.End(true); err == nil || !strings.Contains(err.Error(), "no frame is open") {
				t.Errorf("End after the refused Begin: %v", err)
			}
			if len(fake.encoded) != 0 || len(fake.tried) != 0 {
				t.Errorf("%d encodes and %d trials after a refused Begin, want none", len(fake.encoded), len(fake.tried))
			}
		})
	}
}

func TestTheCompositeLiesInTheViewport(t *testing.T) {
	tests := []struct {
		name     string
		viewport image.Rectangle
		// box is where the shader finds the layer, in pixels of the whole view:
		// it reads the position of a fragment in those, not in the viewport's.
		box [4]float32
	}{
		{"a part of the view", image.Rect(3, 2, 11, 6), [4]float32{3, 2, 11, 6}},
		{"the whole view, as the zero rectangle", image.Rectangle{}, [4]float32{0, 0, 8, 4}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, fake := embedded(t)
			resize(t, device, 8, 4)
			canvas, err := device.Begin(hostEncoder, ViewTarget{View: hostView, Viewport: test.viewport})
			if err != nil {
				t.Fatal(err)
			}
			mark(canvas, 0)

			end(t, device, true)

			encoded := lastEncode(t, fake, 0)
			composite := encoded.passes[len(encoded.passes)-1]
			if composite.view != webgpu.TextureView(hostView) || composite.load != loadKeep {
				t.Errorf("composite on view %v, load %v; want the host's view, kept", composite.view, composite.load)
			}
			if box := encoded.instances[len(encoded.instances)-1].box; box != test.box {
				t.Errorf("the layer is laid in the box %v, want %v", box, test.box)
			}
		})
	}
}

func TestATextureTargetIsReplacedEveryFrame(t *testing.T) {
	texture := TextureTarget{View: hostView, Format: FormatRGBA8Unorm}
	tests := []struct {
		name string
		// first draws a frame before the one under test.
		first bool
		drew  bool
	}{
		{"a frame that draws", false, true},
		{"a blank layer, End(false)", false, false},
		{"a kept UI", true, false},
		{"a drawn frame after one", true, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, fake := embedded(t)
			if test.first {
				drawnFrame(t, device)
			}
			before := len(fake.encoded)
			canvas, err := device.Begin(hostEncoder, texture)
			if err != nil {
				t.Fatal(err)
			}
			if test.drew {
				mark(canvas, 0)
			}

			end(t, device, test.drew)

			encoded := lastEncode(t, fake, before)
			composite := encoded.passes[len(encoded.passes)-1]
			wantPipeline, _ := device.pipelines.get(fake, pipelineKey{program: programPicture, format: webgpu.TextureFormatRGBA8Unorm, samples: 1})
			if composite.view != webgpu.TextureView(hostView) || composite.load != loadClear ||
				len(composite.runs) != 1 || composite.runs[0].pipeline != wantPipeline {
				t.Errorf("composite %+v, want a clearing pass on the texture's view with the picture pipeline of RGBA8", composite)
			}
		})
	}
	t.Run("a view with nothing to lay over encodes no composite", func(t *testing.T) {
		device, fake := embedded(t)
		if _, err := device.Begin(hostEncoder, ViewTarget{View: hostView}); err != nil {
			t.Fatal(err)
		}

		end(t, device, false)

		if len(fake.encoded) != 0 || len(fake.tried) != 0 {
			t.Errorf("%d encodes and %d trials, want none", len(fake.encoded), len(fake.tried))
		}
	})
}
