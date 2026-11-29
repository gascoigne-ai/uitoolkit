status: blocked
kind: bug
commit: fix(text): bound the expansion of composite glyphs
scope: render/text/**,.harness/architecture/toolkit.md,Makefile
not_before: 2026-11-29
depends_on: 014-wgpu-text

# A composite glyph can expand without bound

Blocked: backlog (user, 2026-11-29). Unblocked when the user asks for it.

Bug (read in go-text, not reproduced; frequency 1/10, severity 7/10): a composite `glyf` glyph only blocks cycles on the current path, so a component reused across 20 levels expands exponentially. The cap of `AppendOutline` on segments applies only after the expansion. CFF subroutines may have the same problem. It needs a hostile font file that the application loads.

Goal: First reproduce it with a built font. Then either bound it with a check of our own before go-text expands the glyph (a new parser: it gets a fuzz target) or report it upstream. Look at CFF too.

## Model
Model: unchanged

## Acceptance
- Test first: a font whose composite glyph expands exponentially is answered in bounded time.
- The repo's check command passes (`make check`, temp HOME/XDG).
