//go:build !wgpu

package main

import "testing"

func TestWithoutTheTagWgpuIsNotBuilt(t *testing.T) {
	const want = `renderer "wgpu" not built: build with -tags wgpu`

	_, err := openRenderer("wgpu", "")

	if err == nil || err.Error() != want {
		t.Fatalf("error = %v, want %q", err, want)
	}
}
