//go:build darwin && (amd64 || arm64)

package cocoa

import "testing"

// purego makes a function of C for each method, structs among their arguments
// and results; on a CPU where it cannot, no window would open.
func TestTheClassesRegister(t *testing.T) {
	if err := bindSystem(); err != nil {
		t.Fatal(err)
	}
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}

	if err := registerClasses(); err != nil {
		t.Fatal(err)
	}

	if viewClass == 0 || delegateClass == 0 || appDelegateClass == 0 {
		t.Errorf("classes %v, %v, %v", viewClass, delegateClass, appDelegateClass)
	}
}
