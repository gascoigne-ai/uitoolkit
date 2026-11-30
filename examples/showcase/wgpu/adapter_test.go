package main

import (
	"os"
	"runtime"
	"testing"
)

// The Vulkan loader is told which drivers it may load by this variable (loader
// 1.3.234 or later; an older one ignores it). On Linux the tests allow Mesa's
// software driver alone, which the tolerances are measured on: a window takes
// the adapter wgpu-native prefers, which on a host with a GPU is that one.
const (
	driversVariable = "VK_LOADER_DRIVERS_SELECT"
	softwareDriver  = "*lvp*"
)

func TestTheGoldensDrawOnTheSoftwareDriver(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Metal has no software driver")
	}
	if got := os.Getenv(driversVariable); got != softwareDriver {
		t.Errorf("%s = %q, want %q", driversVariable, got, softwareDriver)
	}
}
