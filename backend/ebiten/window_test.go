package ebitenrender

import (
	"errors"
	"image"
	"image/color"
	"reflect"
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/window"
	"github.com/hajimehoshi/ebiten/v2"
)

const testTickCap = 10

// fakeEngine records the settings and plays the game's Update until it ends,
// as Ebitengine does, with Termination turned into nil.
type fakeEngine struct {
	applied []windowSettings
	runs    int
}

func (fake *fakeEngine) apply(settings windowSettings) { fake.applied = append(fake.applied, settings) }

func (fake *fakeEngine) run(game ebiten.Game) error {
	fake.runs++
	for range testTickCap {
		err := game.Update()
		if errors.Is(err, ebiten.Termination) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return errors.New("fake engine: the game did not end within the tick cap")
}

func newTestWindow(config window.Config, goos string) (*Window, *fakeEngine) {
	fake := &fakeEngine{}
	win := NewWindow(config)
	win.engine = fake
	win.goos = goos
	return win, fake
}

// closeInUpdate closes win in its n-th Update.
func closeInUpdate(win *Window, host *fakeHost, tick int) *fakeHost {
	return host.withUpdate(func() error {
		if host.updates == tick {
			win.Close()
		}
		return nil
	})
}

func (host *fakeHost) withUpdate(hook func() error) *fakeHost {
	host.afterUpdate = hook
	return host
}

func icon() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	return img
}

func TestEachWindowOptionReachesItsEbitengineSetting(t *testing.T) {
	picture := icon()
	defaults := windowSettings{
		width: 640, height: 480, minWidth: -1, minHeight: -1, maxWidth: -1, maxHeight: -1,
		resizing: ebiten.WindowResizingModeDisabled,
	}
	with := func(change func(*windowSettings)) windowSettings {
		settings := defaults
		change(&settings)
		return settings
	}
	cases := []struct {
		name string
		opts []window.Option
		want windowSettings
	}{
		{"defaults", nil, defaults},
		{"Title", []window.Option{window.Title("hello")}, with(func(s *windowSettings) { s.title = "hello" })},
		{"Size", []window.Option{window.Size(800, 600)}, with(func(s *windowSettings) { s.width, s.height = 800, 600 })},
		{"MinSize", []window.Option{window.MinSize(100, 50)}, with(func(s *windowSettings) { s.minWidth, s.minHeight = 100, 50 })},
		{"MinSize one side", []window.Option{window.MinSize(100, 0)}, with(func(s *windowSettings) { s.minWidth = 100 })},
		{"Resizable", []window.Option{window.Resizable()}, with(func(s *windowSettings) { s.resizing = ebiten.WindowResizingModeEnabled })},
		{"Fullscreen", []window.Option{window.Fullscreen()}, with(func(s *windowSettings) { s.fullscreen = true })},
		{"Icon", []window.Option{window.Icon(picture)}, with(func(s *windowSettings) { s.icon = []image.Image{picture} })},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			win, fake := newTestWindow(window.NewConfig(testCase.opts...), "linux")
			host := closeInUpdate(win, &fakeHost{}, 1)
			if err := win.Run(host); err != nil {
				t.Fatalf("Run = %v", err)
			}
			if len(fake.applied) != 1 || !reflect.DeepEqual(fake.applied[0], testCase.want) {
				t.Errorf("applied %+v, want [%+v]", fake.applied, testCase.want)
			}
		})
	}
}

func TestRunRefusesABadSizeBeforeApplyingAnything(t *testing.T) {
	win, fake := newTestWindow(window.NewConfig(window.Size(0, 10)), "linux")
	err := win.Run(&fakeHost{})
	if err == nil || errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("Run = %v, want a plain error for the size", err)
	}
	if len(fake.applied) != 0 || fake.runs != 0 {
		t.Errorf("applied %d, ran %d times, want nothing", len(fake.applied), fake.runs)
	}
}

func TestEbitengineFeaturesByOS(t *testing.T) {
	all := []window.Feature{window.FeatureResizable, window.FeatureMinSize, window.FeatureFullscreen, window.FeatureIcon}
	noIcon := all[:3]
	cases := []struct {
		goos string
		want []window.Feature
	}{
		{"linux", all}, {"freebsd", all}, {"netbsd", all}, {"openbsd", all}, {"windows", all},
		{"darwin", noIcon},
		{"plan9", nil},
	}
	for _, testCase := range cases {
		t.Run(testCase.goos, func(t *testing.T) {
			got := featuresByOS[testCase.goos]
			if !slices.Equal(got, testCase.want) {
				t.Errorf("features = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestIconOnDarwinIsUnsupported(t *testing.T) {
	win, fake := newTestWindow(window.NewConfig(window.Icon(icon())), "darwin")
	err := win.Run(&fakeHost{})
	var unsupported *window.UnsupportedError
	if !errors.As(err, &unsupported) || unsupported.Feature != window.FeatureIcon {
		t.Fatalf("Run = %v, want *UnsupportedError for Icon", err)
	}
	if !errors.Is(err, errors.ErrUnsupported) {
		t.Errorf("%v is not ErrUnsupported", err)
	}
	if len(fake.applied) != 0 || fake.runs != 0 {
		t.Errorf("applied %d, ran %d times, want nothing", len(fake.applied), fake.runs)
	}
}

func TestCloseInsideRunEndsRunWithNil(t *testing.T) {
	win, fake := newTestWindow(window.NewConfig(), "linux")
	host := closeInUpdate(win, &fakeHost{}, 3)
	if err := win.Run(host); err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}
	if host.updates != 3 || fake.runs != 1 {
		t.Errorf("host updated %d times, engine ran %d, want 3 and 1", host.updates, fake.runs)
	}
}

func TestHostErrorEndsRun(t *testing.T) {
	broken := errors.New("broken")
	win, _ := newTestWindow(window.NewConfig(), "linux")
	host := &fakeHost{updateErr: broken}
	if err := win.Run(host); !errors.Is(err, broken) {
		t.Errorf("Run = %v, want %v", err, broken)
	}
}

func TestWindowPhaseTransitions(t *testing.T) {
	t.Run("Run twice is an error", func(t *testing.T) {
		win, fake := newTestWindow(window.NewConfig(), "linux")
		if err := win.Run(closeInUpdate(win, &fakeHost{}, 1)); err != nil {
			t.Fatalf("first Run = %v", err)
		}
		if err := win.Run(&fakeHost{}); err == nil {
			t.Errorf("second Run succeeded")
		}
		if fake.runs != 1 || len(fake.applied) != 1 {
			t.Errorf("engine ran %d times, applied %d, want 1 and 1", fake.runs, len(fake.applied))
		}
	})
	t.Run("Close before Run makes Run an error", func(t *testing.T) {
		win, fake := newTestWindow(window.NewConfig(), "linux")
		win.Close()
		if err := win.Run(&fakeHost{}); err == nil {
			t.Errorf("Run after Close succeeded")
		}
		if fake.runs != 0 || len(fake.applied) != 0 {
			t.Errorf("engine ran %d times, applied %d, want nothing", fake.runs, len(fake.applied))
		}
	})
	t.Run("Close twice and after Run do nothing", func(t *testing.T) {
		win, _ := newTestWindow(window.NewConfig(), "linux")
		if err := win.Run(closeInUpdate(win, &fakeHost{}, 1)); err != nil {
			t.Fatalf("Run = %v", err)
		}
		win.Close()
		win.Close()
		if win.phase != phaseRan {
			t.Errorf("phase = %v after Close, want ran", win.phase)
		}
	})
	t.Run("a failed Check leaves the window new", func(t *testing.T) {
		win, _ := newTestWindow(window.NewConfig(window.Icon(icon())), "darwin")
		if err := win.Run(&fakeHost{}); err == nil {
			t.Fatal("no error")
		}
		if win.phase != phaseNew {
			t.Errorf("phase = %v, want new", win.phase)
		}
	})
}
