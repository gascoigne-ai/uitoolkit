// Package webgpu binds the pinned wgpu-native library (../install/wgpu-native.pin)
// through purego, without cgo. A Library is loaded at run time; its methods are
// the calls, on handles that are addresses of C objects. C keeps no Go pointer
// after a call returns (callFrame). The design is in
// .harness/architecture/toolkit.md.
package webgpu
