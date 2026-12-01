status: todo
kind: feature
commit: feat(wgpu): standalone window loop on macOS and X11
scope: renderer/wgpu/window/**,renderer/wgpu/internal/webgpu/**,renderer/wgpu/*_test.go,examples/showcase/**,Makefile,.github/**,CLAUDE.md,.harness/architecture/toolkit.md,.harness/overview.md
not_before: 2026-11-25
depends_on: 015-wgpu-embed-api

# wgpu renderer stage h: window, input, showcase

Goal: Window and surface without CGO: start with X11 (works under XWayland); state the Wayland scope (needs `libwayland-client`, `libxkbcommon`, xdg-shell, decorations, IME, cursor shapes, fractional scale: its own later task). Events become `core.Input` and `render.Key`; the host delivers key repeat (no ticks). Skipped frames keep the previous image. Wire `-renderer=wgpu` in the showcase behind the build tag; the wgpu-only binary builds with `CGO_ENABLED=0` (the showcase itself links ebiten, so the check applies to a wgpu-only main).

## Decisions (user, 2026-11-28)
- macOS is supported: this task delivers a macOS (Cocoa, no CGO) window as well as the X11 one.
- It also does the live surface Outdated/Lost check, moved from `011`, on both.
- From 015 (user, 2026-11-29): the renderer keeps the UI in a layer. The window clears the surface and composites the layer on every frame it presents, through `Begin`/`End(drew)`; add a direct path only if a measured cost asks for it.

## Decisions (user, 2026-11-29)
- Our own window code over libX11 and AppKit through purego (with `purego/objc`), written from the platforms' documentation; nothing is ported. On Linux a test holds its input equal to Ebitengine's.
- The system libraries are approved (see `rules.md`).
- Four commits, each passing the check: `feat(wgpu): bind the surface calls of wgpu-native`; `feat(wgpu): standalone window loop on X11`; `feat(wgpu): standalone window loop on macOS`; `feat(showcase): draw the showcase with wgpu`. The last one removes this task file. Scope widened as the `scope` line says.
- Key repeat: the window reports held durations in ticks and core repeats with the OS timing the application passes (`Sampler.Repeat`); characters the OS repeats are typed. No change to the render contract.
- X11 diagonal resize cursors are the built-in X font shapes.
- Intel Macs are build-only in CI.
- macOS redraws live while the window is resized.
- The showcase's wgpu tolerances are measured and approved by the user before any is committed. Goldens are not regenerated.
- Wayland is task 016z (backlog).
- Found in step 1: configuring the surface of a destroyed X window aborts the process, and the dead surface can still acquire for a few frames. Its capabilities then list no format: the window reads them before every configure and ends `Run` with an error on an empty list. A frame that is not presented after an acquire is followed by a reconfigure (lavapipe times out otherwise).
- Step 2: the window is Vulkan only on Linux; `New` fails without a driver. The test against a real input-method server stays opt-in: no new CI packages.
- Step 2 design changes were confirmed by an Opus review. `Layout` still rounds the logical size up (Ebitengine truncates); at scale 1 they agree. For step 4's parity test: one process per renderer, compare `Down` by `render.Key`, assert scale 1.
- Step 3: the live macOS window tests open real windows, on the user's Mac as in macOS CI.
- Step 3 (user, 2026-11-30): the app menu also has About, Services and Bring All to Front. Cursors keep Ebitengine's look, private `NSCursor` selectors included, with public fallbacks. No ticks during a title-bar drag, an open menu or a held resize edge: compared with Ebitengine in the manual check and fixed only if Ebitengine keeps updating. The manual check runs before the step 3 commit.
- Step 3 design changes were confirmed by an Opus review and a re-review of its fixes. Measured on Metal, fully covered and miniaturized: 59.9 updates a second, 3.6% of one core, no acquire blocked. Another Space is not measured.
- Step 3 was committed and pushed on the user's request (2026-11-30) before the manual check was reported. Known from it: the demo ran on the user's Mac and exited 0. No checklist item is confirmed, and the comparison of ticks during a drag or an open menu is open: both are done with the step 4 showcase, before its commit.

## Decisions (user, 2026-12-01)
- Task 017 adds a neutral `window` package; task 019 makes this window implement it. This task moved to the end of the queue (user, 2026-12-02: renamed from 016; its steps 2 to 4 need the user), so 017 to 021 no longer wait for it.

## Model
Model: window state machine is a table of events to transitions.

## Acceptance
- Test first: event translation tests; showcase runs on both renderers and the sections match within tolerance.
- The repo's check command passes (`make check`, temp HOME/XDG).

## Paused (user, 2026-11-30): state and next steps

Decision (user, 2026-11-30): the branches were unified on the local branch `integrate/wgpu`.
Then (user, 2026-11-30: "continue work and merge to main"): `main` takes the `examples/wgpu-window`
commit and the keycode fix below, and step 4 waits on `integrate/wgpu`.
Then (user, 2026-11-30: "Merge and push", after being told why step 4 was held): step 4 goes to
`main` unfinished, before items 2 to 4. This replaces the earlier rule that it waits for them. The
tolerances are NOT approved by this, and the task stays open.

`make check` with step 4 applied (Linux desktop host, Xvfb) failed in one test of that commit,
`TestWindowInputMatchesEbiten`, at "keycode 93 goes down": Ebitengine reports F24, wgpu no key.
Cause: xkeyboard-config 2.49 (`symbols/inet`) binds `<ZEHA>`, keycode 93, to F24; Ebitengine tells
a key with no known name by its keysym, and the fixed table had no row for 93. Why the check passed
in the container is not verified (no keyboard mapping recorded there).

Decision (user, 2026-11-30): use the keyboard data. Found: a core `MappingNotify` does not always
reach an XKB connection that did not subscribe, so the window subscribes (`XkbSelectEvents`).

Steps 1 to 3 and the X11 lost-connection crash fix are on `main` and passed CI (the example and the
keycode fix have not run in CI). Step 4 is on `main` in a commit marked "unfinished"; the branch `loop/016-wgpu-window` holds an older form of it.

State of that commit: `make check` passed on Linux (`ubuntu:26.04` amd64 container) and `make fmt-check vet deps-check wgpu-test` passed on macOS. CI has not run on it. An Opus review of step 4 asked for changes; the fixes are in the commit, but the implementer was stopped before it reported them, so none of them is confirmed beyond those two runs.

Next, in order:
1. Done (Opus review, read-only, 2026-11-30). Confirmed: the parity test never runs on a real display;
   its summary; the class check; the downscale cause (written down, the run with mipmaps off is not a
   test); the `internal/shell` sandbox; the docs. The software driver test only read back its own
   variable; it now has a process allowed no driver open no window (rated 3 x 3). `New` without a
   Vulkan driver (3 x 7) and its test are on `main`.
2. The user approves the per-shot tolerances (`examples/showcase/internal/wgpubackend`, marked NOT YET APPROVED; no margin, each the larger of Metal and lavapipe; remove the mark when approved). Also to approve: the two difference classes the renderer's scenes do not have (pictures drawn below half size, worst 67, because Ebitengine uses mipmaps; text one step past the floor). Note from the docs of the commit: the edge test is loose for shifted small pictures. Open: keep zero margin, given that only the two measured platforms are known. Keep the parity test (about 2 minutes) in `make test`.
3. CI green on both jobs for `main` (`ubuntu-latest` Mesa and the runner's Metal are unmeasured; CI may need a pull request or a push to `main` to run).
4. The manual macOS check with both wgpu binaries beside Ebitengine:
   `make wgpu-native`; `CGO_ENABLED=0 go run ./examples/showcase/wgpu -wgpu-lib <lib>`; `go run -tags wgpu ./examples/showcase -renderer=wgpu -wgpu-lib <lib>`; `go run ./examples/showcase -renderer=ebiten` (`<lib>` is the absolute path of `.cache/wgpu-native/<version>/darwin-arm64/lib/libwgpu_native.dylib`; copy and paste use the real clipboard).
   Check: title, Dock icon, Retina sharpness; move to a non-Retina display; live resize; minimize and restore; red button and Cmd+Q exit 0; typing, held letter and Backspace repeat, Option+E E gives é, Japanese input method, Cmd+A C V Z (Cmd+A types nothing); cursors on split dividers and resizable dialog corners; scroll direction and speed; F3 overlay; scale control; About, Services, Window menu, Fn+F, middle click, Caps Lock.
   Compare with Ebitengine whether the app keeps updating during a title-bar drag, a held resize edge and an open menu; fix (a run-loop timer, a design change) only if Ebitengine keeps updating. The step 3 demo ran on the user's Mac and exited 0; no item is confirmed.
5. When items 2 to 4 are done, remove this task file and consider a wgpu run line in `README.md` (outside this task's scope).

Not tested anywhere: a real Linux desktop, window manager, XWayland or HiDPI; real Vulkan hardware; linux/arm64; an Intel Mac; a window on another Space.

Known and left, not filed as issues (each scored below 5; filing needs the user's yes): `Close` can block in `wgpuSurfaceRelease` after the X server dies; SIGPIPE can end the process when it dies; a cursor change can still crash if another xcb user reads the loss right after the flush; Xft `*dpi` patterns are not matched; old Greek and Cyrillic keysyms type nothing without an input method; the doc in `renderer/wgpu/embed.go` says a wrong-sized view stretches the UI where it clips; a small difference in input-method duplicate handling; a second window's `Run` started inside a turn drains the shared macOS pool out of order; the class check gives a square-cap stroke wider than about 5 px too little room, so it can fail falsely (1 x 2); the parity summary may differ if one window sees a release a tick later than the other (1 x 2).
