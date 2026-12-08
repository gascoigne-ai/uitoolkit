status: todo
kind: feature
commit: feat(wgpu): read Win32 window messages and keys
scope: backend/wgpu/window/internal/win32/**,backend/wgpu/window/internal/host/physicalkeys.go,backend/wgpu/window/internal/host/physicalkeys_test.go,backend/wgpu/window/internal/host/win32*.go,backend/wgpu/window/internal/host/testdata/**,backend/wgpu/internal/webgpu/imports_test.go,Makefile,CLAUDE.md,.harness/architecture/toolkit.md
not_before: 2026-12-09

# The pure half of the Windows window: wire records, decoding, key table, translator

Goal: everything of the Win32 window that is not a system call, built and tested on every OS.

## Model
- Package `window/internal/win32` (standard library only; layer table, CLAUDE.md and `TestModuleImportsFollowThePerDirectoryTable` updated; host may import it).
- Wire records (closed set): Key{Scan uint16 (low byte | 0x100 extended), VK uint16, Down, Repeat bool, Time uint32, BeforeRightAlt bool}, Char{Unit uint16}, SysChar, Button{Which, Down}, Wheel{Delta int16, Horizontal bool}, Pointer{X, Y int}, Focus{In}, Size{W, H int, Kind: restored|minimized|maximized}, DPI{Value uint16}, CloseRequest, Destroyed, Modifiers{Bits} (GetKeyState of L/R Shift, Control, Alt, Win, once a poll).
- `decoders map[uint32]func(wParam, lParam uintptr) Event` (sparse ids; read per message). Signed x/y and wheel delta; scan code from lParam bits 16-23 and 24; repeat from bit 30. Fuzz target `FuzzDecode` (messages can be posted by any process).
- `Spec{Title; Width, Height, MinWidth, MinHeight (logical); Resizable, Fullscreen bool; Icon []image.Image}` and a style table: resizable WS_OVERLAPPEDWINDOW; fixed WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX; fullscreen WS_POPUP.
- Icon: image to 32-bpp top-down BGRA, straight alpha; sides 1 to 1024; choice of image for a wanted side (smallest at least that side, else the largest).
- Waitable-timer due time from a deadline (negative 100 ns units, at least 1).
- Struct mirrors (MSG, WNDCLASSEXW, RECT, POINT, MINMAXINFO, ICONINFO, BITMAPV5HEADER, INPUT) held to the x64 sizes in Microsoft's docs.
- host: `physicalKeys` gets a `windows` column (uint16 scan code, 0x1xx for E0-prefixed, 0 none); `windowsKeys [512]render.Key` built from it (lookup per key message; rejected: a table by VK, which moves with the layout; revisit: an E1-prefixed key other than Pause). Fixture `testdata/scan-codes.txt` transcribed from Microsoft's "Keyboard Input" scan-code table, its URL in the header; a test holds the column to it. NumLock 0x145 vs Pause 0x45 as the doc says (CI checks it in 021d).
- `win32Translator`, modeled on `cocoaTranslator`: key via `windowsKeys`; Repeat changes no hold; VK_PROCESSKEY (0xE5) downs are no press; LControl down flagged BeforeRightAlt is dropped (AltGr); PrintScreen up with no down is a tap; Modifiers reconcile releases what the system says is up (both-Shift release, Win+L); Char units joined into runes with surrogate pairing, lone surrogates dropped, typed when unicode.IsPrint (so AltGr letters type and Ctrl+letter does not); SysChar never types; wheel dy = Delta/120, horizontal dx = -Delta/120; Size minimized -> phase unmapped and no size, restored/maximized -> mapped + resizeEvent; DPI -> resizeEvent with scale DPI/96; CloseRequest -> closeRequested; Destroyed -> failureEvent.

## Steps
- Tests first, each failing before: decode table, styles, icon bytes and choice, due time, sizes, key table vs fixture, every translator rule above (table-driven, named cases).
- Docs: toolkit.md: the win32 package, the new data-table rows, input rules on Windows and where they differ from X11; Makefile FUZZ_TARGETS.

## Acceptance
- `make check` passes; the package builds on Linux, macOS and Windows (cross vet).
