package window_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/window"
)

func TestCheckRefusesAnAskedFeatureThePlatformLacks(t *testing.T) {
	config := window.NewConfig(window.Fullscreen(), window.Icon(solid(1)))
	err := config.Check("the wgpu renderer on X11", window.FeatureResizable)
	if !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("err = %v, want ErrUnsupported", err)
	}
	var unsupported *window.UnsupportedError
	if !errors.As(err, &unsupported) {
		t.Fatalf("err = %v, want *UnsupportedError", err)
	}
	if unsupported.Feature != window.FeatureFullscreen {
		t.Errorf("Feature = %v, want the first missing one, Fullscreen", unsupported.Feature)
	}
	if unsupported.Platform != "the wgpu renderer on X11" {
		t.Errorf("Platform = %q", unsupported.Platform)
	}
	want := "window: Fullscreen is not supported by the wgpu renderer on X11"
	if err.Error() != want {
		t.Errorf("message %q, want %q", err.Error(), want)
	}
	if !strings.Contains(err.Error(), "Fullscreen") {
		t.Errorf("message does not name the feature")
	}
}

func TestCheckPassesWhatIsSupportedOrNotAsked(t *testing.T) {
	config := window.NewConfig(window.Resizable(), window.Title("x"))
	if err := config.Check("p", window.FeatureResizable); err != nil {
		t.Errorf("supported feature: %v", err)
	}
	if err := window.NewConfig().Check("p"); err != nil {
		t.Errorf("nothing asked: %v", err)
	}
}

func TestCheckRefusesAnImpossibleSize(t *testing.T) {
	cases := []struct {
		name string
		opts []window.Option
	}{
		{"zero width", []window.Option{window.Size(0, 1)}},
		{"negative height", []window.Option{window.Size(1, -1)}},
		{"negative min width", []window.Option{window.MinSize(-1, 0)}},
		{"min wider than size", []window.Option{window.Size(100, 100), window.MinSize(101, 1)}},
		{"min taller than size", []window.Option{window.Size(100, 100), window.MinSize(1, 101)}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := window.NewConfig(testCase.opts...).Check("p", window.FeatureMinSize)
			if err == nil {
				t.Fatal("no error")
			}
			if errors.Is(err, errors.ErrUnsupported) {
				t.Errorf("a bad value is not an unsupported feature: %v", err)
			}
		})
	}
}
