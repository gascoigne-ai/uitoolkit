status: todo
kind: bug
commit: fix(core): copy and paste on Windows
scope: core/**,docs/**,.harness/architecture/toolkit.md,CHANGELOG.md,Makefile,.github/workflows/check.yml
not_before: 2026-11-26
depends_on:

# The system clipboard does nothing on Windows

Goal: `core.SystemClipboard` knows only wl-copy, xclip, xsel and pbcopy, so copy and paste fail on Windows. A new dependency needs the user's approval first.

## Decisions (user, 2026-11-27)
- Win32 through stdlib `syscall`; no new dependency.
- Scope is widened to `Makefile` (register the decoder's fuzz target) and `.github/workflows/check.yml` (run the core tests on windows-latest).
- The task closes once the automated checks pass; the manual check on a Windows desktop is run later: copy non-ASCII multi-line text into Notepad and back into an `Area` (no stray `\r`), paste with an image on the clipboard does nothing, an over-1-MiB paste is refused.

## Model
Model: unchanged

## Acceptance
- Test first: the clipboard picks a working tool or API on Windows, and clipboard text is treated as untrusted. It fails for the reported reason before the fix.
- `docs/ui-guidelines.md` stays true.
- The repo's check command passes (`make check`, temp HOME/XDG).
