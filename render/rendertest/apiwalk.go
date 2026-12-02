package rendertest

import (
	"go/ast"
	"slices"
	"strings"
)

// walker follows the types one root names, and keeps the banned ones it meets.
type walker struct {
	pkg     *pkg
	banned  []string
	root    string
	visited map[string]bool
	found   []leak
}

// place is where the walker stands: the file whose imports name the selectors
// it meets, and the path from the root that led here, which a report shows.
type place struct {
	file  *sourceFile
	trail []string
}

// then is the place one step further along the same path.
func (at place) then(step string) place {
	return place{at.file, append(at.trail[:len(at.trail):len(at.trail)], step)}
}

func (w *walker) report(at place, what string) {
	w.found = append(w.found, leak{root: w.root, path: at.then(what).trail})
}

func (w *walker) typeSpec(at place, spec *ast.TypeSpec) {
	w.fields(at, spec.TypeParams, "type parameter")
	w.expr(at, spec.Type)
}

// valueSpec checks the type of a constant or variable and, for the value tells
// a caller what the type does not, every banned selector of its initializer.
func (w *walker) valueSpec(at place, spec *ast.ValueSpec) {
	if spec.Type != nil {
		w.expr(at, spec.Type)
	}
	for _, value := range spec.Values {
		ast.Inspect(value, func(node ast.Node) bool {
			if selector, ok := node.(*ast.SelectorExpr); ok {
				w.selector(at.then("initializer"), selector)
			}
			return true
		})
	}
}

func (w *walker) funcType(at place, function *ast.FuncType) {
	w.fields(at, function.TypeParams, "type parameter")
	w.fields(at, function.Params, "parameter")
	w.fields(at, function.Results, "result")
}

// fields walks each field of a parameter, result or type parameter list, named
// by what it is and what the first name is.
func (w *walker) fields(at place, list *ast.FieldList, kind string) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		label := kind
		if len(field.Names) > 0 {
			label += " " + field.Names[0].Name
		}
		w.expr(at.then(label), field.Type)
	}
}

func (w *walker) expr(at place, node ast.Expr) {
	switch node := node.(type) {
	case *ast.Ident:
		w.ident(at, node.Name)
	case *ast.SelectorExpr:
		w.selector(at, node)
	case *ast.StarExpr:
		w.expr(at, node.X)
	case *ast.ParenExpr:
		w.expr(at, node.X)
	case *ast.UnaryExpr:
		w.expr(at, node.X)
	case *ast.BinaryExpr:
		w.expr(at, node.X)
		w.expr(at, node.Y)
	case *ast.ArrayType:
		w.expr(at, node.Elt)
	case *ast.Ellipsis:
		w.expr(at, node.Elt)
	case *ast.ChanType:
		w.expr(at, node.Value)
	case *ast.MapType:
		w.expr(at, node.Key)
		w.expr(at, node.Value)
	case *ast.IndexExpr:
		w.expr(at, node.X)
		w.expr(at, node.Index)
	case *ast.IndexListExpr:
		w.expr(at, node.X)
		for _, index := range node.Indices {
			w.expr(at, index)
		}
	case *ast.FuncType:
		w.funcType(at, node)
	case *ast.StructType:
		w.structType(at, node)
	case *ast.InterfaceType:
		w.interfaceType(at, node)
	}
}

// ident follows a name of this package into its declaration. The methods of an
// exported type are roots of their own; those of an unexported one are what a
// caller reaches through the value that holds it, so they are followed here.
func (w *walker) ident(at place, name string) {
	declarations, declared := w.pkg.types[name]
	if !declared {
		if name == "uintptr" {
			w.report(at, name)
		}
		return
	}
	if w.visited[name] {
		return
	}
	w.visited[name] = true
	at = at.then(name)
	for _, declaration := range declarations {
		w.typeSpec(place{declaration.file, at.trail}, declaration.spec)
	}
	if ast.IsExported(name) {
		return
	}
	for _, method := range w.pkg.methods[name] {
		if method.decl.Name.IsExported() {
			w.funcType(place{method.file, at.trail}.then("method "+method.decl.Name.Name), method.decl.Type)
		}
	}
}

func (w *walker) selector(at place, selector *ast.SelectorExpr) {
	name, ok := selector.X.(*ast.Ident)
	if !ok {
		return
	}
	importPath, imported := at.file.imports[name.Name]
	if !imported {
		return
	}
	if w.isBanned(importPath) || (importPath == "unsafe" && selector.Sel.Name == "Pointer") {
		w.report(at, name.Name+"."+selector.Sel.Name)
	}
}

func (w *walker) isBanned(importPath string) bool {
	if strings.Contains(importPath+"/", "/internal/") {
		return true
	}
	return slices.ContainsFunc(w.banned, func(prefix string) bool { return strings.HasPrefix(importPath, prefix) })
}

// structType follows the exported fields and every embedded one, for an
// embedded type promotes its exported fields and methods whatever its name.
func (w *walker) structType(at place, structure *ast.StructType) {
	for _, field := range structure.Fields.List {
		if len(field.Names) == 0 {
			w.expr(at.then("embedded "+typeName(field.Type)), field.Type)
			continue
		}
		for _, name := range field.Names {
			if name.IsExported() {
				w.expr(at.then("field "+name.Name), field.Type)
				break
			}
		}
	}
}

// interfaceType follows the exported methods and the embedded interfaces; an
// unexported method seals an interface and a caller cannot name it.
func (w *walker) interfaceType(at place, contract *ast.InterfaceType) {
	for _, field := range contract.Methods.List {
		if len(field.Names) == 0 {
			w.expr(at.then("embedded "+typeName(field.Type)), field.Type)
			continue
		}
		if field.Names[0].IsExported() {
			w.expr(at.then("method "+field.Names[0].Name), field.Type)
		}
	}
}

// typeName is the name an embedded type goes by.
func typeName(node ast.Expr) string {
	switch node := node.(type) {
	case *ast.SelectorExpr:
		return node.Sel.Name
	case *ast.Ident:
		return node.Name
	case *ast.StarExpr:
		return typeName(node.X)
	case *ast.IndexExpr:
		return typeName(node.X)
	case *ast.IndexListExpr:
		return typeName(node.X)
	}
	return ""
}
