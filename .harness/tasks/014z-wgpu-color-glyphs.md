status: blocked
kind: feature
commit: feat(wgpu): color glyphs
scope: backend/wgpu/**,internal/text/**,.harness/architecture/toolkit.md
not_before: 2026-11-29
depends_on: 014-wgpu-text

# wgpu renderer: color glyphs

Blocked: backlog (user, 2026-11-29). Unblocked when the user asks for color glyphs.

Goal: The Ebitengine renderer draws bitmap, SVG and COLRv0 glyphs in color; the wgpu renderer draws outlines only, in the text color, so such glyphs are monochrome or missing. This needs RGBA atlas pages and bitmap and COLRv0 decoding. SVG glyphs would need a dependency that is not approved: ask first.

## Model
Model: a color glyph is a second kind of atlas page; the design settles it.

## Acceptance
- Test first: a color font draws in color as the reference draws it.
- The repo's check command passes (`make check`, temp HOME/XDG).
