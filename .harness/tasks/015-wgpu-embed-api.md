status: todo
kind: feature
commit: feat(wgpu): embedding API for another wgpu program
scope: renderer/wgpu/**,examples/wgpu-embed/**,examples/go.mod,examples/go.sum,.harness/architecture/toolkit.md,.harness/overview.md,.harness/rules.md,CLAUDE.md,Makefile,go.work
not_before: 2026-11-25
depends_on: 014-wgpu-text

# New/Resize/Begin/End on a caller-owned device

Goal: `New(device, queue, format, opts)`, `Resize(w, h, scale)`, `Begin(encoder, view)`, `End()`. The renderer never creates a window or presents. Handles are only valid inside the same loaded wgpu-native library and version: the embedder passes the library path or handle and a version check is made; Dawn is unsupported (written in the doc). `Host.Draw` returning "did not draw" tells the host to keep the previous frame. `examples/wgpu-embed`: a spinning triangle with the toolkit UI drawn over it in the host render pass.

## Decisions (user, 2026-11-29)
- The host passes its command encoder and view; the renderer adds its own passes after the host's, loading its content; the host submits.
- `examples/wgpu-embed` has its own small purego binding: purego is approved as a direct dependency of examples. It is headless until 016.
- `Resize(width, height)`: no scale.
- The renderer keeps the UI in its own layer and composites it over the host content every frame, drawn or not.
- `End(drew bool)` takes what `Host.Draw` returned. A drawn frame replaces the layer (cleared first); partial repaints are not supported.
- The constructor is `NewDevice` (replaces `New` in the title and goal).
- Scope widened as the `scope` line says.
- `End` reports a bad view: every composited frame first submits a trial pass on it that draws nothing; a refused one is released unsubmitted (about 1 KB is kept per refusal, documented). A never-submitted command buffer is not an option on this wgpu-native: about 2047 of them lose a Metal device.
- The Internal error scope is not pushed: this wgpu-native aborts on it.

## Model
Model: renderer holds no surface; frame state is valid only between `Begin` and `End`.

## Acceptance
- Test first: offscreen embed test renders UI over a cleared host texture and matches the golden.
- The repo's check command passes (`make check`, temp HOME/XDG).
