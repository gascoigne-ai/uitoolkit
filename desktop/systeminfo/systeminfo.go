// Package systeminfo builds the system report from the Go runtime, the build
// information and the graphics side of the renderer. The graphics side is a
// function you give, so tests and tools need no display; a renderer offers
// one (ebitenrender.ReadGraphics) that works only while its window runs.
package systeminfo

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// Graphics is what the running window system and GPU tell.
type Graphics = render.Graphics

// Info makes the report. The zero value works but reports no graphics.
type Info struct {
	Graphics func() Graphics // nil when there is no window
	Version  string          // the program's version, "" when unknown
}

// Read is the report as it is now.
func (i Info) Read() Report {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	system := Section{Title: "System", Rows: []Row{
		{Label: "OS", Value: runtime.GOOS + "/" + runtime.GOARCH},
		{Label: "CPUs", Value: fmt.Sprint(runtime.NumCPU())},
		{Label: "Go", Value: runtime.Version()},
		{Label: "Memory in use", Value: megabytes(int64(m.Alloc))},
	}}
	if i.Version != "" {
		system.Rows = append([]Row{{Label: "Program", Value: i.Version}}, system.Rows...)
	}
	if i.Graphics == nil {
		return Report{Sections: []Section{system}}
	}
	g := i.Graphics()
	rendering := Section{Title: "Rendering", Rows: []Row{
		{Label: "Renderer", Value: rendererName(g)},
		{Label: "Graphics library", Value: orUnknown(g.Library)},
		{Label: "GPU image memory", Value: imageMemory(g.GPUImageBytes)},
		{Label: "Vsync", Value: onOff(g.Vsync)},
		{Label: "Frames per second", Value: fmt.Sprintf("%.0f", g.FPS)},
		{Label: "Ticks per second", Value: fmt.Sprintf("%.0f", g.TPS)},
	}}
	display := Section{Title: "Display", Rows: []Row{
		{Label: "Monitor", Value: orUnknown(g.Monitor)},
		{Label: "Monitor size", Value: fmt.Sprintf("%d x %d", g.MonitorW, g.MonitorH)},
		{Label: "Device scale", Value: fmt.Sprintf("%.2f", g.DeviceScale)},
		{Label: "Window size", Value: fmt.Sprintf("%d x %d", g.WindowW, g.WindowH)},
	}}
	return Report{Sections: []Section{rendering, display, system}}
}

// rendererName is the renderer and its version as one text.
func rendererName(g Graphics) string {
	return strings.TrimSpace(orUnknown(g.Renderer) + " " + g.RendererVersion)
}

func megabytes(size int64) string { return fmt.Sprintf("%.1f MB", float64(size)/(1<<20)) }

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

func orUnknown(text string) string {
	if text == "" {
		return "unknown"
	}
	return text
}

// imageMemory is the memory images take on the GPU, "unknown" for 0, which is
// what a renderer that does not count it reports.
func imageMemory(size int64) string {
	if size == 0 {
		return "unknown"
	}
	return megabytes(size)
}
