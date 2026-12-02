package webgpu

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	puregoModule   = "github.com/ebitengine/purego"
	ownModule      = "github.com/gascoigne-ai/uitoolkit/backend/wgpu"
	bindings       = ownModule + "/internal/webgpu"
	installer      = ownModule + "/internal/install"
	testHelpers    = ownModule + "/internal/webgputest"
	renderModule   = "github.com/gascoigne-ai/uitoolkit/render"
	internalModule = "github.com/gascoigne-ai/uitoolkit/internal"
	windowModule   = "github.com/gascoigne-ai/uitoolkit/window"
	pathMasks      = ownModule + "/internal/pathmask"
	vectorRaster   = "golang.org/x/image/vector"
	fixedPoint     = "golang.org/x/image/math/fixed"
	glyphMasks     = ownModule + "/internal/glyphmask"
	goFonts        = "golang.org/x/image/font/gofont/"
	xlib           = ownModule + "/window/internal/x11"
	xTest          = ownModule + "/window/internal/x11test"
	appKit         = ownModule + "/window/internal/cocoa"
	appKitTest     = ownModule + "/window/internal/cocoatest"
	objcRuntime    = puregoModule + "/objc"
)

// importRule is what the files of one directory may import beside the standard
// library: code lists every file's imports, tests what a _test.go file may add.
type importRule struct {
	code  []string
	tests []string
}

// importRules has one row for each directory of the module that holds Go files,
// by its path from the module root.
var importRules = map[string]importRule{
	".": {
		code:  []string{bindings, installer, ownModule + "/internal/draw", renderModule, internalModule + "/text"},
		tests: []string{testHelpers, internalModule + "/rendertest"},
	},
	"internal/draw": {
		code:  []string{bindings, installer, glyphMasks, pathMasks, renderModule, internalModule + "/text", fixedPoint},
		tests: []string{testHelpers, internalModule + "/rendertest", goFonts + "gomono"},
	},
	"internal/glyphmask": {
		code:  []string{internalModule + "/text", fixedPoint, vectorRaster},
		tests: []string{goFonts + "gomono", goFonts + "goregular"},
	},
	"internal/install":           {},
	"internal/install/cmd/fetch": {code: []string{installer}},
	"internal/pathmask":          {code: []string{renderModule, vectorRaster}},
	"internal/webgpu":            {code: []string{puregoModule}, tests: []string{objcRuntime}},
	"internal/webgputest":        {code: []string{bindings}},
	"window": {
		code:  []string{ownModule, ownModule + "/window/internal/host", bindings, renderModule, windowModule},
		tests: []string{testHelpers},
	},
	"window/internal/host": {
		code:  []string{ownModule, bindings, installer, xlib, appKit, renderModule, windowModule},
		tests: []string{testHelpers, xTest, appKitTest},
	},
	"window/internal/cocoa": {
		code:  []string{puregoModule, objcRuntime},
		tests: []string{appKitTest},
	},
	"window/internal/cocoatest": {code: []string{puregoModule, objcRuntime}},
	"window/internal/x11":       {code: []string{puregoModule}, tests: []string{xTest}},
	"window/internal/x11test":   {code: []string{puregoModule}},
}

// Every file of the module counts, whatever its build tags, so the files are
// parsed and not listed by the go command.
func TestModuleImportsFollowThePerDirectoryTable(t *testing.T) {
	const root = "../.."
	seen := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		dir, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		dir = filepath.ToSlash(dir)
		rule, ok := importRules[dir]
		if !ok {
			t.Errorf("%s: the directory %s has no row in the import table", path, dir)
			return nil
		}
		seen[dir] = true
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			first, _, _ := strings.Cut(imported, "/")
			standard := !strings.Contains(first, ".") && imported != "C"
			allowed := standard || slices.Contains(rule.code, imported) ||
				strings.HasSuffix(path, "_test.go") && slices.Contains(rule.tests, imported)
			if !allowed {
				t.Errorf("%s imports %s", path, imported)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for dir := range importRules {
		if !seen[dir] {
			t.Errorf("the table has a row for %s, which holds no Go file", dir)
		}
	}
}
