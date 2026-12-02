package rendertest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var auditBanned = []string{"example.com/foreign"}

// audit parses the files, one package, and returns what auditPackages says.
func audit(t *testing.T, files map[string]string, exceptions map[string]string) []string {
	t.Helper()
	var parsed []*ast.File
	for name, source := range files {
		file, err := parser.ParseFile(token.NewFileSet(), name, source, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		parsed = append(parsed, file)
	}
	return auditPackages(map[string][]*ast.File{"p": parsed}, auditBanned, exceptions)
}

func TestAuditFindsEveryLeak(t *testing.T) {
	const header = "package p\nimport (\n\t\"unsafe\"\n\t\"example.com/foreign\"\n\t\"example.com/mod/render\"\n\t\"example.com/mod/x/internal/hidden\"\n)\nvar _ unsafe.Pointer\nvar _ foreign.T\nvar _ render.Key\nvar _ hidden.T\n"
	tests := []struct {
		name       string
		source     string
		exceptions map[string]string
		// want is one substring of each message there should be, and no more.
		want []string
	}{
		{"a banned type as a parameter", "func F(key foreign.Key) {}", nil, []string{"F: parameter key: foreign.Key"}},
		{"a banned type as a result", "func F() *foreign.Key { return nil }", nil, []string{"F: result: foreign.Key"}},
		{"a type of an internal package", "func F(h hidden.Handle) {}", nil, []string{"F: parameter h: hidden.Handle"}},
		{"a method of an exported type", "type T struct{}\nfunc (T) M(key foreign.Key) {}", nil, []string{"T.M: parameter key: foreign.Key"}},
		{"a pointer method of an exported type", "type T struct{}\nfunc (*T) M() foreign.Key { return foreign.Key{} }", nil, []string{"T.M: result: foreign.Key"}},
		{"an exported field", "type T struct{ Key foreign.Key }", nil, []string{"T: field Key: foreign.Key"}},
		{"an embedded banned type", "type T struct{ foreign.Key }", nil, []string{"T: embedded Key: foreign.Key"}},
		{"an embedded exported type behind a pointer", "type T struct{ *foreign.Key }", nil, []string{"T: embedded Key: foreign.Key"}},
		{"an unexported embedded type with an exported field", "type inner struct{ Key foreign.Key }\ntype T struct{ inner }", nil, []string{"T: embedded inner: inner: field Key: foreign.Key"}},
		{"an unexported embedded type with an exported method", "type inner struct{}\nfunc (inner) M() foreign.Key { return foreign.Key{} }\ntype T struct{ inner }", nil, []string{"T: embedded inner: inner: method M: result: foreign.Key"}},
		{"an alias", "type X = foreign.Key", nil, []string{"X: foreign.Key"}},
		{"a type constraint", "func F[K foreign.Key](key K) {}", nil, []string{"F: type parameter K: foreign.Key"}},
		{"a union constraint", "func F[K ~int | foreign.Key](key K) {}", nil, []string{"F: type parameter K: foreign.Key"}},
		{"a constant initialized from a banned package", "type Format uint32\nconst FormatRGBA = Format(foreign.RGBA)", nil, []string{"FormatRGBA: initializer: foreign.RGBA"}},
		{"a variable initialized from a banned package", "var Default = foreign.New()", nil, []string{"Default: initializer: foreign.New"}},
		{"a variable of a banned type", "var Default foreign.Key", nil, []string{"Default: foreign.Key"}},
		{"uintptr", "func F(raw uintptr) {}", nil, []string{"F: parameter raw: uintptr"}},
		{"a named uintptr", "type Handle uintptr\nfunc F(handle Handle) {}", nil, []string{"Handle: uintptr", "F: parameter handle: Handle: uintptr"}},
		{"unsafe.Pointer", "func F() unsafe.Pointer { return nil }", nil, []string{"F: result: unsafe.Pointer"}},
		{"a slice, a map and a channel of a banned type", "func F(a []foreign.A, b map[string]foreign.B, c chan foreign.C, d ...foreign.D) {}", nil,
			[]string{"foreign.A", "foreign.B", "foreign.C", "foreign.D"}},
		{"a function type parameter", "type Callback func(key foreign.Key)\n", nil, []string{"Callback: parameter key: foreign.Key"}},
		{"an exported interface method", "type I interface{ M(key foreign.Key) }", nil, []string{"I: method M: parameter key: foreign.Key"}},
		{"an embedded interface", "type I interface{ foreign.Key }", nil, []string{"I: embedded Key: foreign.Key"}},
		{"an unexported named type reached from an exported func", "type secret struct{ Key foreign.Key }\nfunc F() secret { return secret{} }", nil, []string{"F: result: secret: field Key: foreign.Key"}},
		{"a generic type argument", "type Box[T any] struct{}\nfunc F() Box[foreign.Key] { return Box[foreign.Key]{} }", nil, []string{"F: result: foreign.Key"}},
		{"a file only for one platform", "//go:build darwin\n\npackage p\nfunc G(key foreign.Key) {}\n", nil, []string{"G: parameter key: foreign.Key"}},

		{"an unexported field", "type T struct{ key foreign.Key }", nil, nil},
		{"an unexported function", "func f(key foreign.Key) {}", nil, nil},
		{"an unexported method", "type T struct{}\nfunc (T) m(key foreign.Key) {}", nil, nil},
		{"an unexported type", "type t struct{ Key foreign.Key }", nil, nil},
		{"a sealed interface", "type Target interface{ isTarget(foreign.Key) }\ntype A struct{}\nfunc (A) isTarget(foreign.Key) {}", nil, nil},
		{"a package of this module", "func F(key render.Key) render.Key { return key }", nil, nil},
		{"a method of an unexported type", "type t struct{}\nfunc (t) M(key foreign.Key) {}", nil, nil},
		{"an exported type reached by a function keeps its methods apart",
			"type D struct{}\nfunc (D) M(key foreign.Key) {}\nfunc New() *D { return nil }", nil, []string{"D.M: parameter key: foreign.Key"}},

		{"an exception lets its name pass", "func F(key foreign.Key) {}", map[string]string{"F": "the reason"}, nil},
		{"an exception of a method", "type T struct{}\nfunc (T) M(key foreign.Key) {}", map[string]string{"T.M": "the reason"}, nil},
		{"an exception of another name does not help", "func F(key foreign.Key) {}\nfunc G(key foreign.Key) {}", map[string]string{"F": "the reason"}, []string{"G: parameter key"}},
		{"an exception that matches no leak is stale", "func F() {}", map[string]string{"F": "the reason"}, []string{"stale exception F"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := test.source
			if !strings.HasPrefix(source, "//go:build") {
				source = header + source
			} else {
				source = strings.Replace(source, "package p\n", header, 1)
			}

			got := audit(t, map[string]string{"a.go": source}, test.exceptions)

			if len(got) != len(test.want) {
				t.Fatalf("got %d messages %q, want %d like %q", len(got), got, len(test.want), test.want)
			}
			for _, want := range test.want {
				if !slices.ContainsFunc(got, func(message string) bool { return strings.Contains(message, want) }) {
					t.Errorf("no message says %q in %q", want, got)
				}
			}
		})
	}
}

func TestParseModuleReadsOnlyWhatACallerCanImport(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"a.go":                   "package p\n",
		"a_test.go":              "package p\n",
		"sub/b.go":               "package sub\n",
		"internal/c.go":          "package internal\n",
		"sub/internal/d.go":      "package d\n",
		"testdata/e.go":          "package e\n",
		"nested/go.mod":          "module nested\n",
		"nested/f.go":            "package nested\n",
		"sub/deeper/g_darwin.go": "package deeper\n",
		"sub/deeper/notes.txt":   "not go\n",
		"_ignored/h.go":          "package h\n",
		".hidden/i.go":           "package i\n",
	}
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	packages, err := parseModule(root)

	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for dir := range packages {
		relative, _ := filepath.Rel(root, dir)
		got = append(got, relative)
	}
	slices.Sort(got)
	if want := []string{".", "sub", "sub/deeper"}; !slices.Equal(got, want) {
		t.Errorf("parsed directories %q, want %q", got, want)
	}
}
