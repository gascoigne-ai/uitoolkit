package wgpuwindow

import (
	"strconv"
	"strings"
)

// The bounds of the scale read from the resources of an X server, which anyone
// connected to it can write: what is outside them counts as not set.
const (
	// baseDPI is the Xft.dpi of scale 1.
	baseDPI  = 96
	minScale = 0.25
	maxScale = 10
	// maxResources is how much of the resource string is read.
	maxResources = 1 << 20
)

// scaleOfResources is the device scale factor the resource string of an X
// server asks for: Xft.dpi / 96, and 1 when there is none that makes sense. The
// string is what xrdb writes, a "name: value" line for each resource, a later
// one winning. Only the name Xft.dpi is read, not a pattern such as *dpi, which
// Ebitengine, asking the resource database of Xlib, would match too. The value
// is read as Ebitengine reads it, so one with space after it is not a number.
func scaleOfResources(resources string) float64 {
	resources = resources[:min(len(resources), maxResources)]
	value := ""
	for line := range strings.Lines(resources) {
		name, rest, found := strings.Cut(strings.TrimSuffix(line, "\n"), ":")
		if found && strings.Trim(name, " \t") == "Xft.dpi" {
			value = strings.TrimLeft(rest, " \t")
		}
	}
	dpi, err := strconv.ParseFloat(value, 32)
	scale := float64(float32(dpi) / baseDPI)
	// The comparisons are false for NaN.
	if err != nil || !(scale >= minScale && scale <= maxScale) {
		return 1
	}
	return scale
}
