module github.com/gascoigne-ai/uitoolkit/renderer/wgpu

go 1.27.4

require (
	github.com/ebitengine/purego v0.11.0
	github.com/gascoigne-ai/uitoolkit v0.0.0-00010101000000-000000000000
	golang.org/x/image v0.45.0
)

require (
	github.com/go-text/typesetting v0.3.5 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

// The toolkit has no tag yet, so the zero pseudo-version is the directory above;
// `GOWORK=off go mod tidy -diff` (make deps-check) resolves it through this
// line. The first release names a real tag here and drops it.
replace github.com/gascoigne-ai/uitoolkit v0.0.0-00010101000000-000000000000 => ../..
