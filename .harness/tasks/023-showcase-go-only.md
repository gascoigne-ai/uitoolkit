status: todo
kind: chore
commit: refactor(showcase): build every section with the Go DSL only
scope: examples/showcase/**,internal/wgpubackend/**

# Showcase: drop the markup form and the Form control

Goal: the `markup` package is being removed (user, 2026-12-10: HTML-style templates are dropped; every view is the typed Go DSL of `view` and `widget`). The showcase builds each section, dialog, toast and menu twice, in Go and from a template, and a "Form" control switches between them. Every Go form exists already, so this task deletes the markup forms. It is step 1 of 2; task 024 deletes `markup`.

## Decisions (user, 2026-12-10)
- Templates are dropped; views are the existing Go DSL.
- The goldens are regenerated: removing the Form chips changes the top bar of all 19 goldens in `examples/showcase/testdata/golden`.
- Deleting the two-form tests is part of dropping markup.

## Design (Opus, 2026-12-10)
- `sections.go`: delete `Section.Markup`, the `Form` type, `Forms`, `fill` and the markup import. `Sections` rows keep `Go`; rename the field `Build` only if nothing outside the package reads it, else keep `Go`.
- `showcase.go`: delete `Showcase.Form` and `SetForm`; rewrite the package doc (lines 5-12) without the two forms. Do the same for the doc at `main.go:2`.
- `frame.go`: `SectionView` calls the section's Go builder; `layers` calls `dialogViews[s.dialog].Go`, `toastsGo` and `menuGo`; drop the "Form" caption and chips from `topBar` (lines 110, 117, 158-162).
- Each section file (`buttons`, `text`, `toggles`, `lists`, `layout`, `overlays` (2), `code`, `images`, `typography`, `theming`, `system`, `dialogs` (4)): delete the `xxxMarkup` builder, its `markup.Must` var and its `…Source` const. `dialogView` keeps only `Go` (or becomes a `builder`). Comments that say "in both forms" or "markup has no element for" lose that clause.
- Tests: delete `TestGoAndMarkupFormsDumpAlike`, `TestGoAndMarkupLayersDumpAlike` and `slotGaps` (`dump_test.go`), `TestSystemPageFormsDumpAlike` (`system_test.go`) and the `Markup == nil` check (`sections_test.go`). Loops over `Forms` (`content_test`, `looks_test`, `additions_test`, `caret_test`) run the one form; subtests keep their names minus the `/go` suffix. No assertion is loosened.
- Goldens: regenerate in a CI-like container. The report includes a check that every changed pixel lies in the top bar band (y < `core.DefaultSizes().Toolbar`, twice that for `typography-2x`), and each new PNG is looked at.
- wgpu: the per-shot tolerances in `internal/wgpubackend` are measured against the new goldens. Report the new values to the user for approval (task 022 item 2 is not yet approved either); do not mark them approved.

Model: unchanged

## Acceptance
- `sections/testdata/dump/*.txt` byte-identical (`git diff --exit-code -- examples/showcase/sections/testdata`).
- Golden changes only in the top bar band, shown by the check in the report.
- `git grep -n -i markup -- examples/showcase` is empty.
- `xvfb-run -a make check` passes with a temp `HOME` and `XDG_*`.
