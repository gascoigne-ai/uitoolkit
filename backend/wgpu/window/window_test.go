package wgpuwindow

import (
	"errors"
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/window"
)

// neverOpened is an opener that fails the test: what Check refuses must not
// reach the window system.
func neverOpened(t *testing.T) func(settings) (*Window, error) {
	return func(settings) (*Window, error) {
		t.Helper()
		t.Error("the window system was asked to open a window")
		return nil, errors.New("opened")
	}
}

func TestNewRefusesWhatCheckRefusesBeforeAnythingOpens(t *testing.T) {
	tests := []struct {
		name   string
		config window.Config
		// feature is the feature of the *window.UnsupportedError wanted; zero is
		// a plain error that holds contains.
		feature  window.Feature
		contains string
	}{
		{"a size of no width", window.NewConfig(window.Size(0, 10)), 0, "size"},
		{"a negative minimum", window.NewConfig(window.MinSize(-1, 0)), 0, "minimum"},
		{"a minimum over the size", window.NewConfig(window.Size(100, 100), window.MinSize(200, 50)), 0, "minimum"},
		{"an icon", window.NewConfig(window.Icon(image.NewRGBA(image.Rect(0, 0, 16, 16)))), window.FeatureIcon, ""},
		{"a side past 8192", window.NewConfig(window.Size(9000, 10)), 0, "8192"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			made, err := newWith(neverOpened(t), macOSName, test.config)

			if made != nil || err == nil {
				t.Fatalf("newWith returned %v, %v, want a refusal", made, err)
			}
			if test.feature == 0 {
				if !strings.Contains(err.Error(), test.contains) {
					t.Errorf("error %q, want one that says %q", err, test.contains)
				}
				return
			}
			var unsupported *window.UnsupportedError
			if !errors.As(err, &unsupported) || unsupported.Feature != test.feature ||
				unsupported.Platform != "the wgpu renderer on "+macOSName {
				t.Errorf("error %#v, want an UnsupportedError of %v on the wgpu renderer on %s", err, test.feature, macOSName)
			}
			if !errors.Is(err, errors.ErrUnsupported) {
				t.Errorf("error %v does not wrap ErrUnsupported", err)
			}
		})
	}
}

// describes is the settings of an opener as one line.
func describes(asked settings) string {
	width, height := asked.config.Size()
	minWidth, minHeight := asked.config.MinSize()
	return fmt.Sprintf("%q %dx%d min %dx%d resizable=%v fullscreen=%v library %q", asked.config.Title(), width, height,
		minWidth, minHeight, asked.config.Resizable(), asked.config.Fullscreen(), asked.libraryPath)
}

func TestNewHandsTheConfigAndOptionsToTheSystem(t *testing.T) {
	tests := []struct {
		name   string
		config window.Config
		opts   []Option
		want   string
	}{
		{"every setting", window.NewConfig(window.Title("demo"), window.Size(300, 200), window.MinSize(100, 50), window.Resizable()),
			[]Option{LibraryPath("lib/wgpu")}, `"demo" 300x200 min 100x50 resizable=true fullscreen=false library "lib/wgpu"`},
		{"fullscreen", window.NewConfig(window.Fullscreen()), nil,
			`"" 640x480 min 0x0 resizable=false fullscreen=true library ""`},
		{"a plain config is the default window", window.NewConfig(), nil,
			`"" 640x480 min 0x0 resizable=false fullscreen=false library ""`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got string
			opened := func(asked settings) (*Window, error) {
				got = describes(asked)
				return nil, nil
			}

			if _, err := newWith(opened, x11Name, test.config, test.opts...); err != nil {
				t.Fatal(err)
			}

			if got != test.want {
				t.Errorf("the system was asked for %s, want %s", got, test.want)
			}
		})
	}
}

func TestNewHandsTheIconToTheSystemOnX11(t *testing.T) {
	icon := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	var got []image.Image
	opened := func(asked settings) (*Window, error) {
		got = asked.config.Icon()
		return nil, nil
	}

	if _, err := newWith(opened, x11Name, window.NewConfig(window.Icon(icon))); err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0] != image.Image(icon) {
		t.Errorf("the system was handed the icons %v, want the one asked for", got)
	}
}

func TestNewWrapsWhatTheSystemFailsWith(t *testing.T) {
	opened := func(settings) (*Window, error) { return nil, errors.ErrUnsupported }

	_, err := newWith(opened, x11Name, window.NewConfig())

	if !errors.Is(err, errors.ErrUnsupported) || !strings.HasPrefix(err.Error(), "wgpu window: ") {
		t.Errorf("error %v, want the one of the system after the prefix \"wgpu window: \"", err)
	}
}

func TestRunChecksTheConfigBeforeItShowsTheWindow(t *testing.T) {
	test := newLoopTest(mapped)
	test.window.windowSystem = macOSName
	test.window.config = window.NewConfig(window.Icon(image.NewRGBA(image.Rect(0, 0, 16, 16))))

	err := test.window.Run(test.host)

	var unsupported *window.UnsupportedError
	if !errors.As(err, &unsupported) || unsupported.Feature != window.FeatureIcon {
		t.Errorf("Run returned %v, want an UnsupportedError of Icon", err)
	}
	if test.system.shown || len(test.host.layouts) != 0 || test.host.updates != 0 {
		t.Errorf("Run showed the window (%v), laid out %v and updated %d times", test.system.shown, test.host.layouts, test.host.updates)
	}
	test.window.Close()
	test.wantLog(t, released...)
}

func TestPhysicalSizesScaleTheSizeAndTheMinimum(t *testing.T) {
	tests := []struct {
		name            string
		config          window.Config
		scale           float64
		size, minimum   image.Point
		wantErrContains string
	}{
		{"at scale 1", window.NewConfig(window.Size(320, 240), window.MinSize(100, 50)), 1,
			image.Pt(320, 240), image.Pt(100, 50), ""},
		{"at 1.5 rounds half up", window.NewConfig(window.Size(300, 201), window.MinSize(101, 33)), 1.5,
			image.Pt(450, 302), image.Pt(152, 50), ""},
		{"no minimum stays none", window.NewConfig(window.Size(100, 100)), 2,
			image.Pt(200, 200), image.Point{}, ""},
		{"a minimum on one side leaves the other none", window.NewConfig(window.Size(100, 100), window.MinSize(0, 40)), 2,
			image.Pt(200, 200), image.Pt(0, 80), ""},
		{"a size scaled to nothing is a pixel", window.NewConfig(window.Size(1, 1)), 0.1,
			image.Pt(1, 1), image.Point{}, ""},
		{"a minimum rounded to nothing is none", window.NewConfig(window.Size(100, 100), window.MinSize(1, 1)), 0.1,
			image.Pt(10, 10), image.Pt(0, 0), ""},
		{"past 8192 pixels", window.NewConfig(window.Size(5000, 100)), 2, image.Point{}, image.Point{}, "8192"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			size, minimum, err := physicalSizes(test.config, test.scale)

			if test.wantErrContains != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErrContains) {
					t.Errorf("error %v, want one that says %q", err, test.wantErrContains)
				}
				return
			}
			if err != nil || size != test.size || minimum != test.minimum {
				t.Errorf("physicalSizes %v, %v, %v, want %v, %v", size, minimum, err, test.size, test.minimum)
			}
		})
	}
}

func TestNoDownloadReachesTheOpener(t *testing.T) {
	tests := []struct {
		name string
		opts []Option
		want bool
	}{
		{"default downloads", nil, false},
		{"NoDownload", []Option{NoDownload()}, true},
		{"a library path does not turn it on", []Option{LibraryPath("x")}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got bool
			opened := func(asked settings) (*Window, error) {
				got = asked.noDownload
				return nil, nil
			}

			if _, err := newWith(opened, x11Name, window.NewConfig(), test.opts...); err != nil {
				t.Fatal(err)
			}

			if got != test.want {
				t.Errorf("noDownload = %v, want %v", got, test.want)
			}
		})
	}
}
