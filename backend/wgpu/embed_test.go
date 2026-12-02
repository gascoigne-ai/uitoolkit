package wgpurender

import (
	"image"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/draw"
	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
)

var (
	someDevice = NewNative[NativeDevice](1)
	someQueue  = NewNative[NativeQueue](2)
	someView   = NewNative[NativeView](1 << 22)
)

func TestNewDeviceChecksItsInputs(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "libwgpu_native.none")
	tests := []struct {
		name   string
		device NativeDevice
		queue  NativeQueue
		format Format
		want   []string
	}{
		{"no device", NativeDevice{}, someQueue, FormatRGBA8Unorm, []string{"device"}},
		{"no queue", someDevice, NativeQueue{}, FormatRGBA8Unorm, []string{"queue"}},
		{"no format", someDevice, someQueue, 0, []string{"format 0"}},
		{"a number that is no format", someDevice, someQueue, Format(9), []string{"format 9"}},
		// What passes the checks goes on to the library.
		{"a library that is not there", someDevice, someQueue, FormatBGRA8Unorm, []string{missing}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, err := NewDevice(test.device, test.queue, test.format, LibraryPath(missing))

			if err == nil || device != nil {
				t.Fatalf("NewDevice = %v, %v; want an error", device, err)
			}
			for _, want := range test.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("%v does not say %q", err, want)
				}
			}
		})
	}
}

func TestHostTargetOfRefusesWhatNeedsNoDevice(t *testing.T) {
	tests := []struct {
		name   string
		onto   Target
		want   draw.HostTarget
		refuse string
	}{
		{"no target", nil, draw.HostTarget{}, "no target"},
		{"no view", ViewTarget{}, draw.HostTarget{}, "no view"},
		{"no texture view", TextureTarget{Format: FormatRGBA8Unorm}, draw.HostTarget{}, "no view"},
		{"a texture of no format", TextureTarget{View: someView}, draw.HostTarget{}, "neither FormatRGBA8Unorm nor FormatBGRA8Unorm"},
		{"a texture of a number that is no format", TextureTarget{View: someView, Format: Format(9)}, draw.HostTarget{}, "format 9"},
		{"a view", ViewTarget{View: someView, Viewport: image.Rect(1, 2, 3, 4)},
			draw.HostTarget{View: webgpu.TextureView(someView.raw), Viewport: image.Rect(1, 2, 3, 4)}, ""},
		{"a texture of RGBA8", TextureTarget{View: someView, Format: FormatRGBA8Unorm},
			draw.HostTarget{View: webgpu.TextureView(someView.raw), Format: webgpu.TextureFormatRGBA8Unorm, Replace: true}, ""},
		{"a texture of BGRA8", TextureTarget{View: someView, Format: FormatBGRA8Unorm},
			draw.HostTarget{View: webgpu.TextureView(someView.raw), Format: webgpu.TextureFormatBGRA8Unorm, Replace: true}, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := hostTargetOf(test.onto)

			if test.refuse != "" {
				if err == nil || !strings.Contains(err.Error(), test.refuse) {
					t.Errorf("hostTargetOf = %v, want an error that says %q", err, test.refuse)
				}
				return
			}
			if err != nil || got != test.want {
				t.Errorf("hostTargetOf = %+v, %v; want %+v", got, err, test.want)
			}
		})
	}
}
