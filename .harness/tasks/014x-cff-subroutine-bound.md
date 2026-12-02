status: blocked
kind: bug
commit: fix(text): bound the work of CFF subroutines
scope: internal/text/**,go.mod,go.sum,.harness/architecture/toolkit.md,Makefile
not_before: 2026-12-02

# A CFF charstring can run without bound

Blocked: backlog (user, 2026-12-02). Unblocked when the user asks for it, or when go-text ships a fix.

Found by the design of 014y (read in go-text v0.3.5, not run): `Machine.Run` in `font/cff/interpreter` limits call depth to 10 (`psCallStackSize`) but has no operation budget. A subroutine that calls the next one K times costs K^10 operations, at 2 bytes per call. A leaf that only returns spins with no allocation: a hang. CFF2 uses the same machine. It is reached by `AppendOutline` and, in a font without `glyf`, by `AppendGlyphs` through `GlyphExtents`, so the shaping path is exposed. It needs a hostile font file that the application loads.

Deterministic figure that stays under the segment cap: fanout 4 at depth 7 gives 4^7 = 16384 `rlineto` segments from a font of about a hundred bytes. Do not commit a hanging row as a test or a fuzz seed: seeds run in plain `go test`.

Decision (user, 2026-12-02): task 014y fixes the `glyf` side only. For CFF the plan is to report upstream with a patch (an operation budget in `Machine.Run`, which also covers CFF2, and a visit budget in the `glyf` recursion), then pin the release that fixes it. Posting the issue is the user's call; check the latest go-text release first. Until it ships, the exposure is recorded in `toolkit.md`.

Rejected in the design: a static bound that counts subroutine calls (refuses real subroutinized fonts); a goroutine with a timeout (go-text cannot be cancelled); an own CFF check (about 300 lines copying go-text, a new fuzz target, and it still misses the shaper's internal calls). Reopen the last one only if upstream does not move.

## Model
Model: unchanged

## Acceptance
- Test first: a font whose subroutines expand exponentially is answered in bounded time (a goroutine with a deadline, never an unbounded run).
- The repo's check command passes (`make check`, temp HOME/XDG).
