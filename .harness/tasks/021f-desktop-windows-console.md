status: todo
kind: bug
commit: fix(desktop): no console windows and UTF-8 paths on Windows
scope: desktop/keyrepeat/**,desktop/filedialog/**,.github/workflows/check.yml,.harness/architecture/toolkit.md
not_before: 2026-12-09

# Child programs of a GUI build flash consoles; the dialog mangles non-ASCII paths

Bugs (rated): `keyrepeat` runs reg.exe at start and `filedialog` runs powershell per dialog; from a `-H=windowsgui` exe each opens a console window (8 x 3). The dialog script writes the path through [Console]::Out in the OEM code page, so a path such as C:\Users\Łukasz\... comes back wrong (5 x 7).

Model: unchanged

## Steps
- Regression tests first (Windows-only files, run in CI's existing windows `build` job, extended from `go test ./core/...` to `./core/... ./desktop/...`): the command each package builds carries CREATE_NO_WINDOW (0x08000000) and HideWindow; the script's first statement, run by powershell with `[Console]::Out.Write('Ł')` appended, yields the UTF-8 bytes C5 81. A Linux test asserts the script starts with the encoding statement.
- Fix: `hide_windows.go` and `hide_other.go` in each package (SysProcAttr; a no-op elsewhere); first line of winScript `[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)`.
- Comment above each regression test says what went wrong.
- Docs: toolkit.md desktop notes.

## Acceptance
- Tests fail before and pass after (CI for the Windows ones, after the user's push); `make check` passes.
