//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"reflect"
	"testing"
)

// A field without a row is a nil func, which panics at its first call and not
// when the library is loaded.
func TestEveryFunctionHasASymbol(t *testing.T) {
	var table functions
	filled := map[uintptr]string{}
	for _, row := range table.symbols() {
		address := reflect.ValueOf(row.target).Pointer()
		if other, twice := filled[address]; twice {
			t.Errorf("%s and %s fill the same field", other, row.name)
		}
		filled[address] = row.name
	}
	fields := reflect.ValueOf(&table).Elem()
	for i := range fields.NumField() {
		if _, ok := filled[fields.Field(i).UnsafeAddr()]; !ok {
			t.Errorf("%s has no symbol", fields.Type().Field(i).Name)
		}
	}
}
