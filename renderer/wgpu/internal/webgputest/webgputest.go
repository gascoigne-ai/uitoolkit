// Package webgputest is what the tests of the renderer that run wgpu-native
// share: a sandbox for the user directories, the library named by the
// environment and a device on the adapter the tests run on.
// internal/webgpu keeps its own copy: its in-package tests could not import
// this package without a cycle.
package webgputest

import (
	"errors"
	"os"
	"path/filepath"
	"time"
)

const (
	// LibraryVariable names the shared library the tests load; empty means the
	// platform's search path.
	LibraryVariable = "UITOOLKIT_WGPU_LIB"
	// NoDownloadVariable set to 1 keeps the wgpu window and the renderer from
	// downloading wgpu-native; Sandbox sets it, so no test touches the network.
	NoDownloadVariable = "UITOOLKIT_WGPU_NO_DOWNLOAD"
	// RequiredVariable set to 1 turns a missing library from a skip into a
	// failure, and demands a build without cgo and, on Linux, a software
	// adapter.
	RequiredVariable = "UITOOLKIT_WGPU_REQUIRED"
	// Timeout bounds every wait on the GPU. It is long because the software
	// adapter under emulation is slow.
	Timeout = 2 * time.Minute
)

// Sandbox makes a directory whose name starts with prefix and points HOME and
// the XDG home directories into it, so no test reads or writes the user's own
// files, and turns the download of wgpu-native off. The returned function removes it.
func Sandbox(prefix string) (remove func() error, err error) {
	root, err := os.MkdirTemp("", prefix)
	if err != nil {
		return nil, err
	}
	for name, dir := range map[string]string{
		"HOME":            "home",
		"XDG_CONFIG_HOME": "config",
		"XDG_DATA_HOME":   "data",
		"XDG_CACHE_HOME":  "cache",
	} {
		path := filepath.Join(root, dir)
		if err := errors.Join(os.MkdirAll(path, 0o700), os.Setenv(name, path)); err != nil {
			return nil, errors.Join(err, os.RemoveAll(root))
		}
	}
	if err := os.Setenv(NoDownloadVariable, "1"); err != nil {
		return nil, errors.Join(err, os.RemoveAll(root))
	}
	return func() error { return os.RemoveAll(root) }, nil
}
