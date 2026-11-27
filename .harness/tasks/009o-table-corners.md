status: todo
kind: bug
commit: fix(widget): keep table fills inside its rounded outline
scope: widget/**,examples/showcase/**,docs/**,.harness/architecture/toolkit.md,view/runtime.go,view/overlay.go,view/*_test.go
not_before: 2026-11-26
depends_on:

# Table header and last row fill square corners over the rounded outline

Goal: The header (`Bg(Panel)`) and a selected, hovered or zebra last row are square fills inside the table's radius 6 outline.

## Decisions (user, 2026-11-27)
- The hovered last row is fixed too: the scope is widened to `view`'s hover fill, so it follows the rounded corners.
- The stale Row/Col measuring entry under Known limitations is removed here.
- The `lists` golden and dump are updated in a Linux environment matching CI and committed; only `lists` may change.

## Model
Model: unchanged

## Acceptance
- Test first: the header and last row fills follow the table's corner radius. It fails for the reported reason before the fix.
- `docs/ui-guidelines.md` stays true.
- The repo's check command passes (`make check`, temp HOME/XDG).
