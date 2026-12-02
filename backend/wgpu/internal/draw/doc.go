// Package draw is the machinery of the wgpu renderer: the canvas that records
// instances, the frame that encodes them, the pipelines, the glyph atlas and the
// path masks, and the UI layer of a frame laid over a host's view. The public
// package wgpurender is its facade: it holds the types a host names and the
// checks of its input that need no device, and forwards the rest here, so that
// what a host sees stays small while the machinery changes.
package draw
