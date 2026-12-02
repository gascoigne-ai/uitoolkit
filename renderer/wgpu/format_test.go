package wgpurender

import (
	"slices"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// TestEachFormatReachesWgpuAsItsOwnValue pins that the toolkit's Format and the
// value wgpu-native gets are one mapping, in both places a host gives a format:
// the device's, which Begin takes for a ViewTarget, and a TextureTarget's own.
func TestEachFormatReachesWgpuAsItsOwnValue(t *testing.T) {
	tests := []struct {
		name   string
		format Format
		want   webgpu.TextureFormat
		// other is the format of the device when a texture brings its own.
		other webgpu.TextureFormat
	}{
		{"RGBA8", FormatRGBA8Unorm, webgpu.TextureFormatRGBA8Unorm, webgpu.TextureFormatBGRA8Unorm},
		{"BGRA8", FormatBGRA8Unorm, webgpu.TextureFormatBGRA8Unorm, webgpu.TextureFormatRGBA8Unorm},
	}
	for _, test := range tests {
		got, err := test.format.textureFormat()
		if err != nil || got != test.want {
			t.Fatalf("%s: textureFormat = %v, %v, want %v", test.name, got, err, test.want)
		}
		for _, onto := range []struct {
			name   string
			device webgpu.TextureFormat
			target Target
		}{
			{"a view", got, ViewTarget{View: hostView}},
			{"a texture", test.other, TextureTarget{View: hostView, Format: test.format}},
		} {
			t.Run(test.name+" on "+onto.name, func(t *testing.T) {
				fake := newFakeGPU()
				fake.views[webgpu.TextureView(hostView.raw)] = "H"
				device := newEmbeddedDevice(fake, onto.device)
				resize(t, device, 8, 8)
				canvas, err := device.Begin(hostEncoder, onto.target)
				if err != nil {
					t.Fatal(err)
				}
				mark(canvas, 0)

				end(t, device, true)

				key := pipelineKey{program: programPicture, format: test.want, samples: 1}
				if !slices.Contains(fake.created, key) {
					t.Errorf("pipelines %+v, want one for %v", fake.created, test.want)
				}
			})
		}
	}
}

// TestNewDeviceAndBeginRefuseAFormatThatIsNone covers the values of Format that
// no constant names: none, which is the zero value, and one past the last.
func TestNewDeviceAndBeginRefuseAFormatThatIsNone(t *testing.T) {
	tests := []struct {
		name   string
		format Format
	}{
		{"none", 0},
		{"past the last", Format(9)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, err := NewDevice(NewNative[NativeDevice](1), NewNative[NativeQueue](2), test.format)
			if err == nil || device != nil || !strings.Contains(err.Error(), "neither FormatRGBA8Unorm nor FormatBGRA8Unorm") {
				t.Errorf("NewDevice = %v, %v, want that error", device, err)
			}

			embedded, _ := embedded(t)
			canvas, err := embedded.Begin(hostEncoder, TextureTarget{View: hostView, Format: test.format})
			if err == nil || canvas != nil || !strings.Contains(err.Error(), "neither FormatRGBA8Unorm nor FormatBGRA8Unorm") {
				t.Errorf("Begin = %v, %v, want that error", canvas, err)
			}
		})
	}
}

func TestNewNativeIsTheOnlyHandleThatIsNone(t *testing.T) {
	if NewNative[NativeView](0) != (NativeView{}) {
		t.Errorf("NewNative(0) is not the zero handle")
	}
	if NewNative[NativeView](5) == (NativeView{}) {
		t.Errorf("NewNative(5) is the zero handle")
	}
	if NewNative[NativeView](5) != NewNative[NativeView](5) {
		t.Errorf("two handles of one raw value differ")
	}
}
