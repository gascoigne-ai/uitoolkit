package webgpu

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"unsafe"
)

func TestSurfaceStatusDecidesTheFrame(t *testing.T) {
	tests := []struct {
		name   string
		status surfaceStatus
		want   SurfaceAction
	}{
		{"optimal draws", surfaceSuccessOptimal, SurfaceDraw},
		{"suboptimal draws and reconfigures", surfaceSuccessSuboptimal, SurfaceDrawThenReconfigure},
		{"timeout skips", surfaceTimeout, SurfaceSkip},
		{"outdated reconfigures and skips", surfaceOutdated, SurfaceReconfigureThenSkip},
		{"lost reconfigures and skips", surfaceLost, SurfaceReconfigureThenSkip},
		{"error fails", surfaceError, SurfaceFail},
		{"occluded skips", surfaceOccluded, SurfaceSkip},
		{"zero fails", 0, SurfaceFail},
		{"past the table fails", surfaceError + 1, SurfaceFail},
		{"an unknown native status fails", surfaceOccluded + 1, SurfaceFail},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := surfaceActionFor(test.status); got != test.want {
				t.Errorf("status %d: action %d, want %d", test.status, got, test.want)
			}
		})
	}
}

func TestAdapterRequestCarriesTheCompatibleSurface(t *testing.T) {
	request := adapterRequest(AdapterOptions{CompatibleSurface: 7})

	if request.CompatibleSurface != 7 {
		t.Errorf("CompatibleSurface %d, want 7", request.CompatibleSurface)
	}
}

func TestSurfaceDescriptorChainsTheWindow(t *testing.T) {
	tests := []struct {
		name   string
		goos   string
		source SurfaceSource
		want   any
	}{
		{"an Xlib window", "linux", XlibWindow{Display: 0x1000, Window: 1<<32 + 5},
			surfaceSourceXlibWindow{Chain: chainedStruct{SType: sTypeSurfaceSourceXlibWindow}, Display: 0x1000, Window: 1<<32 + 5}},
		{"a Metal layer", "darwin", MetalLayer{Layer: 0x2000},
			surfaceSourceMetalLayer{Chain: chainedStruct{SType: sTypeSurfaceSourceMetalLayer}, Layer: 0x2000}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var frame callFrame
			defer frame.release()

			descriptor, err := describeSurface(&frame, test.source, test.goos)

			if err != nil {
				t.Fatal(err)
			}
			if descriptor.NextInChain == nil {
				t.Fatal("nothing is chained")
			}
			// The chain is the first field of each source.
			var got any
			switch test.want.(type) {
			case surfaceSourceXlibWindow:
				got = *(*surfaceSourceXlibWindow)(unsafe.Pointer(descriptor.NextInChain))
			case surfaceSourceMetalLayer:
				got = *(*surfaceSourceMetalLayer)(unsafe.Pointer(descriptor.NextInChain))
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("chained %+v, want %+v", got, test.want)
			}
		})
	}
}

// wgpu-native ends the process on each of these but the zero window, which
// makes a surface without a format.
func TestSurfaceSourceThatCannotWorkIsRefused(t *testing.T) {
	tests := []struct {
		name   string
		goos   string
		source SurfaceSource
		want   string
	}{
		{"no source", "linux", nil, "no window"},
		{"no display", "linux", XlibWindow{Window: 1}, "display"},
		{"no window", "linux", XlibWindow{Display: 1}, "window"},
		{"no layer", "darwin", MetalLayer{}, "layer"},
		{"a Metal layer on Linux", "linux", MetalLayer{Layer: 1}, "linux"},
		{"an Xlib window on macOS", "darwin", XlibWindow{Display: 1, Window: 1}, "darwin"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var frame callFrame
			defer frame.release()

			_, err := describeSurface(&frame, test.source, test.goos)

			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("error %v, want one naming %q", err, test.want)
			}
		})
	}
}

func TestSurfaceConfigurationIsDescribed(t *testing.T) {
	base := SurfaceConfiguration{
		Format: TextureFormatBGRA8UnormSrgb, Usage: TextureUsageRenderAttachment,
		Width: 640, Height: maxSurfaceSide, AlphaMode: CompositeAlphaModeOpaque,
	}
	tests := []struct {
		name  string
		view  TextureFormat
		views []TextureFormat
	}{
		{"no view format", 0, nil},
		{"the format itself is not listed", TextureFormatBGRA8UnormSrgb, nil},
		{"another view format is listed", TextureFormatBGRA8Unorm, []TextureFormat{TextureFormatBGRA8Unorm}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var frame callFrame
			defer frame.release()
			configuration := base
			configuration.ViewFormat = test.view

			got, err := describeConfiguration(&frame, 9, configuration)

			if err != nil {
				t.Fatal(err)
			}
			var views []TextureFormat
			if got.ViewFormats != nil {
				views = unsafe.Slice(got.ViewFormats, got.ViewFormatCount)
			}
			if !slices.Equal(views, test.views) || int(got.ViewFormatCount) != len(test.views) {
				t.Errorf("view formats %v (count %d), want %v", views, got.ViewFormatCount, test.views)
			}
			flat := *got
			flat.ViewFormats, flat.ViewFormatCount = nil, 0
			want := surfaceConfiguration{
				Device: 9, Format: TextureFormatBGRA8UnormSrgb, Usage: TextureUsageRenderAttachment,
				Width: 640, Height: maxSurfaceSide, AlphaMode: CompositeAlphaModeOpaque, PresentMode: presentModeFifo,
			}
			if flat != want {
				t.Errorf("configuration %+v, want %+v", flat, want)
			}
		})
	}
}

// wgpu-native ends the process on each of these.
func TestSurfaceConfigurationThatWouldAbortIsRefused(t *testing.T) {
	tests := []struct {
		name   string
		change func(*SurfaceConfiguration)
		want   string
	}{
		{"no width", func(configuration *SurfaceConfiguration) { configuration.Width = 0 }, "0x48"},
		{"no height", func(configuration *SurfaceConfiguration) { configuration.Height = 0 }, "64x0"},
		{"too wide", func(configuration *SurfaceConfiguration) { configuration.Width = maxSurfaceSide + 1 }, "8193x48"},
		{"too high", func(configuration *SurfaceConfiguration) { configuration.Height = maxSurfaceSide + 1 }, "64x8193"},
		{"no format", func(configuration *SurfaceConfiguration) { configuration.Format = 0 }, "format"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var frame callFrame
			defer frame.release()
			configuration := SurfaceConfiguration{Format: TextureFormatBGRA8Unorm, Usage: TextureUsageRenderAttachment, Width: 64, Height: 48}
			test.change(&configuration)

			_, err := describeConfiguration(&frame, 9, configuration)

			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("error %v, want one naming %q", err, test.want)
			}
		})
	}
}

// The arrays belong to wgpu-native, which frees them right after the copy.
func TestSurfaceCapabilitiesAreCopiedOut(t *testing.T) {
	formats := []TextureFormat{TextureFormatBGRA8UnormSrgb, TextureFormatBGRA8Unorm}
	alphaModes := []CompositeAlphaMode{CompositeAlphaModeOpaque}
	raw := &surfaceCapabilities{
		Usages:      TextureUsageRenderAttachment | TextureUsageCopySrc,
		FormatCount: 2, Formats: unsafe.Pointer(&formats[0]),
		AlphaModeCount: 1, AlphaModes: unsafe.Pointer(&alphaModes[0]),
	}

	got := copyCapabilities(raw)
	formats[0], alphaModes[0] = 0, 99

	want := SurfaceCapabilities{
		Usages:     TextureUsageRenderAttachment | TextureUsageCopySrc,
		Formats:    []TextureFormat{TextureFormatBGRA8UnormSrgb, TextureFormatBGRA8Unorm},
		AlphaModes: []CompositeAlphaMode{CompositeAlphaModeOpaque},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("capabilities %+v, want %+v", got, want)
	}
}

func TestSurfaceCapabilityListsAreBounded(t *testing.T) {
	formats := make([]TextureFormat, maxSurfaceValues+1)
	tests := []struct {
		name string
		raw  surfaceCapabilities
		want int
	}{
		{"no array", surfaceCapabilities{FormatCount: 3}, 0},
		{"more than the cap", surfaceCapabilities{FormatCount: maxSurfaceValues + 1, Formats: unsafe.Pointer(&formats[0])}, maxSurfaceValues},
		{"all of a short one", surfaceCapabilities{FormatCount: 2, Formats: unsafe.Pointer(&formats[0])}, 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := len(copyCapabilities(&test.raw).Formats); got != test.want {
				t.Errorf("%d formats, want %d", got, test.want)
			}
		})
	}
}

func TestSurfaceTextureOfAFrame(t *testing.T) {
	tests := []struct {
		name    string
		raw     surfaceTexture
		action  SurfaceAction
		unused  Texture
		failure string
	}{
		{"optimal", surfaceTexture{Status: surfaceSuccessOptimal, Texture: 5}, SurfaceDraw, 0, ""},
		{"suboptimal", surfaceTexture{Status: surfaceSuccessSuboptimal, Texture: 5}, SurfaceDrawThenReconfigure, 0, ""},
		{"timeout", surfaceTexture{Status: surfaceTimeout}, SurfaceSkip, 0, ""},
		{"outdated", surfaceTexture{Status: surfaceOutdated}, SurfaceReconfigureThenSkip, 0, ""},
		{"a skipped texture is given back", surfaceTexture{Status: surfaceLost, Texture: 5}, SurfaceReconfigureThenSkip, 5, ""},
		{"an error", surfaceTexture{Status: surfaceError}, SurfaceFail, 0, "status 0x6"},
		{"the texture of an error is given back", surfaceTexture{Status: surfaceError, Texture: 5}, SurfaceFail, 5, "status 0x6"},
		{"a status nobody listed", surfaceTexture{Status: 0}, SurfaceFail, 0, "status 0x0"},
		{"nothing to draw into", surfaceTexture{Status: surfaceSuccessOptimal}, SurfaceFail, 0, "no texture"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			action, unused, err := surfaceFrame(test.raw)

			if action != test.action || unused != test.unused {
				t.Errorf("action %d with unused texture %d, want %d with %d", action, unused, test.action, test.unused)
			}
			if test.failure == "" {
				if err != nil {
					t.Errorf("error %v, want none", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.failure) {
				t.Errorf("error %v, want one naming %q", err, test.failure)
			}
		})
	}
}
