package ebitenrender

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const (
	renderPath   = "github.com/gascoigne-ai/uitoolkit/render"
	windowPath   = "github.com/gascoigne-ai/uitoolkit/window"
	internalPath = "github.com/gascoigne-ai/uitoolkit/internal/"
	ownPath      = "github.com/gascoigne-ai/uitoolkit/backend/ebiten"
	ebitenPath   = "github.com/hajimehoshi/ebiten/v2"
	ebitenBelow  = ebitenPath + "/"
	imageBelow   = "golang.org/x/image/"
)

// importRule is what the files of one directory may import beside the standard
// library: code lists every file's imports, tests what a _test.go file may add.
// An entry that ends in a slash allows everything below it.
type importRule struct {
	code  []string
	tests []string
}

// importRules has one row for each directory of the module that holds Go files,
// by its path from the module root. The root package may not import more than
// the renderer contract, the window contract, Ebitengine and x/image.
var importRules = map[string]importRule{
	".": {
		code:  []string{renderPath, windowPath, ebitenPath, ebitenBelow, imageBelow, ownPath + "/internal/draw", ownPath + "/internal/loop"},
		tests: []string{ownPath, internalPath + "rendertest", internalPath + "text"},
	},
	"internal/draw": {code: []string{renderPath, ebitenPath, ebitenPath + "/vector"}},
	"internal/loop": {code: []string{renderPath, ebitenPath}},
}

func allows(list []string, imported string) bool {
	for _, entry := range list {
		if imported == entry || strings.HasSuffix(entry, "/") && strings.HasPrefix(imported, entry) {
			return true
		}
	}
	return false
}

// Every file of the module counts, whatever its build tags, so the files are
// parsed and not listed by the go command.
func TestModuleImportsFollowThePerDirectoryTable(t *testing.T) {
	seen := map[string]bool{}
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		dir := filepath.ToSlash(filepath.Dir(path))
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
			allowed := standard || allows(rule.code, imported) ||
				strings.HasSuffix(path, "_test.go") && allows(rule.tests, imported)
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
