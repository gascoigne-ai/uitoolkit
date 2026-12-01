package window_test

import (
	"go/build"
	"slices"
	"strings"
	"testing"
)

func TestWindowImportsOnlyRender(t *testing.T) {
	allowed := []string{
		"github.com/gascoigne-ai/uitoolkit/render",
		"github.com/gascoigne-ai/uitoolkit/window",
	}
	pkg, err := build.ImportDir(".", 0)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	paths = append(paths, pkg.Imports...)
	paths = append(paths, pkg.TestImports...)
	paths = append(paths, pkg.XTestImports...)
	for _, path := range paths {
		first, _, _ := strings.Cut(path, "/")
		if strings.Contains(first, ".") && !slices.Contains(allowed, path) {
			t.Errorf("window imports %s; it may import only render and the standard library", path)
		}
	}
}
