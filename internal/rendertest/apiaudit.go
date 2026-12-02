package rendertest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// CheckAPI fails the test for each way the exported API of the module at
// moduleRoot names a type it should not: a type of an import path that starts
// with one of banned (a third-party library), a package of the module's own
// internal directories (always banned: no caller can import one), a uintptr or
// an unsafe.Pointer. A renderer module runs it with the libraries that draw and
// open its window, so that a host never has to import them to call the module.
//
// It reads the source of every package of the module, apart from directories
// named internal or testdata and from test files, whatever the build tags are,
// so what only one platform declares is checked from any. Everything exported
// is a root: functions, types (aliases and type-parameter constraints too),
// constants, variables and the exported methods of exported types. From a root
// it follows what a caller can name: parameter and result types, exported and
// embedded struct fields, exported and embedded interface members, and every
// type of the module that these mention, an unexported one with its exported
// methods too. Unexported fields and methods are not followed, which keeps an
// interface sealed by an unexported method clean. A constant or variable whose
// initializer uses a banned package leaks it, for the value tells a caller what
// the type does not.
//
// The check does not type the code, so it sees the types as written, not what
// a call returns: a variable with no type, initialized by a call, is not
// followed.
//
// exceptions maps the name of a root ("NewCanvas", "Device.NewCanvas") to why
// it may leak. An exception that matches no leak fails as stale, so the list
// stays what the API is.
func CheckAPI(t testing.TB, moduleRoot string, banned []string, exceptions map[string]string) {
	t.Helper()
	packages, err := parseModule(moduleRoot)
	if err != nil {
		t.Fatalf("read module %s: %v", moduleRoot, err)
	}
	if len(packages) == 0 {
		t.Fatalf("module %s has no package to check", moduleRoot)
	}
	for _, message := range auditPackages(packages, banned, exceptions) {
		t.Error(message)
	}
}

// parseModule is the files of each package directory of the module, the ones
// that are not tests.
func parseModule(moduleRoot string) (map[string][]*ast.File, error) {
	packages := map[string][]*ast.File{}
	fileSet := token.NewFileSet()
	err := filepath.WalkDir(moduleRoot, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return skipDirectory(moduleRoot, name)
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fileSet, name, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		dir := filepath.Dir(name)
		packages[dir] = append(packages[dir], file)
		return nil
	})
	return packages, err
}

// skipDirectory is filepath.SkipDir for what the go tool ignores, what holds
// only internals and another module.
func skipDirectory(moduleRoot, dir string) error {
	if dir == moduleRoot {
		return nil
	}
	base := filepath.Base(dir)
	if base == "internal" || base == "testdata" || strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_") {
		return filepath.SkipDir
	}
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
		return filepath.SkipDir
	}
	return nil
}

// auditPackages is the message for each leak of the packages (their files, by
// directory) that exceptions do not allow, and for each exception that allows
// none, in order.
func auditPackages(packages map[string][]*ast.File, banned []string, exceptions map[string]string) []string {
	var messages []string
	used := map[string]bool{}
	for _, files := range packages {
		for _, found := range newPackage(files).leaks(banned) {
			if _, allowed := exceptions[found.root]; allowed {
				used[found.root] = true
				continue
			}
			messages = append(messages, strings.Join(found.path, ": "))
		}
	}
	for name := range exceptions {
		if !used[name] {
			messages = append(messages, "stale exception "+name+": it matches no leak")
		}
	}
	slices.Sort(messages)
	return slices.Compact(messages)
}

// leak is a banned type reached from the root, by path: the root's name, what
// leads from it and the banned type last.
type leak struct {
	root string
	path []string
}

// sourceFile is what a file needs to read its selectors: the import path each
// name of its imports stands for.
type sourceFile struct{ imports map[string]string }

type typeDecl struct {
	file *sourceFile
	spec *ast.TypeSpec
}

type methodDecl struct {
	file *sourceFile
	decl *ast.FuncDecl
}

// pkg is one package: its types and methods by name, from all its files.
type pkg struct {
	files   []*ast.File
	sources map[*ast.File]*sourceFile
	types   map[string][]typeDecl
	methods map[string][]methodDecl
}

var majorVersion = regexp.MustCompile(`^v[0-9]+$`)

func newPackage(files []*ast.File) *pkg {
	result := &pkg{
		files:   files,
		sources: map[*ast.File]*sourceFile{},
		types:   map[string][]typeDecl{},
		methods: map[string][]methodDecl{},
	}
	for _, file := range files {
		source := &sourceFile{imports: map[string]string{}}
		result.sources[file] = source
		for _, spec := range file.Imports {
			importPath := strings.Trim(spec.Path.Value, `"`)
			name := path.Base(importPath)
			if majorVersion.MatchString(name) {
				name = path.Base(path.Dir(importPath))
			}
			if spec.Name != nil {
				name = spec.Name.Name
			}
			source.imports[name] = importPath
		}
		for _, declaration := range file.Decls {
			result.collect(source, declaration)
		}
	}
	return result
}

func (result *pkg) collect(source *sourceFile, declaration ast.Decl) {
	switch declaration := declaration.(type) {
	case *ast.GenDecl:
		for _, spec := range declaration.Specs {
			if spec, ok := spec.(*ast.TypeSpec); ok {
				result.types[spec.Name.Name] = append(result.types[spec.Name.Name], typeDecl{source, spec})
			}
		}
	case *ast.FuncDecl:
		if declaration.Recv == nil {
			return
		}
		receiver := receiverName(declaration.Recv.List[0].Type)
		result.methods[receiver] = append(result.methods[receiver], methodDecl{source, declaration})
	}
}

// receiverName is the type a method is of, without a pointer or type arguments.
func receiverName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.StarExpr:
		return receiverName(expr.X)
	case *ast.ParenExpr:
		return receiverName(expr.X)
	case *ast.IndexExpr:
		return receiverName(expr.X)
	case *ast.IndexListExpr:
		return receiverName(expr.X)
	case *ast.Ident:
		return expr.Name
	}
	return ""
}

// rootWalk is what is done from one root, given the walker of it and the
// trail so far.
type rootWalk func(w *walker, trail []string)

// leaks walks each exported root of the package.
func (result *pkg) leaks(banned []string) []leak {
	var found []leak
	root := func(name string, walk rootWalk) {
		w := &walker{pkg: result, banned: banned, root: name, visited: map[string]bool{}}
		walk(w, []string{name})
		found = append(found, w.found...)
	}
	for _, file := range result.files {
		source := result.sources[file]
		for _, declaration := range file.Decls {
			switch declaration := declaration.(type) {
			case *ast.FuncDecl:
				funcRoot(declaration, source, root)
			case *ast.GenDecl:
				genRoots(declaration, source, root)
			}
		}
	}
	return found
}

func funcRoot(declaration *ast.FuncDecl, source *sourceFile, root func(string, rootWalk)) {
	if !declaration.Name.IsExported() {
		return
	}
	name := declaration.Name.Name
	if declaration.Recv != nil {
		receiver := receiverName(declaration.Recv.List[0].Type)
		if !ast.IsExported(receiver) {
			return
		}
		name = receiver + "." + name
	}
	root(name, func(w *walker, trail []string) { w.funcType(place{source, trail}, declaration.Type) })
}

func genRoots(declaration *ast.GenDecl, source *sourceFile, root func(string, rootWalk)) {
	for _, spec := range declaration.Specs {
		switch spec := spec.(type) {
		case *ast.TypeSpec:
			if spec.Name.IsExported() {
				root(spec.Name.Name, func(w *walker, trail []string) {
					w.visited[spec.Name.Name] = true
					w.typeSpec(place{source, trail}, spec)
				})
			}
		case *ast.ValueSpec:
			for _, name := range spec.Names {
				if name.IsExported() {
					root(name.Name, func(w *walker, trail []string) { w.valueSpec(place{source, trail}, spec) })
				}
			}
		}
	}
}
