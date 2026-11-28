//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"runtime"
	"sync/atomic"
	"testing"

	"github.com/ebitengine/purego"
)

// A spike: can a purego callback run on a thread the Go runtime did not make,
// with cgo off? libc makes the threads, as a native library would.
func TestCallbackRunsOnAThreadGoDidNotMake(t *testing.T) {
	cLibrary := map[string]string{"darwin": "/usr/lib/libSystem.B.dylib", "linux": "libc.so.6"}[runtime.GOOS]
	handle, err := purego.Dlopen(cLibrary, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		t.Fatal(err)
	}
	var create func(thread *uintptr, attributes uintptr, start uintptr, argument uintptr) int32
	var join func(thread uintptr, result *uintptr) int32
	var self func() uintptr
	purego.RegisterLibFunc(&create, handle, "pthread_create")
	purego.RegisterLibFunc(&join, handle, "pthread_join")
	purego.RegisterLibFunc(&self, handle, "pthread_self")

	var ranOn atomic.Uintptr
	start := purego.NewCallback(func(argument uintptr) uintptr {
		ranOn.Store(self())
		// The thread has to be able to allocate and collect.
		garbage := make([][]byte, 100)
		for i := range garbage {
			garbage[i] = make([]byte, 4096)
		}
		runtime.GC()
		return argument + uintptr(len(garbage))
	})

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	caller := self()
	for i := range 200 {
		var thread, result uintptr
		if status := create(&thread, 0, start, uintptr(i)); status != 0 {
			t.Fatalf("pthread_create: %d", status)
		}
		if status := join(thread, &result); status != 0 {
			t.Fatalf("pthread_join: %d", status)
		}
		if result != uintptr(i)+100 {
			t.Fatalf("thread %d returned %d", i, result)
		}
		if ranOn.Load() == caller {
			t.Fatalf("thread %d ran on the calling thread", i)
		}
	}
}
