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
type rootWalk func(current *walker, trail []string)

// leaks walks each exported root of the package.
func (result *pkg) leaks(banned []string) []leak {
	var found []leak
	root := func(name string, walk rootWalk) {
		current := &walker{pkg: result, banned: banned, root: name, visited: map[string]bool{}}
		walk(current, []string{name})
		found = append(found, current.found...)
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
	root(name, func(current *walker, trail []string) { current.funcType(source, trail, declaration.Type) })
}

func genRoots(declaration *ast.GenDecl, source *sourceFile, root func(string, rootWalk)) {
	for _, spec := range declaration.Specs {
		switch spec := spec.(type) {
		case *ast.TypeSpec:
			if spec.Name.IsExported() {
				root(spec.Name.Name, func(current *walker, trail []string) {
					current.visited[spec.Name.Name] = true
					current.typeSpec(source, trail, spec)
				})
			}
		case *ast.ValueSpec:
			for _, name := range spec.Names {
				if name.IsExported() {
					root(name.Name, func(current *walker, trail []string) { current.valueSpec(source, trail, spec) })
				}
			}
		}
	}
}

// walker follows the types one root names, and keeps the banned ones it meets.
type walker struct {
	pkg     *pkg
	banned  []string
	root    string
	visited map[string]bool
	found   []leak
}

func with(trail []string, step string) []string {
	return append(trail[:len(trail):len(trail)], step)
}

func (current *walker) report(trail []string, what string) {
	current.found = append(current.found, leak{root: current.root, path: with(trail, what)})
}

func (current *walker) typeSpec(source *sourceFile, trail []string, spec *ast.TypeSpec) {
	current.fields(source, trail, spec.TypeParams, "type parameter")
	current.expr(source, trail, spec.Type)
}

// valueSpec checks the type of a constant or variable and, for the value tells
// a caller what the type does not, every banned selector of its initializer.
func (current *walker) valueSpec(source *sourceFile, trail []string, spec *ast.ValueSpec) {
	if spec.Type != nil {
		current.expr(source, trail, spec.Type)
	}
	for _, value := range spec.Values {
		ast.Inspect(value, func(node ast.Node) bool {
			if selector, ok := node.(*ast.SelectorExpr); ok {
				current.selector(source, with(trail, "initializer"), selector)
			}
			return true
		})
	}
}

func (current *walker) funcType(source *sourceFile, trail []string, function *ast.FuncType) {
	current.fields(source, trail, function.TypeParams, "type parameter")
	current.fields(source, trail, function.Params, "parameter")
	current.fields(source, trail, function.Results, "result")
}

// fields walks each field of a parameter, result or type parameter list, named
// by what it is and what the first name is.
func (current *walker) fields(source *sourceFile, trail []string, list *ast.FieldList, kind string) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		label := kind
		if len(field.Names) > 0 {
			label += " " + field.Names[0].Name
		}
		current.expr(source, with(trail, label), field.Type)
	}
}

func (current *walker) expr(source *sourceFile, trail []string, expr ast.Expr) {
	switch expr := expr.(type) {
	case *ast.Ident:
		current.ident(trail, expr.Name)
	case *ast.SelectorExpr:
		current.selector(source, trail, expr)
	case *ast.StarExpr:
		current.expr(source, trail, expr.X)
	case *ast.ParenExpr:
		current.expr(source, trail, expr.X)
	case *ast.UnaryExpr:
		current.expr(source, trail, expr.X)
	case *ast.BinaryExpr:
		current.expr(source, trail, expr.X)
		current.expr(source, trail, expr.Y)
	case *ast.ArrayType:
		current.expr(source, trail, expr.Elt)
	case *ast.Ellipsis:
		current.expr(source, trail, expr.Elt)
	case *ast.ChanType:
		current.expr(source, trail, expr.Value)
	case *ast.MapType:
		current.expr(source, trail, expr.Key)
		current.expr(source, trail, expr.Value)
	case *ast.IndexExpr:
		current.expr(source, trail, expr.X)
		current.expr(source, trail, expr.Index)
	case *ast.IndexListExpr:
		current.expr(source, trail, expr.X)
		for _, index := range expr.Indices {
			current.expr(source, trail, index)
		}
	case *ast.FuncType:
		current.funcType(source, trail, expr)
	case *ast.StructType:
		current.structType(source, trail, expr)
	case *ast.InterfaceType:
		current.interfaceType(source, trail, expr)
	}
}

// ident follows a name of this package into its declaration. The methods of an
// exported type are roots of their own; those of an unexported one are what a
// caller reaches through the value that holds it, so they are followed here.
func (current *walker) ident(trail []string, name string) {
	declarations, declared := current.pkg.types[name]
	if !declared {
		if name == "uintptr" {
			current.report(trail, name)
		}
		return
	}
	if current.visited[name] {
		return
	}
	current.visited[name] = true
	trail = with(trail, name)
	for _, declaration := range declarations {
		current.typeSpec(declaration.file, trail, declaration.spec)
	}
	if ast.IsExported(name) {
		return
	}
	for _, method := range current.pkg.methods[name] {
		if method.decl.Name.IsExported() {
			current.funcType(method.file, with(trail, "method "+method.decl.Name.Name), method.decl.Type)
		}
	}
}

func (current *walker) selector(source *sourceFile, trail []string, selector *ast.SelectorExpr) {
	name, ok := selector.X.(*ast.Ident)
	if !ok {
		return
	}
	importPath, imported := source.imports[name.Name]
	if !imported {
		return
	}
	if current.isBanned(importPath) || (importPath == "unsafe" && selector.Sel.Name == "Pointer") {
		current.report(trail, name.Name+"."+selector.Sel.Name)
	}
}

func (current *walker) isBanned(importPath string) bool {
	if strings.Contains(importPath+"/", "/internal/") {
		return true
	}
	return slices.ContainsFunc(current.banned, func(prefix string) bool { return strings.HasPrefix(importPath, prefix) })
}

// structType follows the exported fields and every embedded one, for an
// embedded type promotes its exported fields and methods whatever its name.
func (current *walker) structType(source *sourceFile, trail []string, structure *ast.StructType) {
	for _, field := range structure.Fields.List {
		if len(field.Names) == 0 {
			current.expr(source, with(trail, "embedded "+typeName(field.Type)), field.Type)
			continue
		}
		for _, name := range field.Names {
			if name.IsExported() {
				current.expr(source, with(trail, "field "+name.Name), field.Type)
				break
			}
		}
	}
}

// interfaceType follows the exported methods and the embedded interfaces; an
// unexported method seals an interface and a caller cannot name it.
func (current *walker) interfaceType(source *sourceFile, trail []string, contract *ast.InterfaceType) {
	for _, field := range contract.Methods.List {
		if len(field.Names) == 0 {
			current.expr(source, with(trail, "embedded "+typeName(field.Type)), field.Type)
			continue
		}
		if field.Names[0].IsExported() {
			current.expr(source, with(trail, "method "+field.Names[0].Name), field.Type)
		}
	}
}

// typeName is the name an embedded type goes by.
func typeName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.SelectorExpr:
		return expr.Sel.Name
	case *ast.Ident:
		return expr.Name
	case *ast.StarExpr:
		return typeName(expr.X)
	case *ast.IndexExpr:
		return typeName(expr.X)
	case *ast.IndexListExpr:
		return typeName(expr.X)
	}
	return ""
}
