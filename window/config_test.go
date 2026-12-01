package window_test

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/window"
)

func solid(shade uint8) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{shade, shade, shade, 255})
	return img
}

func TestNewConfigWithoutOptionsHasTheDefaults(t *testing.T) {
	config := window.NewConfig()
	width, height := config.Size()
	minWidth, minHeight := config.MinSize()
	if config.Title() != "" || width != 640 || height != 480 || minWidth != 0 || minHeight != 0 {
		t.Errorf("title %q size %dx%d min %dx%d", config.Title(), width, height, minWidth, minHeight)
	}
	if config.Resizable() || config.Fullscreen() || len(config.Icon()) != 0 {
		t.Errorf("flags or icon set by default")
	}
}

func TestEachOptionSetsItsSetting(t *testing.T) {
	cases := []struct {
		name  string
		opt   window.Option
		check func(window.Config) bool
	}{
		{"Title", window.Title("x"), func(c window.Config) bool { return c.Title() == "x" }},
		{"Size", window.Size(800, 600), func(c window.Config) bool {
			w, h := c.Size()
			return w == 800 && h == 600
		}},
		{"MinSize", window.MinSize(100, 50), func(c window.Config) bool {
			w, h := c.MinSize()
			return w == 100 && h == 50
		}},
		{"Resizable", window.Resizable(), func(c window.Config) bool { return c.Resizable() }},
		{"Fullscreen", window.Fullscreen(), func(c window.Config) bool { return c.Fullscreen() }},
		{"Icon", window.Icon(solid(1), solid(2)), func(c window.Config) bool { return len(c.Icon()) == 2 }},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if !testCase.check(window.NewConfig(testCase.opt)) {
				t.Errorf("%s did not set its setting", testCase.name)
			}
		})
	}
}

func TestTheLaterOptionWins(t *testing.T) {
	config := window.NewConfig(
		window.Title("a"), window.Title("b"),
		window.Size(1, 1), window.Size(2, 3),
		window.MinSize(1, 1), window.MinSize(2, 2),
		window.Icon(solid(1)), window.Icon(solid(2), solid(3)),
	)
	width, height := config.Size()
	minWidth, minHeight := config.MinSize()
	if config.Title() != "b" || width != 2 || height != 3 || minWidth != 2 || minHeight != 2 || len(config.Icon()) != 2 {
		t.Errorf("earlier option won: %q %dx%d %dx%d %d", config.Title(), width, height, minWidth, minHeight, len(config.Icon()))
	}
	if cleared := window.NewConfig(window.Icon(solid(1)), window.Icon()); len(cleared.Icon()) != 0 {
		t.Errorf("Icon() did not clear the icon")
	}
}

func TestIconKeepsItsOwnCopy(t *testing.T) {
	images := []image.Image{solid(1), solid(2)}
	config := window.NewConfig(window.Icon(images...))
	images[0] = solid(9)
	got := config.Icon()
	if got[0] == images[0] {
		t.Errorf("config shares the caller's slice")
	}
	got[1] = solid(8)
	if config.Icon()[1] == got[1] {
		t.Errorf("Icon() returned the config's own slice")
	}
}

func TestAskedListsTheFeaturesSetAwayFromTheirDefault(t *testing.T) {
	cases := []struct {
		name string
		opts []window.Option
		want []window.Feature
	}{
		{"none", nil, nil},
		{"title and size are no features", []window.Option{window.Title("a"), window.Size(1, 1)}, nil},
		{"zero min size is the default", []window.Option{window.MinSize(0, 0)}, nil},
		{"all, in feature order", []window.Option{window.Icon(solid(1)), window.Fullscreen(), window.MinSize(1, 1), window.Resizable()},
			[]window.Feature{window.FeatureResizable, window.FeatureMinSize, window.FeatureFullscreen, window.FeatureIcon}},
		{"cleared icon", []window.Option{window.Icon(solid(1)), window.Icon()}, nil},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := window.NewConfig(testCase.opts...).Asked(); !slices.Equal(got, testCase.want) {
				t.Errorf("Asked = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestFeatureNamesAreTheOptionNames(t *testing.T) {
	want := map[window.Feature]string{
		window.FeatureResizable: "Resizable", window.FeatureMinSize: "MinSize",
		window.FeatureFullscreen: "Fullscreen", window.FeatureIcon: "Icon",
	}
	for feature, name := range want {
		if feature.String() != name {
			t.Errorf("%d is %q, want %q", feature, feature.String(), name)
		}
	}
}
