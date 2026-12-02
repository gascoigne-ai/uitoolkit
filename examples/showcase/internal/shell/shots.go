package shell

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/desktop/systeminfo"
	"github.com/gascoigne-ai/uitoolkit/examples/showcase/sections"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// goldenTicks are the ticks run after a pose: one more than the tooltip
// delay, so a posed hover has shown its tooltip.
const goldenTicks = 31

// Shot is one golden screenshot.
type Shot struct {
	Name, Section   string
	Pose            sections.Pose
	Theme, Contrast string
	DisplayScale    float64 // the display's scale factor
}

// Shots is every section, in each of its poses, in the dark theme at scale 1,
// and the theme variants and one scale-2 shot.
func Shots() []Shot {
	var shots []Shot
	for _, section := range sections.Sections {
		poses := section.Poses
		if len(poses) == 0 {
			poses = []sections.Pose{{}}
		}
		for _, pose := range poses {
			name := section.ID
			if pose.Name != "" {
				name += "-" + pose.Name
			}
			shots = append(shots, Shot{name, section.ID, pose, "dark", "normal", 1})
		}
	}
	if len(shots) == 0 {
		return nil
	}
	return append(shots,
		Shot{"theming-light", "theming", sections.Pose{}, "light", "normal", 1},
		Shot{"theming-high-contrast", "theming", sections.Pose{}, "dark", "high", 1},
		Shot{"typography-2x", "typography", sections.Pose{}, "dark", "normal", 2},
	)
}

// shotHost is what the System page is told in a shot: two renderers and a
// report with fixed values, so that the golden is the same on every machine.
var shotHost = sections.Host{
	Renderers: []sections.RendererChoice{{Name: "ebiten"}, {Name: "wgpu"}},
	ReadSystem: func() systeminfo.Report {
		return systeminfo.Report{Sections: []systeminfo.Section{
			{Title: "Rendering", Rows: []systeminfo.Row{
				{Label: "Renderer", Value: "Ebitengine v2.10.5"}, {Label: "Graphics library", Value: "OpenGL"},
				{Label: "Vsync", Value: "on"}, {Label: "GPU", Value: "unknown"},
			}},
			{Title: "System", Rows: []systeminfo.Row{{Label: "OS", Value: "linux/amd64"}, {Label: "CPUs", Value: "8"}}},
			{Title: "Desktop", Rows: []systeminfo.Row{
				{Label: "Key repeat delay", Value: "500ms"}, {Label: "Key repeat interval", Value: "30ms"},
				{Label: "Display scale", Value: "1.00"},
			}},
		}}
	},
	OnSwitch: func(int) {},
}

type memoryClipboard struct{ text string }

func (c *memoryClipboard) Read() (string, error)   { return c.text, nil }
func (c *memoryClipboard) Write(text string) error { c.text = text; return nil }

// Render draws the shot on an offscreen of the backend, with everything that
// moves pinned: the clocks, the pointer and the number of ticks.
func (taken Shot) Render(opened Backend) (*image.RGBA, error) {
	index := slices.IndexFunc(sections.Sections, func(one sections.Section) bool { return one.ID == taken.Section })
	if index < 0 {
		return nil, fmt.Errorf("no section %q", taken.Section)
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	clock := func() time.Time { return at }
	showcase := sections.New(clock)
	showcase.SetHost(shotHost)
	showcase.SetThemeID(taken.Theme)
	showcase.SetContrast(taken.Contrast)
	ctx, err := core.NewCtx(showcase.Theme(), opened.Device)
	if err != nil {
		return nil, err
	}
	ctx.Now, ctx.HostOS, ctx.Clipboard = clock, "linux", &memoryClipboard{}
	pointer := sections.OffCanvas
	window := newHost(showcase, ctx, func() render.InputState {
		return render.InputState{X: int(float64(pointer.X) * ctx.Scale), Y: int(float64(pointer.Y) * ctx.Scale), TPS: 60}
	})
	window.sampler = core.Sampler{Now: clock, HostOS: "linux"}
	showcase.Select(ctx, index)
	width, height := window.Layout(WindowW, WindowH, taken.DisplayScale)
	screen := opened.Device.NewOffscreen(width, height)
	defer screen.Release()
	tick := func() error {
		if err := window.Update(); err != nil {
			return err
		}
		screen.Clear()
		// The screen is blank again, so what was drawn last is not on it.
		window.diff.forget()
		if !window.Draw(screen) {
			return errors.New("the host drew nothing")
		}
		return nil
	}
	if err := tick(); err != nil {
		return nil, err
	}
	if taken.Pose.Apply != nil {
		pointer = taken.Pose.Apply(showcase, ctx)
	}
	for range goldenTicks {
		if err := tick(); err != nil {
			return nil, err
		}
	}
	return screen.ReadPixels(), nil
}

// ReadPNG reads a picture, such as a golden.
func ReadPNG(path string) (*image.RGBA, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	decoded, err := png.Decode(file)
	if err != nil {
		return nil, err
	}
	picture := image.NewRGBA(decoded.Bounds())
	draw.Draw(picture, picture.Bounds(), decoded, decoded.Bounds().Min, draw.Src)
	return picture, nil
}

// WritePNG writes a picture, making the directory of path.
func WritePNG(path string, picture image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(png.Encode(file, picture), file.Close())
}
