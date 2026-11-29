package wgpurender

import (
	"fmt"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// program is the shader a pipeline runs.
type program uint8

const (
	// programGeometry covers shapes by their own geometry
	// (shaders/geometry.wgsl).
	programGeometry program = iota
	// programPicture samples one texture (shaders/pictures.wgsl).
	programPicture
)

// pipelineKey is what a render pipeline depends on: its program, the format and
// sample count of the color target, and the format of the depth attachment, zero
// for none.
type pipelineKey struct {
	program program
	format  webgpu.TextureFormat
	samples uint32
	depth   webgpu.TextureFormat
}

// pipelineCache makes one pipeline for each key and drops none: a program uses
// the offscreen's key and its host's few.
type pipelineCache map[pipelineKey]webgpu.RenderPipeline

func (cache pipelineCache) get(port gpu, key pipelineKey) (webgpu.RenderPipeline, error) {
	if made, ok := cache[key]; ok {
		return made, nil
	}
	made, err := port.pipeline(key)
	if err != nil {
		return 0, fmt.Errorf("pipeline %+v: %w", key, err)
	}
	cache[key] = made
	return made, nil
}
