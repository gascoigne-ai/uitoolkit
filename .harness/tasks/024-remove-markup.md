status: blocked
kind: chore
commit: refactor(markup): remove the template package
scope: markup/**,core/**,theming/**,view/**,widget/**,window/doc.go,doc.go,README.md,CHANGELOG.md,docs/**,CLAUDE.md,Makefile,.harness/overview.md,.harness/architecture.md,.harness/architecture/toolkit.md,.harness/style.md
depends_on: 023-showcase-go-only

# Remove the markup package and its rules

Goal: the user decided (2026-12-10) to drop HTML-style templates. Views are the typed Go DSL only.

## Blocked: waits for gascoigne-workshop
Start only after gascoigne-workshop task 232 has merged, so the workshop no longer imports `markup` and any gap its port finds is fixed in `view` or `widget` first. Unblock: the user sets `status: todo`.

## Decisions (user, 2026-12-10)
- `markup` is deleted (breaking; the root module is tagged `v0.0.2` after this task).
- `Sizes.Scope()` is renamed to `Sizes.Named() map[string]int`: the names are the theme-file keys, and "Scope" means nothing without templates (API rule 5).
- Tests of the removed API go with it.

## Design (Opus, 2026-12-10)
- Delete `markup/` (25 files). After 023 no Go file outside it imports it (check `git grep uitoolkit/markup`).
- `Makefile`: drop `./markup:FuzzParse` from `FUZZ_TARGETS`.
- `core/ctx.go`: delete `Ctx.SizesScope` and the `sizeScope` type and field (a template-only memo). Delete `core/sizes_scope_test.go` and `TestSizesScopeNames` in `core/sizes_ctx_test.go`.
- `core/sizes.go`: rename `Sizes.Scope` to `Sizes.Named`; switch its callers (`theming/metrics_test.go`, `theming/fuzz_test.go`, `core/metrics_test.go`). `sizeRule.name` stays: theme files pin sizes by it. The docs at sizes.go:13,131 and metrics.go:57 say "theme files", not "templates".
- Go doc comments: remove every "template attribute", "a template writes …" and "markup" clause in `view` (options_sized.go, options_size.go, options_look.go, options_events.go, el.go, dump.go: Dump compares two Go trees), `widget` (button, code, resizable, slider, split, scroll), `theming/metrics.go`, `window/doc.go`, `doc.go` (lines 5-6, 20) and test comments (`view/{custom,dump,flex,sized_options,view}_test.go`, `widget/codewrap_test.go`). Comments only; no test logic changes.
- `CLAUDE.md`: line 3 and the layer line drop `markup`. Rule 7 loses "(`markup.Must`)" and says there are no `Must` forms. Delete rule 9; renumber 10 to 9 and 11 to 10. New rule 9 drops "and its row in the template tables where rule 9 applies"; new rule 10 drops markup. Update citations of the old numbers (`git grep -n 'rule 9\|rule 10\|rule 11'`).
- `.harness/overview.md` (19, 31-32 Mermaid, 47, 53, 55), `.harness/architecture.md:7`, `.harness/style.md:27` (drop "Go and markup agree"), `.harness/architecture/toolkit.md` (7, 46, 1050-1076; the section "Toolkit: API and templates" at 1215-1260 becomes "Toolkit: API"; 1389-1391, the two forms). If the reason the tree is rebuilt every frame lives only in the markup doc, move it into the `view` package doc.
- `README.md:3,40`, `docs/getting-started.md:11`, `docs/layout.md:9,23-24,34` (Mermaid), `docs/ui-guidelines.md:247`.
- `CHANGELOG.md` Unreleased: `Breaking: package markup is removed; write views with view and widget (the showcase shows every element in Go).`, `Breaking: core.Ctx.SizesScope is removed.` and `Breaking: core.Sizes.Scope is renamed Sizes.Named.` Older entries stay.
- Every edited Mermaid block passes `mermaid.parse` (code-style.md).

Model: unchanged (removal and a rename; `Sizes` fields untouched).

## After this task (the user's step)
Tag the root module `v0.0.2` and push; `backend/ebiten` and `backend/wgpu` keep v0.0.1. Then unblock gascoigne-workshop task 233.

## Acceptance
- `git grep -n -i -E 'markup|SizesScope|Sizes\.Scope' -- ':!CHANGELOG.md' ':!.harness/tasks' ':!.harness/common'` is empty; CHANGELOG has the new lines.
- `GOWORK=off go build ./...` passes and `go list ./...` shows no `markup`.
- Showcase goldens and `sections/testdata/dump` unchanged by this task (`git diff --exit-code` on them).
- `xvfb-run -a make check` passes with a temp `HOME` and `XDG_*`.
