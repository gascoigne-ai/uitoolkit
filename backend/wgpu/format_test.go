package wgpurender

import (
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/draw"
	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
)

// TestEachFormatReachesWgpuAsItsOwnValue pins that the toolkit's Format and the
// value wgpu-native gets are one mapping, in both places a host gives a format:
// the device's, which NewDevice takes for the views that are kept, and a
// TextureTarget's own, which Begin passes on.
func TestEachFormatReachesWgpuAsItsOwnValue(t *testing.T) {
	tests := []struct {
		name   string
		format Format
		want   webgpu.TextureFormat
	}{
		{"RGBA8", FormatRGBA8Unorm, webgpu.TextureFormatRGBA8Unorm},
		{"BGRA8", FormatBGRA8Unorm, webgpu.TextureFormatBGRA8Unorm},
	}
	for _, test := range tests {
		got, err := test.format.textureFormat()
		if err != nil || got != test.want {
			t.Fatalf("%s: textureFormat = %v, %v, want %v", test.name, got, err, test.want)
		}
		onto, err := hostTargetOf(TextureTarget{View: someView, Format: test.format})
		if err != nil || onto.Format != test.want || !onto.Replace {
			t.Errorf("%s: hostTargetOf = %+v, %v, want the format %v", test.name, onto, err, test.want)
		}
		hosted, err := checkHost(someDevice, someQueue, test.format)
		if err != nil || hosted != test.want {
			t.Errorf("%s: checkHost = %v, %v, want %v", test.name, hosted, err, test.want)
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

			onto, err := hostTargetOf(TextureTarget{View: someView, Format: test.format})
			if err == nil || onto != (draw.HostTarget{}) || !strings.Contains(err.Error(), "neither FormatRGBA8Unorm nor FormatBGRA8Unorm") {
				t.Errorf("hostTargetOf = %v, %v, want that error", onto, err)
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
